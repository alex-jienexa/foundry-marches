package discordapi

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
)

type characterLifecycleRequest struct {
	identityRequest
	ActorUUID         string `json:"actor_uuid"`
	TargetStatus      string `json:"target_status"`
	NewOwnerDiscordID string `json:"new_owner_discord_id,omitempty"`
	NPCWikiPageID     string `json:"npc_wiki_page_id,omitempty"`
	Reason            string `json:"reason,omitempty"`
}

// characterLifecycle moves a linked application character to/from NPC state.
// It never writes to the Foundry Actor; owner transfers are recorded in PostgreSQL.
func (h *Handler) characterLifecycle(w http.ResponseWriter, r *http.Request) {
	var req characterLifecycleRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	operatorID, ok := h.authorize(w, r.Context(), req.identityRequest, "characters.retire")
	if !ok {
		return
	}
	req.ActorUUID = strings.TrimSpace(req.ActorUUID)
	req.TargetStatus = strings.ToLower(strings.TrimSpace(req.TargetStatus))
	req.NewOwnerDiscordID = strings.TrimSpace(req.NewOwnerDiscordID)
	req.NPCWikiPageID = strings.TrimSpace(req.NPCWikiPageID)
	req.Reason = strings.TrimSpace(req.Reason)
	if req.ActorUUID == "" {
		writeError(w, http.StatusBadRequest, "Actor UUID is required")
		return
	}
	if req.TargetStatus != "npc" && req.TargetStatus != "active" {
		writeError(w, http.StatusBadRequest, "target_status must be npc or active")
		return
	}
	if len(req.Reason) > 300 {
		writeError(w, http.StatusBadRequest, "reason must be 300 characters or fewer")
		return
	}
	if req.Reason == "" {
		if req.TargetStatus == "npc" {
			req.Reason = "Мастер перевёл персонажа в NPC"
		} else {
			req.Reason = "Мастер вернул NPC в состав персонажей"
		}
	}
	if req.TargetStatus == "npc" && req.NewOwnerDiscordID != "" {
		writeError(w, http.StatusBadRequest, "new_owner_discord_id is only valid when restoring an NPC")
		return
	}
	if req.TargetStatus == "active" && req.NewOwnerDiscordID == "" {
		writeError(w, http.StatusBadRequest, "new_owner_discord_id is required when restoring an NPC")
		return
	}
	if req.TargetStatus == "active" && req.NPCWikiPageID != "" {
		writeError(w, http.StatusBadRequest, "npc_wiki_page_id cannot be set when restoring an NPC")
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not start character lifecycle operation")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var characterID, currentStatus string
	var currentOwnerID sql.NullString
	err = tx.QueryRowContext(r.Context(), `
SELECT c.id::text, c.status, c.owner_user_id::text
FROM foundry_actors fa
JOIN characters c ON c.id = fa.character_id
WHERE fa.world_id = $1 AND fa.actor_uuid = $2
FOR UPDATE OF c, fa
`, h.worldID, req.ActorUUID).Scan(&characterID, &currentStatus, &currentOwnerID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "linked application character was not found")
		return
	}
	if err != nil {
		log.Printf("Discord character lifecycle lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "could not read linked character")
		return
	}

	var newOwnerID string
	if req.TargetStatus == "npc" && req.NPCWikiPageID != "" {
		var wikiPageExists bool
		err = tx.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM wiki_pages WHERE id = $1)", req.NPCWikiPageID).Scan(&wikiPageExists)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid NPC wiki page ID")
			return
		}
		if !wikiPageExists {
			writeError(w, http.StatusNotFound, "NPC wiki page was not found")
			return
		}
	}
	if req.TargetStatus == "active" {
		err = tx.QueryRowContext(r.Context(), `
SELECT da.user_id::text
FROM discord_accounts da
JOIN users u ON u.id = da.user_id
WHERE da.discord_id = $1
  AND da.in_guild = true
  AND u.status = 'active'
  AND EXISTS (
      SELECT 1
      FROM user_roles ur
      JOIN role_permissions rp ON rp.role_id = ur.role_id
      WHERE ur.user_id = da.user_id AND rp.permission_key = 'characters.create'
  )
`, req.NewOwnerDiscordID).Scan(&newOwnerID)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusForbidden, "new owner must be an active registered campaign player")
			return
		}
		if err != nil {
			log.Printf("Discord NPC restore owner lookup failed: %v", err)
			writeError(w, http.StatusInternalServerError, "could not resolve new character owner")
			return
		}
	}

	if req.TargetStatus == "npc" && currentStatus == "npc" && !currentOwnerID.Valid {
		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "could not finish idempotent NPC conversion")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "already_npc", "character_id": characterID})
		return
	}
	if req.TargetStatus == "active" && currentStatus == "active" && currentOwnerID.Valid && currentOwnerID.String == newOwnerID {
		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "could not finish idempotent NPC restoration")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "already_active", "character_id": characterID, "owner_user_id": newOwnerID})
		return
	}
	if req.TargetStatus == "npc" {
		if currentStatus != "active" && currentStatus != "unavailable" {
			writeError(w, http.StatusConflict, "only active or unavailable characters can become NPCs")
			return
		}
		if !currentOwnerID.Valid {
			writeError(w, http.StatusConflict, "character has no current owner to transfer to NPC history")
			return
		}
	} else if currentStatus != "npc" || currentOwnerID.Valid {
		writeError(w, http.StatusConflict, "only an unowned NPC can be restored to an active player character")
		return
	}

	var configuredUserID, configuredReason string
	if err = tx.QueryRowContext(r.Context(), `
SELECT set_config('app.user_id', $1, true),
       set_config('app.reason', $2, true)
`, operatorID, req.Reason).Scan(&configuredUserID, &configuredReason); err != nil {
		writeError(w, http.StatusInternalServerError, "could not set character lifecycle audit context")
		return
	}

	if req.TargetStatus == "npc" {
		var wikiPage any
		if req.NPCWikiPageID != "" {
			wikiPage = req.NPCWikiPageID
		}
		if _, err = tx.ExecContext(r.Context(), `
UPDATE characters
SET owner_user_id = NULL, status = 'npc', npc_wiki_page_id = $2, updated_at = now()
WHERE id = $1
`, characterID, wikiPage); err != nil {
			log.Printf("Discord character to NPC transition failed: %v", err)
			writeError(w, http.StatusConflict, "character cannot become an NPC while it has active signups or expedition membership")
			return
		}
		if _, err = tx.ExecContext(r.Context(), `
UPDATE foundry_actors
SET owner_confirmed_at = NULL, updated_at = now()
WHERE world_id = $1 AND actor_uuid = $2 AND character_id = $3
`, h.worldID, req.ActorUUID, characterID); err != nil {
			writeError(w, http.StatusInternalServerError, "could not clear player ownership confirmation")
			return
		}
	} else {
		if _, err = tx.ExecContext(r.Context(), `
UPDATE characters
SET owner_user_id = $2, status = 'active', npc_wiki_page_id = NULL,
    approved_by = $3, approved_at = now(), updated_at = now()
WHERE id = $1
`, characterID, newOwnerID, operatorID); err != nil {
			log.Printf("Discord NPC restore failed: %v", err)
			writeError(w, http.StatusConflict, "NPC cannot be restored to this owner (the owner may have no free character slot)")
			return
		}
		if _, err = tx.ExecContext(r.Context(), `
UPDATE foundry_actors
SET owner_confirmed_at = clock_timestamp(), updated_at = now()
WHERE world_id = $1 AND actor_uuid = $2 AND character_id = $3
`, h.worldID, req.ActorUUID, characterID); err != nil {
			writeError(w, http.StatusInternalServerError, "could not confirm restored character ownership")
			return
		}
	}

	action := "character.converted_to_npc"
	ownerValue := any(nil)
	if req.TargetStatus == "active" {
		action = "character.restored_from_npc"
		ownerValue = newOwnerID
	}
	if _, err = tx.ExecContext(r.Context(), `
INSERT INTO audit_log (actor_user_id, actor_kind, action, entity_type, entity_id, old_value, new_value)
VALUES ($1, 'user', $2, 'character', $3,
        jsonb_build_object('status', $4::text, 'owner_user_id', $5::text),
        jsonb_build_object('status', $6::text, 'owner_user_id', $7::text, 'actor_uuid', $8::text))
`, operatorID, action, characterID, currentStatus, nullableStringValueFromNull(currentOwnerID), req.TargetStatus, ownerValue, req.ActorUUID); err != nil {
		log.Printf("Discord character lifecycle audit insert failed: %v", err)
		writeError(w, http.StatusInternalServerError, "could not write character lifecycle audit")
		return
	}
	if err = tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not commit character lifecycle operation")
		return
	}
	response := map[string]string{"status": req.TargetStatus, "character_id": characterID, "actor_uuid": req.ActorUUID}
	if req.TargetStatus == "active" {
		response["owner_user_id"] = newOwnerID
	}
	writeJSON(w, http.StatusOK, response)
}

func nullableStringValueFromNull(value sql.NullString) any {
	if !value.Valid {
		return nil
	}
	return value.String
}
