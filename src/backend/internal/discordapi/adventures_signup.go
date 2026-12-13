package discordapi

import (
	"database/sql"
	"net/http"
	"strings"
)

const AdventureSignupPath = "/api/internal/discord/adventure/signup"

type adventureSignupRequest struct {
	identityRequest
	Action      string `json:"action"`
	AdventureID string `json:"adventure_id,omitempty"`
	SignupID    string `json:"signup_id,omitempty"`
	CharacterID string `json:"character_id,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

type adventureListItem struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	StartsAt    *string `json:"starts_at"`
	DurationMin *int    `json:"duration_min"`
	MinLevel    int     `json:"min_level"`
	MaxLevel    int     `json:"max_level"`
	Seats       int     `json:"seats"`
	Occupied    int     `json:"occupied"`
	MyState     *string `json:"my_signup_state"`
}

type adventureDetailsResponse struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	Hook            string  `json:"hook"`
	MeetingPlace    string  `json:"meeting_place"`
	Status          string  `json:"status"`
	StartsAt        *string `json:"starts_at"`
	DurationMin     *int    `json:"duration_min"`
	MinLevel        int     `json:"min_level"`
	MaxLevel        int     `json:"max_level"`
	Seats           int     `json:"seats"`
	Occupied        int     `json:"occupied"`
	MyState         *string `json:"my_signup_state"`
	MyQueuePosition *int    `json:"my_queue_position"`
	OfferExpiresAt  *string `json:"offer_expires_at"`
}

type adventureOwnSignup struct {
	SignupID       string  `json:"signup_id"`
	AdventureID    string  `json:"adventure_id"`
	AdventureTitle string  `json:"adventure_title"`
	CharacterID    string  `json:"character_id"`
	CharacterName  string  `json:"character_name"`
	State          string  `json:"state"`
	QueuedAt       string  `json:"queued_at"`
	OfferExpiresAt *string `json:"offer_expires_at"`
	LevelAtSignup  int     `json:"level_at_signup"`
}

func (h *Handler) adventureSignup(w http.ResponseWriter, r *http.Request) {
	var req adventureSignupRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	req.AdventureID = strings.TrimSpace(req.AdventureID)
	req.SignupID = strings.TrimSpace(req.SignupID)
	req.CharacterID = strings.TrimSpace(req.CharacterID)
	req.Reason = strings.TrimSpace(req.Reason)

	switch req.Action {
	case "gm_list":
		h.listGMAdventures(w, r, req.identityRequest)
		return
	case "manage_list", "edit_list", "reserve_list":
		permission := map[string]string{
			"manage_list":  "adventures.publish",
			"edit_list":    "adventures.edit_others",
			"reserve_list": "adventures.approve_signups",
		}[req.Action]
		_, ok := h.authorize(w, r.Context(), req.identityRequest, permission)
		if ok {
			h.listGMAdventuresForUser(w, r)
		}
		return
	}
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, "adventures.signup")
	if !ok {
		return
	}

	switch req.Action {
	case "list":
		h.listPublishedAdventures(w, r, userID)
		return
	case "mine":
		h.listOwnAdventureSignups(w, r, userID)
		return
	case "details":
		if req.AdventureID == "" {
			writeError(w, http.StatusBadRequest, "adventure_id обязателен")
			return
		}
		h.getPublishedAdventureDetails(w, r, userID, req.AdventureID)
		return
	case "apply":
		if req.AdventureID == "" || req.CharacterID == "" {
			writeError(w, http.StatusBadRequest, "adventure_id и character_id обязательны")
			return
		}
		h.applyAdventureSignup(w, r, userID, req)
	case "withdraw":
		if req.SignupID == "" {
			writeError(w, http.StatusBadRequest, "signup_id обязателен")
			return
		}
		h.withdrawAdventureSignup(w, r, userID, req)
	case "accept", "decline":
		if req.SignupID == "" {
			writeError(w, http.StatusBadRequest, "signup_id обязателен")
			return
		}
		h.decideAdventureSignup(w, r, userID, req)
	default:
		writeError(w, http.StatusBadRequest, "action должен быть list, gm_list, details, mine, apply, withdraw, accept или decline")
	}
}

func (h *Handler) listGMAdventures(w http.ResponseWriter, r *http.Request, req identityRequest) {
	_, ok := h.authorizeItemGM(w, r.Context(), req)
	if !ok {
		return
	}
	h.listGMAdventuresForUser(w, r)
}

func (h *Handler) listGMAdventuresForUser(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(), `
SELECT a.id::text, a.title, a.description, a.status,
       a.starts_at::text, a.duration_min, a.min_level, a.max_level, a.seats,
       count(s.id) FILTER (WHERE s.state IN ('pending_confirmation','confirmed','offered'))::integer
FROM adventures a
JOIN application_state st ON st.singleton_id=1 AND st.active_campaign_id=a.campaign_id
LEFT JOIN adventure_signups s ON s.adventure_id=a.id
-- Adventure worlds are game_worlds IDs; h.worldID is a Foundry integration ID.
-- Scope by the active campaign, which may contain multiple game worlds.
WHERE a.campaign_id=st.active_campaign_id
  -- Include every lifecycle state: GMs need to reopen drafts and inspect completed adventures.
GROUP BY a.id
ORDER BY CASE a.status
  WHEN 'running' THEN 0 WHEN 'registration_open' THEN 1 WHEN 'registration_closed' THEN 2
  WHEN 'completed' THEN 3 ELSE 4 END, a.starts_at NULLS LAST, a.created_at DESC
`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить приключения мастера")
		return
	}
	defer rows.Close()
	items := make([]adventureListItem, 0)
	for rows.Next() {
		var item adventureListItem
		var starts sql.NullString
		var duration sql.NullInt64
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.Status, &starts,
			&duration, &item.MinLevel, &item.MaxLevel, &item.Seats, &item.Occupied); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать приключения мастера")
			return
		}
		if starts.Valid {
			item.StartsAt = &starts.String
		}
		if duration.Valid {
			value := int(duration.Int64)
			item.DurationMin = &value
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать приключения мастера")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"adventures": items})
}

func (h *Handler) listPublishedAdventures(w http.ResponseWriter, r *http.Request, userID string) {
	rows, err := h.db.QueryContext(r.Context(), `
SELECT a.id::text, a.title, a.description, a.status,
       a.starts_at::text, a.duration_min, a.min_level, a.max_level, a.seats,
       count(s.id) FILTER (WHERE s.state IN ('pending_confirmation','confirmed','offered'))::integer,
       mine.state
FROM adventures a
JOIN application_state st ON st.singleton_id=1
JOIN campaigns c ON c.id=a.campaign_id AND c.id=st.active_campaign_id
LEFT JOIN adventure_signups s ON s.adventure_id=a.id
LEFT JOIN LATERAL (
  SELECT state FROM adventure_signups
  WHERE adventure_id=a.id AND user_id=$1
    AND state IN ('pending_confirmation','confirmed','offered','queued')
  ORDER BY queued_at DESC, id LIMIT 1
) mine ON true
WHERE a.status IN ('published','registration_open','registration_closed')
GROUP BY a.id, mine.state
ORDER BY a.starts_at NULLS LAST, a.created_at DESC
`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить опубликованные приключения")
		return
	}
	defer rows.Close()
	items := make([]adventureListItem, 0)
	for rows.Next() {
		var item adventureListItem
		var starts sql.NullString
		var duration sql.NullInt64
		var mine sql.NullString
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.Status, &starts,
			&duration, &item.MinLevel, &item.MaxLevel, &item.Seats, &item.Occupied, &mine); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать список приключений")
			return
		}
		if starts.Valid {
			item.StartsAt = &starts.String
		}
		if duration.Valid {
			value := int(duration.Int64)
			item.DurationMin = &value
		}
		if mine.Valid {
			item.MyState = &mine.String
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать список приключений")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"adventures": items})
}

func (h *Handler) getPublishedAdventureDetails(w http.ResponseWriter, r *http.Request, userID, adventureID string) {
	var item adventureDetailsResponse
	var description, hook, meetingPlace sql.NullString
	var starts, myState, offerExpires sql.NullString
	var duration, queuePosition sql.NullInt64
	err := h.db.QueryRowContext(r.Context(), `
		SELECT a.id::text, a.title, COALESCE(a.description,''), COALESCE(a.hook,''), COALESCE(a.meeting_place,''), a.status,
		       a.starts_at::text, a.duration_min, a.min_level, a.max_level, a.seats,
		       count(s.id) FILTER (WHERE s.state IN ('pending_confirmation','confirmed','offered'))::integer,
		       mine.state, mine.queue_position, mine.offer_expires_at::text
		FROM adventures a
		JOIN application_state st ON st.singleton_id=1
		JOIN campaigns c ON c.id=a.campaign_id AND c.id=st.active_campaign_id
		LEFT JOIN adventure_signups s ON s.adventure_id=a.id
		LEFT JOIN LATERAL (
		  SELECT own.state, own.offer_expires_at, positions.position AS queue_position
		  FROM adventure_signups own
		  LEFT JOIN (
		    SELECT id, row_number() OVER (ORDER BY manual_order NULLS LAST, queued_at, id)::integer AS position
		    FROM adventure_signups
		    WHERE adventure_id=a.id AND state='queued'
		  ) positions ON positions.id=own.id
		  WHERE own.adventure_id=a.id AND own.user_id=$2
		    AND own.state IN ('pending_confirmation','confirmed','offered','queued','revoked')
		  ORDER BY own.queued_at DESC, own.id
		  LIMIT 1
		) mine ON true
		WHERE a.id=$1 AND (a.status IN ('published','registration_open','registration_closed') OR EXISTS (
			SELECT 1 FROM adventure_signups visible
			WHERE visible.adventure_id=a.id AND visible.user_id=$2
			  AND visible.state IN ('pending_confirmation','confirmed','offered','queued','revoked')
		))
		GROUP BY a.id, mine.state, mine.queue_position, mine.offer_expires_at
	`, adventureID, userID).Scan(
		&item.ID, &item.Title, &description, &hook, &meetingPlace, &item.Status,
		&starts, &duration, &item.MinLevel, &item.MaxLevel, &item.Seats, &item.Occupied,
		&myState, &queuePosition, &offerExpires,
	)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "приключение не найдено или недоступно")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить подробности приключения")
		return
	}
	item.Description = description.String
	item.Hook = hook.String
	item.MeetingPlace = meetingPlace.String
	if starts.Valid {
		item.StartsAt = &starts.String
	}
	if duration.Valid {
		value := int(duration.Int64)
		item.DurationMin = &value
	}
	if myState.Valid {
		item.MyState = &myState.String
	}
	if queuePosition.Valid {
		value := int(queuePosition.Int64)
		item.MyQueuePosition = &value
	}
	if offerExpires.Valid {
		item.OfferExpiresAt = &offerExpires.String
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) listOwnAdventureSignups(w http.ResponseWriter, r *http.Request, userID string) {
	rows, err := h.db.QueryContext(r.Context(), `
SELECT s.id::text, s.adventure_id::text, a.title, s.character_id::text, c.name,
       s.state, s.queued_at::text, s.offer_expires_at::text, s.level_at_signup
FROM adventure_signups s
JOIN adventures a ON a.id=s.adventure_id
JOIN characters c ON c.id=s.character_id
WHERE s.user_id=$1
  AND a.status IN ('published','registration_open','registration_closed','running','completed')
  AND s.state IN ('pending_confirmation','confirmed','offered','queued')
ORDER BY s.queued_at DESC, s.id
`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить ваши заявки")
		return
	}
	defer rows.Close()
	items := make([]adventureOwnSignup, 0)
	for rows.Next() {
		var item adventureOwnSignup
		var expires sql.NullString
		if err := rows.Scan(&item.SignupID, &item.AdventureID, &item.AdventureTitle,
			&item.CharacterID, &item.CharacterName, &item.State, &item.QueuedAt,
			&expires, &item.LevelAtSignup); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось прочитать ваши заявки")
			return
		}
		if expires.Valid {
			item.OfferExpiresAt = &expires.String
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать ваши заявки")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"signups": items})
}

func (h *Handler) applyAdventureSignup(w http.ResponseWriter, r *http.Request, userID string, req adventureSignupRequest) {
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать подачу заявки")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(), `
SELECT set_config('app.user_id',$1,true), set_config('app.reason','Подача заявки на приключение',true)
`, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст пользователя")
		return
	}
	var signupID string
	if err := tx.QueryRowContext(r.Context(), `
SELECT create_adventure_signup($1,$2)::text
`, req.AdventureID, req.CharacterID).Scan(&signupID); err != nil {
		writeError(w, http.StatusConflict, "не удалось подать заявку: проверьте регистрацию, персонажа и ограничения группы")
		return
	}
	var state string
	if err := tx.QueryRowContext(r.Context(), "SELECT state FROM adventure_signups WHERE id=$1", signupID).Scan(&state); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось определить состояние заявки")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить заявку")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": state, "signup_id": signupID})
}

func (h *Handler) withdrawAdventureSignup(w http.ResponseWriter, r *http.Request, userID string, req adventureSignupRequest) {
	reason := req.Reason
	if len([]rune(reason)) > 300 {
		writeError(w, http.StatusBadRequest, "reason не должен превышать 300 символов")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать отзыв заявки")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(), "SELECT set_config('app.user_id',$1,true)", userID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст пользователя")
		return
	}
	var state string
	if err := tx.QueryRowContext(r.Context(), "SELECT withdraw_adventure_signup($1,$2)", req.SignupID, reason).Scan(&state); err != nil {
		writeError(w, http.StatusConflict, "не удалось отозвать заявку")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить отзыв заявки")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": state, "signup_id": req.SignupID})
}

func (h *Handler) decideAdventureSignup(w http.ResponseWriter, r *http.Request, userID string, req adventureSignupRequest) {
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать обработку предложения")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(), "SELECT set_config('app.user_id',$1,true)", userID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось установить контекст пользователя")
		return
	}
	var state string
	if err := tx.QueryRowContext(r.Context(), "SELECT decide_adventure_signup_offer($1,$2)", req.SignupID, req.Action).Scan(&state); err != nil {
		writeError(w, http.StatusConflict, "предложение больше недействительно или не принадлежит вам")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить решение по предложению")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": state, "signup_id": req.SignupID})
}
