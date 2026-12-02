package discordapi

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
)

type campaignStateRequest struct{ identityRequest }
type campaignActivateRequest struct {
	identityRequest
	CampaignSlug string `json:"campaign_slug"`
}
type campaignOption struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
type campaignWorldOption struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	IsDefault bool   `json:"is_default"`
}
type campaignStateResponse struct {
	ActiveCampaign campaignOption        `json:"active_campaign"`
	Campaigns      []campaignOption      `json:"campaigns"`
	Worlds         []campaignWorldOption `json:"worlds"`
}
type campaignActivateResponse struct {
	Status         string         `json:"status"`
	ActiveCampaign campaignOption `json:"active_campaign"`
}

func (h *Handler) getCampaignState(w http.ResponseWriter, r *http.Request) {
	var req campaignStateRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	if err := h.validateGuild(req.GuildID, req.DiscordUserID); err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	var registered bool
	if err := h.db.QueryRowContext(r.Context(), `
SELECT EXISTS (
 SELECT 1 FROM discord_accounts da JOIN users u ON u.id=da.user_id
 WHERE da.discord_id=$1 AND da.in_guild=true AND u.status='active'
)`, req.DiscordUserID).Scan(&registered); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить регистрацию Discord")
		return
	}
	if !registered {
		writeError(w, http.StatusForbidden, "сначала зарегистрируйтесь командой /register")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось открыть снимок кампании")
		return
	}
	defer func() { _ = tx.Rollback() }()
	var result campaignStateResponse
	err = tx.QueryRowContext(r.Context(), `
SELECT c.id::text,c.slug,c.name,c.description FROM application_state s
JOIN campaigns c ON c.id=s.active_campaign_id WHERE s.singleton_id=1
`).Scan(&result.ActiveCampaign.ID, &result.ActiveCampaign.Slug, &result.ActiveCampaign.Name, &result.ActiveCampaign.Description)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusServiceUnavailable, "активная кампания не настроена")
		return
	}
	if err != nil {
		log.Printf("Discord active campaign query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось прочитать активную кампанию")
		return
	}
	rows, err := tx.QueryContext(r.Context(), `
SELECT id::text,slug,name,description FROM campaigns WHERE status='active' ORDER BY name,slug
`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить список кампаний")
		return
	}
	for rows.Next() {
		var item campaignOption
		if err := rows.Scan(&item.ID, &item.Slug, &item.Name, &item.Description); err != nil {
			rows.Close()
			writeError(w, http.StatusInternalServerError, "не удалось прочитать список кампаний")
			return
		}
		result.Campaigns = append(result.Campaigns, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		writeError(w, http.StatusInternalServerError, "не удалось прочитать список кампаний")
		return
	}
	rows.Close()
	rows, err = tx.QueryContext(r.Context(), `
SELECT gw.id::text,gw.slug,gw.name,cw.is_default
FROM campaign_worlds cw JOIN game_worlds gw ON gw.id=cw.world_id
WHERE cw.campaign_id=$1 ORDER BY cw.is_default DESC,gw.name,gw.slug
`, result.ActiveCampaign.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить игровые миры кампании")
		return
	}
	for rows.Next() {
		var item campaignWorldOption
		if err := rows.Scan(&item.ID, &item.Slug, &item.Name, &item.IsDefault); err != nil {
			rows.Close()
			writeError(w, http.StatusInternalServerError, "не удалось прочитать игровые миры кампании")
			return
		}
		result.Worlds = append(result.Worlds, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		writeError(w, http.StatusInternalServerError, "не удалось прочитать игровые миры кампании")
		return
	}
	rows.Close()
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось завершить чтение кампании")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) activateCampaign(w http.ResponseWriter, r *http.Request) {
	var req campaignActivateRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, "settings.manage")
	if !ok {
		return
	}
	slug := strings.TrimSpace(req.CampaignSlug)
	if slug == "" || len([]rune(slug)) > 80 {
		writeError(w, http.StatusBadRequest, "campaign_slug обязателен и должен содержать не более 80 символов")
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать переключение кампании")
		return
	}
	defer func() { _ = tx.Rollback() }()
	var previousID string
	if err := tx.QueryRowContext(r.Context(), `
SELECT active_campaign_id::text FROM application_state WHERE singleton_id=1 FOR UPDATE
`).Scan(&previousID); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusServiceUnavailable, "активная кампания не настроена")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось заблокировать активную кампанию")
		return
	}
	var target campaignOption
	var status string
	err = tx.QueryRowContext(r.Context(), `
SELECT id::text,slug,name,description,status FROM campaigns WHERE slug=$1 FOR SHARE
`, slug).Scan(&target.ID, &target.Slug, &target.Name, &target.Description, &status)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "кампания не найдена")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить выбранную кампанию")
		return
	}
	if status != "active" {
		writeError(w, http.StatusConflict, "архивную кампанию нельзя сделать активной")
		return
	}
	var hasDefaultWorld bool
	if err := tx.QueryRowContext(r.Context(), `
SELECT EXISTS (SELECT 1 FROM campaign_worlds WHERE campaign_id=$1 AND is_default)
`, target.ID).Scan(&hasDefaultWorld); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось проверить игровой мир кампании")
		return
	}
	if !hasDefaultWorld {
		writeError(w, http.StatusConflict, "у кампании не настроен основной игровой мир")
		return
	}
	if previousID == target.ID {
		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, "не удалось завершить операцию")
			return
		}
		writeJSON(w, http.StatusOK, campaignActivateResponse{Status: "unchanged", ActiveCampaign: target})
		return
	}
	var configuredUserID, campaignWriteContext string
	if err := tx.QueryRowContext(r.Context(), `
SELECT set_config('app.user_id',$1,true),set_config('app.campaign_write','on',true)
`, userID).Scan(&configuredUserID, &campaignWriteContext); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось подготовить авторизованное переключение кампании")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
UPDATE application_state SET active_campaign_id=$1,updated_by=$2,updated_at=now() WHERE singleton_id=1
`, target.ID, userID); err != nil {
		log.Printf("Discord active campaign update failed: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось переключить активную кампанию")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log(actor_user_id,actor_kind,action,entity_type,entity_id,old_value,new_value)
VALUES($1,'user','campaign.activated','campaign',$2,
       jsonb_build_object('campaign_id',$3::text),
       jsonb_build_object('campaign_id',$4::text,'campaign_slug',$5::text))
`, userID, target.ID, previousID, target.ID, target.Slug); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит переключения кампании")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить активную кампанию")
		return
	}
	writeJSON(w, http.StatusOK, campaignActivateResponse{Status: "activated", ActiveCampaign: target})
}
