package discordapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/alex-jienexa/foundry-marches/internal/foundrysync/pf2e"
	"github.com/alex-jienexa/foundry-marches/internal/foundrysync/relay"
)

type itemSearchRequest struct {
	identityRequest
	Query string `json:"query"`
	Page  int    `json:"page"`
}

type itemSearchResponse struct {
	Items    []relay.ItemReference `json:"items"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
	Total    int                   `json:"total"`
	HasNext  bool                  `json:"has_next"`
}

type itemDetailRequest struct { identityRequest; UUID string `json:"uuid"` }

func (h *Handler) getItemDetail(w http.ResponseWriter, r *http.Request) {
	var req itemDetailRequest
	if !decodeRequest(w, r, &req) { return }
	if _, _, ok := h.authorizeCharacterRead(w, r.Context(), req.identityRequest); !ok { return }
	if strings.TrimSpace(req.UUID) == "" || len(req.UUID) > 512 { writeError(w, http.StatusBadRequest, "неверный UUID предмета"); return }
	if h.itemDetail == nil { writeError(w, http.StatusServiceUnavailable, "просмотр предметов Foundry временно недоступен"); return }
	item, err := h.itemDetail.GetItem(r.Context(), req.UUID)
	if err != nil { writeError(w, http.StatusBadGateway, "не удалось получить предмет из Foundry"); return }
	writeJSON(w, http.StatusOK, map[string]any{"uuid":req.UUID,"id":item.Foundry.ID,"name":item.Foundry.Name,"type":item.Foundry.Type,"image":item.Foundry.Image,"quantity":item.Character.Quantity,"level":item.Character.Level,"category":item.Character.Category,"slug":item.Character.Slug,"compendium_source":item.Character.CompendiumSource,"system":item.Foundry.System,"raw":item.RawSnapshot})
}

func (h *Handler) searchItems(w http.ResponseWriter, r *http.Request) {
	var req itemSearchRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	if _, _, ok := h.authorizeCharacterRead(w, r.Context(), req.identityRequest); !ok {
		return
	}
	query := strings.TrimSpace(req.Query)
	if len([]rune(query)) < 2 || len([]rune(query)) > 120 {
		writeError(w, http.StatusBadRequest, "поисковый запрос должен содержать от 2 до 120 символов")
		return
	}
	if h.itemSearch == nil {
		writeError(w, http.StatusServiceUnavailable, "поиск предметов Foundry временно недоступен")
		return
	}
	items, err := h.itemSearch.SearchItems(r.Context(), query)
	if errors.Is(err, relay.ErrItemSearchLimitReached) {
		writeError(w, http.StatusUnprocessableEntity, "слишком много совпадений; уточни поисковый запрос")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "не удалось получить предметы из Foundry Relay")
		return
	}
	const pageSize = 10
	page := req.Page
	if page < 1 {
		page = 1
	}
	if page > 50 {
		writeError(w, http.StatusBadRequest, "номер страницы должен быть от 1 до 50")
		return
	}
	start := (page - 1) * pageSize
	if start > len(items) {
		start = len(items)
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	writeJSON(w, http.StatusOK, itemSearchResponse{
		Items: items[start:end], Page: page, PageSize: pageSize, Total: len(items), HasNext: end < len(items),
	})
}
