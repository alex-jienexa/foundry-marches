package discordapi

import (
	"errors"
	"log"
	"net/http"
	"sort"
	"strings"

	"github.com/alex-jienexa/foundry-marches/internal/foundrysync/relay"
)

type itemSearchRequest struct {
	identityRequest
	Query  string `json:"query"`
	Page   int    `json:"page"`
	Type   string `json:"type,omitempty"`
	Source string `json:"source,omitempty"`
	Sort   string `json:"sort,omitempty"`
}

type itemSearchResponse struct {
	Items    []relay.ItemReference `json:"items"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
	Total    int                   `json:"total"`
	HasNext  bool                  `json:"has_next"`
}

type itemDetailRequest struct {
	identityRequest
	UUID string `json:"uuid"`
}

func (h *Handler) getItemDetail(w http.ResponseWriter, r *http.Request) {
	var req itemDetailRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	if strings.HasPrefix(strings.TrimSpace(req.UUID), "Compendium.") {
		if _, _, ok := h.authorizeCharacterRead(w, r.Context(), req.identityRequest); !ok {
			return
		}
	} else if _, ok := h.authorizeItemGM(w, r.Context(), req.identityRequest); !ok {
		return
	}
	if strings.TrimSpace(req.UUID) == "" || len(req.UUID) > 512 {
		writeError(w, http.StatusBadRequest, "неверный UUID предмета")
		return
	}
	if h.itemDetail == nil {
		writeError(w, http.StatusServiceUnavailable, "просмотр предметов Foundry временно недоступен")
		return
	}
	item, err := h.itemDetail.GetItem(r.Context(), req.UUID)
	if err != nil {
		log.Printf("Foundry Item detail failed for uuid=%q: %v", req.UUID, err)
		writeError(w, http.StatusBadGateway, "не удалось получить предмет из Foundry")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"uuid": req.UUID, "id": item.Foundry.ID, "name": item.Foundry.Name,
		"type": item.Foundry.Type, "image": item.Foundry.Image,
		"quantity": item.Character.Quantity, "level": item.Character.Level,
		"category": item.Character.Category, "slug": item.Character.Slug,
		"compendium_source": item.Character.CompendiumSource,
		"system":            item.Foundry.System, "raw": item.RawSnapshot,
	})
}

func (h *Handler) searchItems(w http.ResponseWriter, r *http.Request) {
	var req itemSearchRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	_, canManage, ok := h.authorizeCharacterRead(w, r.Context(), req.identityRequest)
	if !ok {
		return
	}
	query := strings.TrimSpace(req.Query)
	if len([]rune(query)) < 2 || len([]rune(query)) > 120 || len(req.Type) > 64 || len(req.Source) > 120 {
		writeError(w, http.StatusBadRequest, "проверь поисковый запрос, тип и источник")
		return
	}
	if req.Sort != "" && req.Sort != "name" && req.Sort != "type" {
		writeError(w, http.StatusBadRequest, "sort должен быть name или type")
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
	// Fetch only the requested prefix plus one look-ahead result.
	searchLimit := itemSearchFetchLimit(page)
	// Filters and player visibility are applied locally; retain the full bounded
	// candidate set for those requests so pagination cannot skip matching Items.
	if !canManage || strings.TrimSpace(req.Type) != "" || strings.TrimSpace(req.Source) != "" {
		searchLimit = 500
	}
	if h.itemSearch == nil {
		writeError(w, http.StatusServiceUnavailable, "поиск предметов Foundry временно недоступен")
		return
	}
	items, err := h.itemSearch.SearchItems(r.Context(), query, searchLimit)
	if errors.Is(err, relay.ErrItemSearchLimitReached) {
		writeError(w, http.StatusUnprocessableEntity, "слишком много совпадений; уточни поисковый запрос")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "не удалось получить предметы из Foundry Relay")
		return
	}
	hasMoreCandidates := searchLimit < 500 && len(items) == searchLimit
	if !canManage {
		publicItems := items[:0]
		for _, item := range items {
			if strings.HasPrefix(item.UUID, "Compendium.") {
				publicItems = append(publicItems, item)
			}
		}
		items = publicItems
	}
	items = filterItemSearchResults(items, req.Type, req.Source, req.Sort)
	start := (page - 1) * pageSize
	if start > len(items) {
		start = len(items)
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	writeJSON(w, http.StatusOK, itemSearchResponse{
		Items: items[start:end], Page: page, PageSize: pageSize, Total: len(items), HasNext: end < len(items) || hasMoreCandidates,
	})
}

// itemSearchFetchLimit requests the current page prefix plus one look-ahead result.
// Relay caps a search at 500 results.
func itemSearchFetchLimit(page int) int {
	if page < 1 {
		page = 1
	}
	limit := page*10 + 1
	if limit > 500 {
		return 500
	}
	return limit
}

func filterItemSearchResults(items []relay.ItemReference, itemType, source, sortBy string) []relay.ItemReference {
	itemType = strings.TrimSpace(itemType)
	source = strings.TrimSpace(source)
	sortBy = strings.TrimSpace(sortBy)
	filtered := make([]relay.ItemReference, 0, len(items))
	for _, item := range items {
		if itemType != "" && !strings.EqualFold(item.SubType, itemType) && !strings.EqualFold(item.DocumentType, itemType) {
			continue
		}
		if source != "" {
			isCompendium := strings.HasPrefix(item.UUID, "Compendium.")
			isWorld := strings.HasPrefix(item.UUID, "Item.")
			switch strings.ToLower(source) {
			case "compendium":
				if !isCompendium {
					continue
				}
			case "world":
				if !isWorld {
					continue
				}
			default:
				if !strings.EqualFold(item.Package, source) && !strings.EqualFold(item.PackageName, source) {
					continue
				}
			}
		}
		filtered = append(filtered, item)
	}
	switch strings.ToLower(sortBy) {
	case "", "name":
		sort.SliceStable(filtered, func(i, j int) bool { return strings.ToLower(filtered[i].Name) < strings.ToLower(filtered[j].Name) })
	case "type":
		sort.SliceStable(filtered, func(i, j int) bool {
			if filtered[i].SubType == filtered[j].SubType {
				return strings.ToLower(filtered[i].Name) < strings.ToLower(filtered[j].Name)
			}
			return strings.ToLower(filtered[i].SubType) < strings.ToLower(filtered[j].SubType)
		})
	}
	return filtered
}
