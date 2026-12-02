package discordapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

type calendarEditRequest struct {
	identityRequest
	WorldSlug   string  `json:"world_slug,omitempty"`
	Name        *string `json:"name,omitempty"`
	YearName    *string `json:"year_name,omitempty"`
	EpochName   *string `json:"epoch_name,omitempty"`
	Description *string `json:"description,omitempty"`
}

func (h *Handler) editCalendarMetadata(w http.ResponseWriter, r *http.Request) {
	var req calendarEditRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	userID, ok := h.authorize(w, r.Context(), req.identityRequest, "calendar.manage")
	if !ok {
		return
	}
	if req.Name == nil && req.YearName == nil && req.EpochName == nil && req.Description == nil {
		writeError(w, http.StatusBadRequest, "укажите хотя бы одно поле календаря")
		return
	}
	if req.Name != nil {
		*req.Name = strings.TrimSpace(*req.Name)
		if *req.Name == "" || len([]rune(*req.Name)) > 100 {
			writeError(w, http.StatusBadRequest, "название календаря обязательно и не должно превышать 100 символов")
			return
		}
	}
	if req.YearName != nil {
		*req.YearName = strings.TrimSpace(*req.YearName)
		if len([]rune(*req.YearName)) > 32 {
			writeError(w, http.StatusBadRequest, "обозначение года не должно превышать 32 символов")
			return
		}
	}
	if req.EpochName != nil {
		*req.EpochName = strings.TrimSpace(*req.EpochName)
		if len([]rune(*req.EpochName)) > 80 {
			writeError(w, http.StatusBadRequest, "название эпохи не должно превышать 80 символов")
			return
		}
	}
	if req.Description != nil {
		*req.Description = strings.TrimSpace(*req.Description)
		if len([]rune(*req.Description)) > 2000 {
			writeError(w, http.StatusBadRequest, "описание календаря не должно превышать 2000 символов")
			return
		}
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось начать изменение календаря")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var activeCampaignID string
	if err := tx.QueryRowContext(r.Context(), `
SELECT active_campaign_id::text FROM application_state WHERE singleton_id=1 FOR SHARE
`).Scan(&activeCampaignID); err != nil {
		writeError(w, http.StatusServiceUnavailable, "активная кампания не настроена")
		return
	}
	ref, err := loadActiveCampaignCalendarRef(r.Context(), tx, strings.TrimSpace(req.WorldSlug))
	if errors.Is(err, sql.ErrNoRows) && strings.TrimSpace(req.WorldSlug) != "" {
		writeError(w, http.StatusNotFound, "указанный игровой мир не входит в активную кампанию")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "активный календарь игрового мира не настроен")
		return
	}

	var oldName, oldYearName, oldEpochName, oldDescription string
	err = tx.QueryRowContext(r.Context(), `
SELECT name,COALESCE(year_name,''),COALESCE(epoch_name,''),description
FROM calendars WHERE id=$1 FOR UPDATE
`, ref.CalendarID).Scan(&oldName, &oldYearName, &oldEpochName, &oldDescription)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось прочитать метаданные календаря")
		return
	}

	name, yearName, epochName, description := oldName, oldYearName, oldEpochName, oldDescription
	if req.Name != nil {
		name = *req.Name
	}
	if req.YearName != nil {
		yearName = *req.YearName
	}
	if req.EpochName != nil {
		epochName = *req.EpochName
	}
	if req.Description != nil {
		description = *req.Description
	}
	if _, err := tx.ExecContext(r.Context(), `
UPDATE calendars
SET name=$2,year_name=NULLIF($3,''),epoch_name=NULLIF($4,''),description=$5,updated_at=now()
WHERE id=$1
`, ref.CalendarID, name, yearName, epochName, description); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось изменить метаданные календаря")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
INSERT INTO audit_log(actor_user_id,actor_kind,action,entity_type,entity_id,old_value,new_value)
VALUES($1,'user','calendar.metadata.updated','calendar',$2,
 jsonb_build_object('name',$3::text,'year_name',$4::text,'epoch_name',$5::text,'description',$6::text),
 jsonb_build_object('name',$7::text,'year_name',$8::text,'epoch_name',$9::text,'description',$10::text,'world_slug',$11::text))
`, userID, ref.CalendarID, oldName, oldYearName, oldEpochName, oldDescription, name, yearName, epochName, description, ref.WorldSlug); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось записать аудит изменения календаря")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить изменения календаря")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "updated",
		"world_slug": ref.WorldSlug,
		"calendar": map[string]string{
			"name": name, "year_name": yearName, "epoch_name": epochName, "description": description,
		},
	})
}
