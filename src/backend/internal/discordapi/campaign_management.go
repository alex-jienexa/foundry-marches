package discordapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

type campaignCreateRequest struct {
	identityRequest
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	WorldSlug   string `json:"world_slug"`
}

type campaignEditRequest struct {
	identityRequest
	Slug        string  `json:"slug"`
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

func (h *Handler) createCampaign(w http.ResponseWriter, r *http.Request) {
	var req campaignCreateRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, "settings.manage")
	if !ok {
		return
	}

	slug := strings.TrimSpace(req.Slug)
	name := strings.TrimSpace(req.Name)
	description := strings.TrimSpace(req.Description)
	worldSlug := strings.TrimSpace(req.WorldSlug)
	if !validCampaignSlug(slug) {
		writeError(w, http.StatusBadRequest, "slug должен содержать 1–80 символов: строчные латинские буквы, цифры и дефисы")
		return
	}
	if name == "" || len([]rune(name)) > 100 {
		writeError(w, http.StatusBadRequest, "название кампании обязательно и не должно превышать 100 символов")
		return
	}
	if len([]rune(description)) > 2000 {
		writeError(w, http.StatusBadRequest, "описание кампании не должно превышать 2000 символов")
		return
	}
	if worldSlug == "" || len([]rune(worldSlug)) > 80 {
		writeError(w, http.StatusBadRequest, "world_slug существующего игрового мира обязателен")
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать создание кампании")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var worldID string
	err = tx.QueryRowContext(r.Context(), `
SELECT id::text FROM game_worlds WHERE slug=$1 FOR SHARE
`, worldSlug).Scan(&worldID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "игровой мир не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить игровой мир")
		return
	}

	var campaignID string
	err = tx.QueryRowContext(r.Context(), `
INSERT INTO campaigns(slug,name,description,status,created_by)
VALUES($1,$2,$3,'active',$4)
ON CONFLICT(slug) DO NOTHING
RETURNING id::text
`, slug, name, description, userID).Scan(&campaignID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusConflict, "кампания с таким кодом уже существует")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать кампанию")
		return
	}

	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO campaign_worlds(campaign_id,world_id,is_default) VALUES($1,$2,true)
`, campaignID, worldID); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось назначить основной игровой мир")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log(actor_user_id,actor_kind,action,entity_type,entity_id,new_value)
VALUES($1,'user','campaign.created','campaign',$2,
       jsonb_build_object('slug',$3::text,'name',$4::text,'description',$5::text,'default_world_slug',$6::text))
`, userID, campaignID, slug, name, description, worldSlug); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит создания кампании")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить кампанию")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"status":             "created",
		"campaign":           campaignOption{ID: campaignID, Slug: slug, Name: name, Description: description},
		"default_world_slug": worldSlug,
	})
}

func (h *Handler) editCampaign(w http.ResponseWriter, r *http.Request) {
	var req campaignEditRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, "settings.manage")
	if !ok {
		return
	}

	slug := strings.TrimSpace(req.Slug)
	if !validCampaignSlug(slug) {
		writeError(w, http.StatusBadRequest, "slug кампании обязателен и должен иметь допустимый формат")
		return
	}
	if req.Name == nil && req.Description == nil {
		writeError(w, http.StatusBadRequest, "укажите name и/или description")
		return
	}
	if req.Name != nil {
		*req.Name = strings.TrimSpace(*req.Name)
		if *req.Name == "" || len([]rune(*req.Name)) > 100 {
			writeError(w, http.StatusBadRequest, "название кампании обязательно и не должно превышать 100 символов")
			return
		}
	}
	if req.Description != nil {
		*req.Description = strings.TrimSpace(*req.Description)
		if len([]rune(*req.Description)) > 2000 {
			writeError(w, http.StatusBadRequest, "описание кампании не должно превышать 2000 символов")
			return
		}
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать изменение кампании")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var campaignID, oldName, oldDescription string
	err = tx.QueryRowContext(r.Context(), `
SELECT id::text,name,description FROM campaigns WHERE slug=$1 FOR UPDATE
`, slug).Scan(&campaignID, &oldName, &oldDescription)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "кампания не найдена")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать кампанию")
		return
	}

	name, description := oldName, oldDescription
	if req.Name != nil {
		name = *req.Name
	}
	if req.Description != nil {
		description = *req.Description
	}
	if _, err := tx.ExecContext(r.Context(), `
UPDATE campaigns SET name=$2,description=$3,updated_at=now() WHERE id=$1
`, campaignID, name, description); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось изменить кампанию")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log(actor_user_id,actor_kind,action,entity_type,entity_id,old_value,new_value)
VALUES($1,'user','campaign.updated','campaign',$2,
       jsonb_build_object('name',$3::text,'description',$4::text),
       jsonb_build_object('name',$5::text,'description',$6::text))
`, userID, campaignID, oldName, oldDescription, name, description); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит изменения кампании")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить изменения кампании")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "updated",
		"campaign": campaignOption{ID: campaignID, Slug: slug, Name: name, Description: description},
	})
}

func validCampaignSlug(slug string) bool {
	if slug == "" || len(slug) > 80 || slug[0] == '-' || slug[len(slug)-1] == '-' {
		return false
	}
	for _, r := range slug {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return true
}
