package discordapi

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
)

const PlayerHomePath = "/api/internal/discord/player-home"

type playerHomeRequest struct {
	identityRequest
}

type playerHomeCharacter struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Portrait   *string `json:"portrait_url,omitempty"`
	Level      int     `json:"level"`
	XP         int     `json:"xp"`
	Ancestry   string  `json:"ancestry,omitempty"`
	Class      string  `json:"class,omitempty"`
	Status     string  `json:"status"`
}

type playerHomeSignup struct {
	AdventureID    string  `json:"adventure_id"`
	AdventureTitle string  `json:"adventure_title"`
	CharacterName  string  `json:"character_name"`
	State          string  `json:"state"`
	OfferExpiresAt *string `json:"offer_expires_at,omitempty"`
}

type playerHomeResponse struct {
	Status             string               `json:"status"`
	CampaignName       string               `json:"campaign_name,omitempty"`
	Characters         []playerHomeCharacter `json:"characters"`
	ActiveSlots        int                  `json:"active_slots"`
	MaxActiveSlots     int                  `json:"max_active_slots"`
	RemainingSlots     int                  `json:"remaining_slots"`
	Signups            []playerHomeSignup   `json:"signups"`
	UnreadNotifications int                 `json:"unread_notifications"`
	SectionErrors      []string             `json:"section_errors,omitempty"`
}

