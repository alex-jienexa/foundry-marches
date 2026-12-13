package discordapi

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/lib/pq"
)

// characterReleaseConflictMessage exposes only the two expected campaign guards.
// Other PostgreSQL failures must remain server errors instead of being mislabeled.
func characterReleaseConflictMessage(err error) string {
	var pgErr *pq.Error
	if !errors.As(err, &pgErr) || pgErr.Code != "P0001" {
		return ""
	}
	switch {
	case strings.Contains(pgErr.Message, "has open signups"):
		return "Сначала отзови активные заявки персонажа."
	case strings.Contains(pgErr.Message, "is on an expedition"):
		return "Сначала выведи персонажа из активной экспедиции."
	default:
		return ""
	}
}

type characterReviewRequest struct {
	identityRequest
	ActionID string `json:"action_id"`
	Decision string `json:"decision"`
}

// reviewCharacterConnect approves or rejects a player-submitted character link.
// The decision changes only application-owned character state; Foundry remains read-only.
func (h *Handler) reviewCharacterConnect(w http.ResponseWriter, r *http.Request) {
	var req characterReviewRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	reviewerID, ok := h.authorize(w, r.Context(), req.identityRequest, "characters.approve")
	if !ok {
		return
	}
	req.ActionID = strings.TrimSpace(req.ActionID)
	req.Decision = strings.ToLower(strings.TrimSpace(req.Decision))
	if req.ActionID == "" {
		writeError(w, http.StatusBadRequest, "link action ID is required")
		return
	}
	var nextStatus, reason string
	switch req.Decision {
	case "approve":
		nextStatus, reason = "active", "Мастер одобрил привязку персонажа"
	case "reject":
		nextStatus, reason = "draft", "Мастер отклонил привязку персонажа; черновик сохранён"
	default:
		writeError(w, http.StatusBadRequest, "decision must be approve or reject")
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not start character review")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var worldID, actorUUID, characterID, actionOwnerID, actionState string
	var reviewDecision sql.NullString
	err = tx.QueryRowContext(r.Context(), `
SELECT world_id::text, actor_uuid, character_id::text, owner_user_id::text, state, review_decision
FROM character_link_actions
WHERE id = $1
FOR UPDATE
`, req.ActionID).Scan(&worldID, &actorUUID, &characterID, &actionOwnerID, &actionState, &reviewDecision)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "character link action was not found")
		return
	}
	if err != nil {
		log.Printf("Discord character review action lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "could not read character link action")
		return
	}
	if worldID != h.worldID || actionState != "linked" {
		writeError(w, http.StatusConflict, "character link action is no longer reviewable")
		return
	}

	expectedDecision := "approved"
	if req.Decision == "reject" {
		expectedDecision = "rejected"
	}

	if reviewDecision.Valid {
		if reviewDecision.String != expectedDecision {
			writeError(w, http.StatusConflict, "character link action was already reviewed with a different decision")
			return
		}

		var currentStatus string
		var currentOwnerID sql.NullString
		err = tx.QueryRowContext(r.Context(), `
SELECT status, owner_user_id::text
FROM characters
WHERE id = $1
FOR UPDATE
`, characterID).Scan(&currentStatus, &currentOwnerID)

		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusConflict, "character no longer exists")
			return
		}
		if err != nil {
			log.Printf("Discord character review idempotency lookup failed: %v", err)
			writeError(w, http.StatusInternalServerError, "could not read character review state")
			return
		}
		if !currentOwnerID.Valid || currentOwnerID.String != actionOwnerID {
			writeError(w, http.StatusConflict, "character ownership changed; review is unsafe")
			return
		}

		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "could not finish idempotent character review")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"status":           "already_reviewed",
			"character_status": currentStatus,
		})
		return
	}

	// Acquire row locks in a deterministic order: Character first, then Actor.
	var currentStatus string
	var currentOwnerID sql.NullString
	err = tx.QueryRowContext(r.Context(), `
SELECT status, owner_user_id::text
FROM characters
WHERE id = $1
FOR UPDATE
`, characterID).Scan(&currentStatus, &currentOwnerID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusConflict, "character no longer exists")
		return
	}
	if err != nil {
		log.Printf("Discord character review Character lock failed: %v", err)
		writeError(w, http.StatusInternalServerError, "could not lock character for review")
		return
	}
	if !currentOwnerID.Valid || currentOwnerID.String != actionOwnerID {
		writeError(w, http.StatusConflict, "character ownership changed; review is unsafe")
		return
	}

	var currentCharacterID sql.NullString
	err = tx.QueryRowContext(r.Context(), `
SELECT character_id::text
FROM foundry_actors
WHERE world_id = $1 AND actor_uuid = $2
FOR UPDATE
`, worldID, actorUUID).Scan(&currentCharacterID)
	if err != nil || !currentCharacterID.Valid || currentCharacterID.String != characterID {
		writeError(w, http.StatusConflict, "character ownership or Foundry link changed; review is unsafe")
		return
	}

	if currentStatus != "pending_approval" {
		writeError(w, http.StatusConflict, "character is not waiting for approval")
		return
	}

	var configuredUserID, configuredReason string
	if err = tx.QueryRowContext(r.Context(), `
SELECT set_config('app.user_id', $1, true),
       set_config('app.reason', $2, true)
`, reviewerID, reason).Scan(&configuredUserID, &configuredReason); err != nil {
		writeError(w, http.StatusInternalServerError, "could not set character review audit context")
		return
	}
	if _, err = tx.ExecContext(r.Context(), `
UPDATE characters
SET status = $2,
    approved_by = CASE WHEN $2 = 'active' THEN $3::uuid ELSE NULL END,
    approved_at = CASE WHEN $2 = 'active' THEN now() ELSE NULL END,
    updated_at = now()
WHERE id = $1
`, characterID, nextStatus, reviewerID); err != nil {
		log.Printf("Discord character review update failed: %v", err)
		writeError(w, http.StatusInternalServerError, "could not update character status")
		return
	}
	if req.Decision == "reject" {
		result, detachErr := tx.ExecContext(r.Context(), `
UPDATE foundry_actors
SET character_id = NULL,
    owner_confirmed_at = NULL
WHERE world_id = $1
  AND actor_uuid = $2
  AND character_id = $3
`, worldID, actorUUID, characterID)
		if detachErr != nil {
			log.Printf("Discord rejected character Foundry detach failed: %v", detachErr)
			writeError(w, http.StatusInternalServerError, "could not release rejected Foundry actor")
			return
		}

		if affected, rowsErr := result.RowsAffected(); rowsErr != nil || affected != 1 {
			writeError(w, http.StatusConflict, "Foundry actor link changed while rejecting character")
			return
		}
	}
	if _, err = tx.ExecContext(r.Context(), `
INSERT INTO audit_log (actor_user_id, actor_kind, action, entity_type, entity_id, old_value, new_value)
VALUES ($1, 'user', $2, 'character', $3,
        jsonb_build_object('status', 'pending_approval', 'actor_uuid', $4::text),
        jsonb_build_object('status', $5::text, 'link_action_id', $6::text))
`, reviewerID, "character."+req.Decision, characterID, actorUUID, nextStatus, req.ActionID); err != nil {
		log.Printf("Discord character review audit insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "could not write character review audit record")
		return
	}
	reviewValue := "approved"
	if req.Decision == "reject" {
		reviewValue = "rejected"
	}
	result, err := tx.ExecContext(r.Context(), `
UPDATE character_link_actions
SET review_decision = $2, reviewed_at = now(), reviewed_by_user_id = $3
WHERE id = $1 AND review_decision IS NULL
`, req.ActionID, reviewValue, reviewerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not persist character review decision")
		return
	}
	if affected, rowsErr := result.RowsAffected(); rowsErr != nil || affected != 1 {
		writeError(w, http.StatusConflict, "character review decision was concurrently recorded")
		return
	}
	if err = tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not commit character review")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reviewed", "character_status": nextStatus})
}
