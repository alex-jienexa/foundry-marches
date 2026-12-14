package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultChatResponseBytes int64 = 1 << 20

var ErrChatSendFailed = errors.New("Foundry Relay chat send failed")

// ChatConfig is deliberately separate from the read-only Actor Relay config.
// APIKey must be a chat:write key scoped to this client and Foundry user. The
// reverse proxy must reject DELETE /chat; Relay 4.0.0 has no POST-only chat scope.
type ChatConfig struct {
	BaseURL          string
	ClientID         string
	UserID           string
	APIKey           string
	HTTPClient       *http.Client
	MaxResponseBytes int64
}

// ChatClient exposes only the one chat-write operation required by the Discord bridge.
type ChatClient struct {
	baseURL          *url.URL
	clientID         string
	userID           string
	apiKey           string
	httpClient       *http.Client
	maxResponseBytes int64
}

func NewChatClient(config ChatConfig) (*ChatClient, error) {
	if strings.TrimSpace(config.BaseURL) == "" ||
		strings.TrimSpace(config.ClientID) == "" ||
		strings.TrimSpace(config.UserID) == "" ||
		strings.TrimSpace(config.APIKey) == "" {
		return nil, ErrInvalidConfig
	}
	baseURL, err := url.Parse(config.BaseURL)
	if err != nil || baseURL.Host == "" ||
		(baseURL.Scheme != "http" && baseURL.Scheme != "https") ||
		baseURL.User != nil || baseURL.RawQuery != "" || baseURL.Fragment != "" {
		return nil, fmt.Errorf("%w: BaseURL must be an absolute HTTP(S) URL without credentials, query or fragment", ErrInvalidConfig)
	}
	baseURL.Path = strings.TrimRight(baseURL.Path, "/")

	httpClient := &http.Client{Timeout: 15 * time.Second}
	if config.HTTPClient != nil {
		copy := *config.HTTPClient
		httpClient = &copy
	}
	// The API key is sent in a custom header; never forward it through redirects.
	httpClient.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	maxResponseBytes := config.MaxResponseBytes
	if maxResponseBytes <= 0 {
		maxResponseBytes = defaultChatResponseBytes
	}
	return &ChatClient{
		baseURL: baseURL, clientID: config.ClientID, userID: config.UserID, apiKey: config.APIKey,
		httpClient: httpClient, maxResponseBytes: maxResponseBytes,
	}, nil
}

// SendPublicMessage creates a plain public OOC ChatMessage as the configured
// non-GM integration user. The Relay key is independently bound to this same user.
// It never retries POST: a network timeout can occur after Foundry accepted the message.
func (c *ChatClient) SendPublicMessage(ctx context.Context, content string) (string, error) {
	if c == nil || c.httpClient == nil || c.baseURL == nil {
		return "", ErrInvalidConfig
	}
	if strings.TrimSpace(content) == "" || len([]byte(content)) > 16<<10 {
		return "", errors.New("Foundry chat content must contain 1..16384 bytes")
	}

	endpoint := *c.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/chat"
	query := endpoint.Query()
	query.Set("clientId", c.clientID)
	query.Set("userId", c.userID)
	endpoint.RawQuery = query.Encode()

	body, err := json.Marshal(struct {
		Content  string   `json:"content"`
		ChatType int      `json:"chatType"`
		Whisper  []string `json:"whisper"`
	}{Content: content, ChatType: 0, Whisper: []string{}})
	if err != nil {
		return "", fmt.Errorf("encode Foundry chat message: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create Foundry chat request: %w", err)
	}
	request.Header.Set("x-api-key", c.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("send Foundry chat message (delivery outcome may be unknown): %w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, c.maxResponseBytes+1))
	if err != nil {
		return "", fmt.Errorf("read Foundry chat response (delivery outcome may be unknown): %w", err)
	}
	if int64(len(responseBody)) > c.maxResponseBytes {
		return "", ErrResponseTooLarge
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("%w: HTTP %d", ErrChatSendFailed, response.StatusCode)
	}

	var envelope struct {
		Success bool `json:"success"`
		Data    struct {
			ID        string `json:"id"`
			MessageID string `json:"messageId"`
		} `json:"data"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(responseBody, &envelope); err != nil {
		return "", fmt.Errorf("decode Foundry chat response (delivery outcome may be unknown): %w", err)
	}
	if !envelope.Success {
		if envelope.Error == "" {
			envelope.Error = ErrChatSendFailed.Error()
		}
		return "", errors.New(envelope.Error)
	}
	messageID := envelope.Data.ID
	if messageID == "" {
		messageID = envelope.Data.MessageID
	}
	if messageID == "" {
		return "", errors.New("Foundry Relay accepted chat request without returning a message ID")
	}
	return messageID, nil
}
