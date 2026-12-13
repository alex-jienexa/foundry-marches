package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/alex-jienexa/foundry-marches/internal/foundrysync/pf2e"
)

const maxItemSearchResults = 500

var (
	ErrInvalidItemSearch      = errors.New("invalid Foundry Item search response")
	ErrItemSearchLimitReached = errors.New("Foundry Item search reached the maximum result limit")
)

// ItemReference is the stable, lightweight identity returned by Relay search.
// UUID, not the localized display name, is the key for subsequent Item reads.
type ItemReference struct {
	UUID         string `json:"uuid"`
	ID           string `json:"id,omitempty"`
	Name         string `json:"name"`
	DocumentType string `json:"documentType,omitempty"`
	SubType      string `json:"subType,omitempty"`
	Package      string `json:"package,omitempty"`
	PackageName  string `json:"packageName,omitempty"`
	ResultType   string `json:"resultType,omitempty"`
	Icon         string `json:"icon,omitempty"`
}

// GetItem retrieves one Item by its stable Foundry UUID using the read-only Relay endpoint.
func (c *Client) GetItem(ctx context.Context, uuid string) (*pf2e.DecodedItem, error) {
	uuid = strings.TrimSpace(uuid)
	if !isFoundryItemUUID(uuid) {
		return nil, errors.New("invalid Foundry Item UUID")
	}
	payload, err := c.getDocument(ctx, uuid)
	if err != nil {
		return nil, err
	}
	item, err := pf2e.DecodeItemResponse(payload)
	if err != nil {
		return nil, fmt.Errorf("decode Foundry Item %q: %w", uuid, err)
	}
	if item.Foundry.ID == "" || item.Foundry.ID != foundryItemDocumentID(uuid) || item.Foundry.Name == "" || item.Foundry.Type == "" {
		return nil, ErrInvalidItemSearch
	}
	return item, nil
}

func isFoundryItemUUID(uuid string) bool {
	parts := strings.Split(uuid, ".")
	if len(parts) == 2 && parts[0] == "Item" {
		return parts[1] != ""
	}
	if len(parts) == 4 && parts[0] == "Actor" {
		return parts[1] != "" && parts[2] == "Item" && parts[3] != ""
	}
	if len(parts) >= 5 && parts[0] == "Compendium" {
		return parts[len(parts)-2] == "Item" && parts[len(parts)-1] != ""
	}
	return false
}

func foundryItemDocumentID(uuid string) string {
	parts := strings.Split(uuid, ".")
	if isFoundryItemUUID(uuid) {
		return parts[len(parts)-1]
	}
	return ""
}

// GiveItem is the only Relay write operation exposed by this client. It is intentionally
// fixed to /give; callers cannot select an endpoint or mutate arbitrary Actor fields.
// The request is never retried because a timeout may happen after Foundry applied it.
func (c *Client) GiveItem(ctx context.Context, fromUUID, toUUID, itemUUID string, quantity int) error {
	fromUUID = strings.TrimSpace(fromUUID)
	toUUID = strings.TrimSpace(toUUID)
	itemUUID = strings.TrimSpace(itemUUID)
	if !strings.HasPrefix(toUUID, "Actor.") || !isFoundryItemUUID(itemUUID) || quantity < 1 || quantity > 999 {
		return errors.New("invalid Foundry Item transfer request")
	}
	if fromUUID != "" && !strings.HasPrefix(fromUUID, "Actor.") {
		return errors.New("source must be an Actor UUID")
	}
	requestBody := struct {
		FromUUID string `json:"fromUuid,omitempty"`
		ToUUID   string `json:"toUuid"`
		ItemUUID string `json:"itemUuid"`
		Quantity int    `json:"quantity"`
	}{fromUUID, toUUID, itemUUID, quantity}
	encoded, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("encode Foundry Item transfer: %w", err)
	}
	endpoint := *c.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/give"
	query := endpoint.Query()
	query.Set("clientId", c.clientID)
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(encoded))
	if err != nil {
		return fmt.Errorf("create Foundry Item transfer request: %w", err)
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("Foundry Item transfer outcome is uncertain: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("read Foundry Item transfer response: %w", err)
	}
	if int64(len(body)) > c.maxResponseBytes {
		return ErrResponseTooLarge
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: Foundry Item transfer returned HTTP %d", ErrUnexpectedStatus, resp.StatusCode)
	}
	return nil
}

