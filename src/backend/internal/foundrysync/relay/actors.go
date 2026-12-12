package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
)

const maxActorSearchResults = 500

var (
	ErrActorListLimitReached = errors.New("Foundry Actor search reached Relay's result limit; refusing an incomplete world sync")
	ErrInvalidActorSearch    = errors.New("invalid Foundry Actor search response")
)

// ActorReference is the small, stable identity returned by Relay's world search.
// UUID is the canonical key used for subsequent GetActorSnapshot calls.
type ActorReference struct {
	UUID         string  `json:"uuid"`
	ID           string  `json:"id,omitempty"`
	Name         string  `json:"name"`
	Image        *string `json:"img,omitempty"`
	DocumentType string  `json:"documentType,omitempty"`
}

// ListActors returns every world Actor visible to the configured Relay client.
// Compendium documents are excluded. Relay currently caps one search response at
// 500 results; reaching that cap is treated as an error rather than silently
// presenting a partial list as a complete world inventory.
func (c *Client) ListActors(ctx context.Context, worldID string) ([]ActorReference, error) {
	if strings.TrimSpace(worldID) == "" {
		return nil, errors.New("world ID is required")
	}
	if worldID != c.worldID {
		return nil, fmt.Errorf("%w: client world %q, requested world %q", ErrWorldMismatch, c.worldID, worldID)
	}

	endpoint := *c.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/search"
	query := endpoint.Query()
	query.Set("clientId", c.clientID)
	query.Set("filter", "Actor")
	query.Set("excludeCompendiums", "true")
	query.Set("minified", "true")
	query.Set("limit", fmt.Sprint(maxActorSearchResults))
	endpoint.RawQuery = query.Encode()

	var body []byte
	const maxAttempts = 3
	for attempt := 0; attempt < maxAttempts; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
		if err != nil {
			return nil, fmt.Errorf("create Foundry Actor search request: %w", err)
		}
		request.Header.Set("x-api-key", c.apiKey)
		request.Header.Set("Accept", "application/json")

		response, err := c.httpClient.Do(request)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if attempt == maxAttempts-1 {
				return nil, fmt.Errorf("search Foundry Actors: %w", err)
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
				return nil, fmt.Errorf("read Foundry Actor search response: %w", err)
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

	actors, err := decodeActorSearchResponse(body)
	if err != nil {
		return nil, err
	}
	if len(actors) >= maxActorSearchResults {
		return actors, ErrActorListLimitReached
	}
	return actors, nil
}

// canonicalActorUUID accepts a world Actor UUID or a Scene Token UUID that
// references an Actor. Snapshots must always use the canonical world-document UUID.
func canonicalActorUUID(uuid, id string) (string, error) {
	uuid = strings.TrimSpace(uuid)
	id = strings.TrimSpace(id)
	if uuid == "" && id != "" {
		uuid = "Actor." + id
	}

	var actorID string
	switch {
	case strings.HasPrefix(uuid, "Actor."):
		actorID = strings.TrimPrefix(uuid, "Actor.")
	case strings.HasPrefix(uuid, "Scene.") && strings.Contains(uuid, ".Token."):
		actorMarker := strings.LastIndex(uuid, ".Actor.")
		if actorMarker < 0 {
			return "", fmt.Errorf("unsupported Actor UUID %q", uuid)
		}
		actorID = uuid[actorMarker+len(".Actor."):]
	default:
		return "", fmt.Errorf("unsupported Actor UUID %q", uuid)
	}
	if actorID == "" || strings.Contains(actorID, ".") {
		return "", fmt.Errorf("invalid Actor document ID in UUID %q", uuid)
	}
	if id != "" && id != actorID {
		return "", fmt.Errorf("Actor UUID %q references ID %q, but result ID is %q", uuid, actorID, id)
	}
	return "Actor." + actorID, nil
}

func decodeActorSearchResponse(payload []byte) ([]ActorReference, error) {
	var root map[string]json.RawMessage
	rootErr := json.Unmarshal(payload, &root)

	data := json.RawMessage(payload)
	var rows []json.RawMessage
	if rootErr != nil {
		// Accept a bare result array as well as Relay's wrapped search-result object.
		if err := json.Unmarshal(payload, &rows); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidActorSearch, rootErr)
		}
	} else {
		if nested, ok := root["data"]; ok && len(nested) > 0 {
			data = nested
		}
		if err := json.Unmarshal(data, &rows); err != nil {
			var resultObject map[string]json.RawMessage
			if objectErr := json.Unmarshal(data, &resultObject); objectErr != nil {
				return nil, fmt.Errorf("%w: expected an array or result object", ErrInvalidActorSearch)
			}
			for _, key := range []string{"results", "entities", "matches"} {
				if candidate := resultObject[key]; len(candidate) > 0 {
					if err := json.Unmarshal(candidate, &rows); err == nil {
						break
					}
				}
			}
		}
	}
	if rows == nil {
		return nil, fmt.Errorf("%w: no Actor result array found", ErrInvalidActorSearch)
	}

	actors := make([]ActorReference, 0, len(rows))
	seen := make(map[string]int, len(rows))
	direct := make(map[string]bool, len(rows))
	for index, row := range rows {
		var actor ActorReference
		if err := json.Unmarshal(row, &actor); err != nil {
			return nil, fmt.Errorf("%w: result %d: %v", ErrInvalidActorSearch, index, err)
		}
		if actor.DocumentType != "" && actor.DocumentType != "Actor" {
			return nil, fmt.Errorf("%w: result %d has document type %q, expected Actor (uuid=%q, name=%q)", ErrInvalidActorSearch, index, actor.DocumentType, actor.UUID, actor.Name)
		}
		if strings.TrimSpace(actor.Name) == "" {
			return nil, fmt.Errorf("%w: result %d has no name (uuid=%q, id=%q)", ErrInvalidActorSearch, index, actor.UUID, actor.ID)
		}
		originalUUID := strings.TrimSpace(actor.UUID)
		canonicalUUID, err := canonicalActorUUID(originalUUID, actor.ID)
		if err != nil {
			return nil, fmt.Errorf("%w: result %d: %v (name=%q)", ErrInvalidActorSearch, index, err, actor.Name)
		}
		actor.UUID = canonicalUUID
		actor.ID = strings.TrimPrefix(canonicalUUID, "Actor.")
		isDirect := strings.HasPrefix(originalUUID, "Actor.")
		if existingIndex, exists := seen[canonicalUUID]; exists {
			if isDirect && !direct[canonicalUUID] {
				actors[existingIndex] = actor
				direct[canonicalUUID] = true
			}
			continue
		}
		seen[canonicalUUID] = len(actors)
		direct[canonicalUUID] = isDirect
		actors = append(actors, actor)
	}
	sort.Slice(actors, func(i, j int) bool { return actors[i].UUID < actors[j].UUID })
	return actors, nil
}