func (h *Handler) playerHome(w http.ResponseWriter, r *http.Request) {
	var req playerHomeRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	if err := h.validateGuild(req.GuildID, req.DiscordUserID); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}

	var userID string
	err := h.db.QueryRowContext(r.Context(), `
SELECT da.user_id::text
FROM discord_accounts da
JOIN users u ON u.id = da.user_id
WHERE da.discord_id = $1 AND da.in_guild = true AND u.status = 'active'
`, req.DiscordUserID).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusOK, playerHomeResponse{
			Status: "unregistered", Characters: []playerHomeCharacter{}, Signups: []playerHomeSignup{},
		})
		return
	}
	if err != nil {
		log.Printf("Discord player home identity lookup failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось определить аккаунт")
		return
	}

	authorizedUserID, _, ok := h.authorizeCharacterRead(w, r.Context(), req.identityRequest)
	if !ok {
		return
	}
	userID = authorizedUserID

	result := playerHomeResponse{
		Status: "registered", Characters: []playerHomeCharacter{}, Signups: []playerHomeSignup{},
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT c.id::text, c.name, c.portrait_url, c.level, c.xp,
       COALESCE(c.ancestry, ''), COALESCE(c.class, ''), c.status
FROM foundry_actors fa
JOIN characters c ON c.id = fa.character_id
WHERE fa.world_id = $1 AND c.owner_user_id = $2
  AND c.status IN ('active', 'unavailable')
  AND fa.owner_confirmed_at IS NOT NULL
  AND fa.owner_confirmed_at > COALESCE(
    (SELECT MAX(ct.created_at) FROM character_transfers ct WHERE ct.character_id = c.id),
    fa.linked_at
  )
  AND fa.snapshot->>'type' = 'character'
ORDER BY c.name, fa.actor_uuid LIMIT 25
`, h.worldID, userID)
	if err != nil {
		log.Printf("Discord player home character section failed: %v", err)
		result.SectionErrors = append(result.SectionErrors, "characters")
	} else {
		for rows.Next() {
			var item playerHomeCharacter
			var portrait sql.NullString
			if scanErr := rows.Scan(&item.ID, &item.Name, &portrait, &item.Level, &item.XP, &item.Ancestry, &item.Class, &item.Status); scanErr != nil {
				log.Printf("Discord player home character scan failed: %v", scanErr)
				result.SectionErrors = append(result.SectionErrors, "characters")
				break
			}
			if portrait.Valid {
				item.Portrait = &portrait.String
			}
			result.Characters = append(result.Characters, item)
		}
		if rowsErr := rows.Err(); rowsErr != nil {
			log.Printf("Discord player home character rows failed: %v", rowsErr)
			result.SectionErrors = append(result.SectionErrors, "characters")
		}
		_ = rows.Close()
	}

	err = h.db.QueryRowContext(r.Context(), `
SELECT
  (
    SELECT count(*)
    FROM characters c
    WHERE c.owner_user_id = $1
      AND c.status IN ('pending_approval', 'active', 'unavailable')
      AND EXISTS (
        SELECT 1 FROM foundry_actors fa
        WHERE fa.character_id = c.id AND fa.world_id = $2
          AND fa.actor_uuid IS NOT NULL AND fa.actor_uuid <> ''
          AND fa.owner_confirmed_at IS NOT NULL
          AND fa.owner_confirmed_at > COALESCE(
            (SELECT MAX(ct.created_at) FROM character_transfers ct WHERE ct.character_id = c.id),
            fa.linked_at
          )
          AND fa.snapshot->>'type' = 'character'
      )
  ),
  COALESCE((SELECT (value #>> '{}')::integer FROM campaign_settings
            WHERE key = 'max_characters_per_player'), 2)
`, userID, h.worldID).Scan(&result.ActiveSlots, &result.MaxActiveSlots)
	if err != nil {
		log.Printf("Discord player home slot section failed: %v", err)
		result.SectionErrors = append(result.SectionErrors, "slots")
	} else {
		result.RemainingSlots = result.MaxActiveSlots - result.ActiveSlots
		if result.RemainingSlots < 0 {
			result.RemainingSlots = 0
		}
	}

	rows, err = h.db.QueryContext(r.Context(), `
SELECT s.adventure_id::text, a.title, c.name, s.state, s.offer_expires_at::text
FROM adventure_signups s
JOIN adventures a ON a.id = s.adventure_id
JOIN characters c ON c.id = s.character_id
WHERE s.user_id = $1
  AND a.status IN ('published','registration_open','registration_closed','running','completed')
  AND s.state IN ('pending_confirmation','confirmed','offered','queued')
ORDER BY s.queued_at DESC, s.id
LIMIT 5
`, userID)
	if err != nil {
		log.Printf("Discord player home adventure section failed: %v", err)
		result.SectionErrors = append(result.SectionErrors, "adventures")
	} else {
		for rows.Next() {
			var item playerHomeSignup
			var expires sql.NullString
			if scanErr := rows.Scan(&item.AdventureID, &item.AdventureTitle, &item.CharacterName, &item.State, &expires); scanErr != nil {
				log.Printf("Discord player home adventure scan failed: %v", scanErr)
				result.SectionErrors = append(result.SectionErrors, "adventures")
				break
			}
			if expires.Valid {
				item.OfferExpiresAt = &expires.String
			}
			result.Signups = append(result.Signups, item)
		}
		if rowsErr := rows.Err(); rowsErr != nil {
			log.Printf("Discord player home adventure rows failed: %v", rowsErr)
			result.SectionErrors = append(result.SectionErrors, "adventures")
		}
		_ = rows.Close()
	}

	err = h.db.QueryRowContext(r.Context(), `
SELECT count(*) FROM user_notifications
WHERE user_id = $1 AND read_at IS NULL
`, userID).Scan(&result.UnreadNotifications)
	if err != nil {
		log.Printf("Discord player home notification count failed: %v", err)
		result.SectionErrors = append(result.SectionErrors, "notifications")
	}

	_ = h.db.QueryRowContext(r.Context(), `
SELECT c.name
FROM application_state st
JOIN campaigns c ON c.id = st.active_campaign_id
WHERE st.singleton_id = 1 AND c.status = 'active'
`).Scan(&result.CampaignName)

	if len(result.SectionErrors) > 0 {
		result.Status = "partial"
	}
	writeJSON(w, http.StatusOK, result)
}