// SearchItems searches the configured Foundry world and its available compendiums.
// The existing read-only Relay key is used; this method never calls a write endpoint.
func (c *Client) SearchItems(ctx context.Context, queryText string, limit int) ([]ItemReference, error) {
	queryText = strings.TrimSpace(queryText)
	if queryText == "" || len([]rune(queryText)) > 120 || limit < 1 || limit > maxItemSearchResults {
		return nil, errors.New("invalid Item search query or result limit")
	}

	endpoint := *c.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/search"
	query := endpoint.Query()
	query.Set("clientId", c.clientID)
	query.Set("query", queryText)
	query.Set("filter", "documentType:Item")
	query.Set("limit", fmt.Sprint(limit))
	endpoint.RawQuery = query.Encode()

	var body []byte
	const maxAttempts = 3
	for attempt := 0; attempt < maxAttempts; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
		if err != nil {
			return nil, fmt.Errorf("create Foundry Item search request: %w", err)
		}
		request.Header.Set("x-api-key", c.apiKey)
		request.Header.Set("Accept", "application/json")

		response, err := c.httpClient.Do(request)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if attempt == maxAttempts-1 {
				return nil, fmt.Errorf("search Foundry Items: %w", err)
			}
			if err := waitForRetry(ctx, attempt, ""); err != nil {
				return nil, err
			}
			continue
		}

		body, err = io.ReadAll(io.LimitReader(response.Body, c.maxResponseBytes+1))
		retryableStatus := response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError
		retryAfter := response.Header.Get("Retry-After")
		statusCode := response.StatusCode
		_ = response.Body.Close()

		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if attempt == maxAttempts-1 {
				return nil, fmt.Errorf("read Foundry Item search response: %w", err)
			}
			if err := waitForRetry(ctx, attempt, ""); err != nil {
				return nil, err
			}
			continue
		}
		if int64(len(body)) > c.maxResponseBytes {
			return nil, ErrResponseTooLarge
		}
		if retryableStatus && attempt < maxAttempts-1 {
			if err := waitForRetry(ctx, attempt, retryAfter); err != nil {
				return nil, err
			}
			continue
		}
		if statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices {
			return nil, fmt.Errorf("%w: HTTP %d", ErrUnexpectedStatus, statusCode)
		}
		break
	}

	items, truncated, err := decodeItemSearchResponse(body)
	if err != nil {
		return nil, err
	}
	if limit == maxItemSearchResults && (truncated || len(items) >= maxItemSearchResults) {
		return items, ErrItemSearchLimitReached
	}
	return items, nil
}

func decodeItemSearchResponse(payload []byte) ([]ItemReference, bool, error) {
	var envelope struct {
		Type      string          `json:"type"`
		Results   []ItemReference `json:"results"`
		Truncated bool            `json:"truncated"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return nil, false, fmt.Errorf("%w: %v", ErrInvalidItemSearch, err)
	}
	if envelope.Type != "" && envelope.Type != "search-result" {
		return nil, false, fmt.Errorf("%w: unexpected Relay response type %q", ErrInvalidItemSearch, envelope.Type)
	}
	if envelope.Results == nil && len(envelope.Data) > 0 {
		var nested struct {
			Results   []ItemReference `json:"results"`
			Truncated bool            `json:"truncated"`
		}
		if err := json.Unmarshal(envelope.Data, &nested); err == nil && nested.Results != nil {
			envelope.Results = nested.Results
			envelope.Truncated = envelope.Truncated || nested.Truncated
		} else {
			var rows []ItemReference
			if err := json.Unmarshal(envelope.Data, &rows); err == nil {
				envelope.Results = rows
			}
		}
	}
	if envelope.Results == nil {
		var rows []ItemReference
		if err := json.Unmarshal(payload, &rows); err != nil {
			return nil, false, fmt.Errorf("%w: no Item result array found", ErrInvalidItemSearch)
		}
		envelope.Results = rows
	}
	items := make([]ItemReference, 0, len(envelope.Results))
	seen := make(map[string]struct{}, len(envelope.Results))
	for index, item := range envelope.Results {
		if item.DocumentType != "" && item.DocumentType != "Item" {
			continue
		}
		item.UUID = strings.TrimSpace(item.UUID)
		// Actor-embedded Items belong to a character inventory, not the shared
		// world/compendium catalogue. They are exposed by the dedicated Actor search.
		if strings.HasPrefix(item.UUID, "Actor.") || strings.HasPrefix(item.UUID, "Actor:") {
			continue
		}
		item.Name = strings.TrimSpace(item.Name)
		if item.UUID == "" || item.Name == "" {
			return nil, false, fmt.Errorf("%w: result %d is missing UUID or name", ErrInvalidItemSearch, index)
		}
		if _, exists := seen[item.UUID]; exists {
			continue
		}
		seen[item.UUID] = struct{}{}
		if item.ID == "" {
			switch {
			case strings.HasPrefix(item.UUID, "Item."):
				item.ID = strings.TrimPrefix(item.UUID, "Item.")
			case strings.Contains(item.UUID, ".Item."):
				item.ID = item.UUID[strings.LastIndex(item.UUID, ".Item.")+len(".Item."):]
			}
		}
		items = append(items, item)
	}
	return items, envelope.Truncated, nil
}
