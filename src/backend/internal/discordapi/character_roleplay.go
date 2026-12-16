package discordapi

import (
	"database/sql"
	"log"
	"net/http"
	"strings"
)

const CharacterRoleplayPath = "/api/internal/discord/characters/roleplay"

type characterRoleplayRequest struct {
	identityRequest
	Action     string `json:"action"`
	Query      string `json:"query,omitempty"`
	ActorUUID  string `json:"actor_uuid,omitempty"`
	ActorAlias string `json:"actor_alias,omitempty"`
}

type roleplayActor struct {
	ActorUUID string `json:"actor_uuid"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Image     string `json:"image,omitempty"`
}

type characterRoleplayRosterResponse struct {
	Actors    []roleplayActor `json:"actors"`
	CanManage bool            `json:"can_manage"`
}

// characterRoleplayRoster reads active Actors from the synchronized Foundry world cache.
// Players see only their own explicitly confirmed characters; users with
// foundry.manage may also select NPCs and unlinked world Actors.
func (h *Handler) characterRoleplayRoster(w http.ResponseWriter, r *http.Request) {
	var req characterRoleplayRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	req.Query = strings.TrimSpace(req.Query)
	req.ActorUUID = strings.TrimSpace(req.ActorUUID)
	req.ActorAlias = strings.TrimSpace(req.ActorAlias)
	if req.Action == "public_resolve" {
		h.resolvePublicRoleplayActor(w, r, req.ActorAlias)
		return
	}
	userID, canManage, ok := h.authorizeCharacterRead(w, r.Context(), req.identityRequest)
	if !ok {
		return
	}
	if req.Action != "list" && req.Action != "resolve" {
		writeError(w, http.StatusBadRequest, "action must be list or resolve")
		return
	}
	if req.Action == "resolve" && req.ActorUUID == "" {
		writeError(w, http.StatusBadRequest, "Actor UUID is required")
		return
	}
	if len([]rune(req.Query)) > 80 {
		writeError(w, http.StatusBadRequest, "search query is too long")
		return
	}

	query := `
SELECT fa.actor_uuid,
       COALESCE(NULLIF(fa.snapshot->>'name', ''), c.name, fa.actor_uuid),
       COALESCE(c.status, 'npc'),
       COALESCE(
         NULLIF(fa.snapshot->'prototypeToken'->'texture'->>'src', ''),
         NULLIF(fa.snapshot->'prototypeToken'->>'img', ''),
         NULLIF(fa.snapshot->>'img', ''),
         NULLIF(c.portrait_url, '')
       )
FROM foundry_actors fa
LEFT JOIN characters c ON c.id = fa.character_id
WHERE fa.world_id = $1
  AND fa.snapshot->>'type' IN ('character', 'npc')
  AND (
    (
      $2::boolean
      AND (c.id IS NULL OR c.status IN ('active', 'npc'))
    )
    OR (
      NOT $2::boolean
      AND c.status = 'active'
      AND c.owner_user_id = $3
      AND fa.owner_confirmed_at IS NOT NULL
      AND fa.owner_confirmed_at > COALESCE(
        (SELECT MAX(ct.created_at) FROM character_transfers ct WHERE ct.character_id = c.id),
        fa.linked_at
      )
    )
  )
  AND ($4 = '' OR fa.actor_uuid = $4)
  AND ($5 = '' OR COALESCE(NULLIF(fa.snapshot->>'name', ''), c.name, fa.actor_uuid) ILIKE '%' || $5 || '%')
ORDER BY COALESCE(NULLIF(fa.snapshot->>'name', ''), c.name, fa.actor_uuid), fa.actor_uuid
LIMIT CASE WHEN $2::boolean THEN 24 ELSE 25 END
`
	rows, err := h.db.QueryContext(r.Context(), query, h.worldID, canManage, userID, req.ActorUUID, req.Query)
	if err != nil {
		log.Printf("Discord character roleplay roster query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load active Foundry Actors")
		return
	}
	defer rows.Close()

	actors := make([]roleplayActor, 0, 25)
	for rows.Next() {
		var item roleplayActor
		var image sql.NullString
		if err := rows.Scan(&item.ActorUUID, &item.Name, &item.Status, &image); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read active Foundry Actors")
			return
		}
		if image.Valid {
			item.Image = image.String
		}
		actors = append(actors, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not read active Foundry Actors")
		return
	}
	if req.Action == "resolve" {
		if len(actors) != 1 {
			writeError(w, http.StatusForbidden, "this character is not available to your account")
			return
		}
		writeJSON(w, http.StatusOK, actors[0])
		return
	}
	writeJSON(w, http.StatusOK, characterRoleplayRosterResponse{Actors: actors, CanManage: canManage})
}

// resolvePublicRoleplayActor is available only behind the internal Discord service-token
// middleware. It maps a public Foundry speaker alias to one unambiguous active Actor.
func (h *Handler) resolvePublicRoleplayActor(w http.ResponseWriter, r *http.Request, alias string) {
	if alias == "" || len([]rune(alias)) > 80 {
		writeError(w, http.StatusBadRequest, "a valid public speaker alias is required")
		return
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT fa.actor_uuid,
       COALESCE(NULLIF(fa.snapshot->>'name', ''), c.name, fa.actor_uuid),
       COALESCE(c.status, 'npc'),
       COALESCE(
         NULLIF(fa.snapshot->'prototypeToken'->'texture'->>'src', ''),
         NULLIF(fa.snapshot->'prototypeToken'->>'img', ''),
         NULLIF(fa.snapshot->>'img', ''),
         NULLIF(c.portrait_url, '')
       )
FROM foundry_actors fa
LEFT JOIN characters c ON c.id = fa.character_id
WHERE fa.world_id = $1
  AND fa.snapshot->>'type' IN ('character', 'npc')
  AND (c.id IS NULL OR c.status IN ('active', 'npc'))
  AND lower(COALESCE(NULLIF(fa.snapshot->>'name', ''), c.name, fa.actor_uuid)) = lower($2)
ORDER BY fa.actor_uuid
LIMIT 2
`, h.worldID, alias)
	if err != nil {
		log.Printf("Discord public roleplay Actor lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "could not resolve public Foundry speaker")
		return
	}
	defer rows.Close()
	var actors []roleplayActor
	for rows.Next() {
		var item roleplayActor
		var image sql.NullString
		if err := rows.Scan(&item.ActorUUID, &item.Name, &item.Status, &image); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read public Foundry speaker")
			return
		}
		if image.Valid {
			item.Image = image.String
		}
		actors = append(actors, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not read public Foundry speaker")
		return
	}
	if len(actors) != 1 {
		writeError(w, http.StatusNotFound, "public Foundry speaker is not uniquely mapped to an active Actor")
		return
	}
	writeJSON(w, http.StatusOK, actors[0])
}
