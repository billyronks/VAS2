package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client handles WhatsApp Business API integration
type Client struct {
	apiURL        string
	accessToken   string
	phoneNumberID string
	verifyToken   string
	httpClient    *http.Client
	redisClient   RedisClient
}

// Config holds WhatsApp configuration
type Config struct {
	APIURL        string
	AccessToken   string
	PhoneNumberID string
	VerifyToken   string
	Timeout       time.Duration
	RedisClient   RedisClient
}

// Message represents a WhatsApp message
type Message struct {
	To       string        `json:"to"`
	Type     string        `json:"type"`
	Text     *TextContent  `json:"text,omitempty"`
	Image    *MediaContent `json:"image,omitempty"`
	Video    *MediaContent `json:"video,omitempty"`
	Document *MediaContent `json:"document,omitempty"`
	Template *Template     `json:"template,omitempty"`
}

// TextContent represents text message content
type TextContent struct {
	Body       string `json:"body"`
	PreviewURL bool   `json:"preview_url,omitempty"`
}

// MediaContent represents media message content
type MediaContent struct {
	Link    string `json:"link,omitempty"`
	ID      string `json:"id,omitempty"`
	Caption string `json:"caption,omitempty"`
}

// Template represents a message template
type Template struct {
	Name       string              `json:"name"`
	Language   LanguageCode        `json:"language"`
	Components []TemplateComponent `json:"components,omitempty"`
}

// LanguageCode represents template language
type LanguageCode struct {
	Code string `json:"code"`
}

// TemplateComponent represents template component
type TemplateComponent struct {
	Type       string           `json:"type"`
	Parameters []ComponentParam `json:"parameters,omitempty"`
}

// ComponentParam represents template parameter
type ComponentParam struct {
	Type  string `json:"type"`
	Text  string `json:"text,omitempty"`
	Image string `json:"image,omitempty"`
	Video string `json:"video,omitempty"`
}

// SendMessageResponse represents API response
type SendMessageResponse struct {
	MessagingProduct string `json:"messaging_product"`
	Contacts         []struct {
		Input string `json:"input"`
		WaID  string `json:"wa_id"`
	} `json:"contacts"`
	Messages []struct {
		ID string `json:"id"`
	} `json:"messages"`
}

// ErrorResponse represents API error
type ErrorResponse struct {
	Error struct {
		Message   string `json:"message"`
		Type      string `json:"type"`
		Code      int    `json:"code"`
		SubCode   int    `json:"error_subcode"`
		FbTraceID string `json:"fbtrace_id"`
	} `json:"error"`
}

// WebhookMessage represents incoming webhook message
type WebhookMessage struct {
	Object string `json:"object"`
	Entry  []struct {
		ID      string `json:"id"`
		Changes []struct {
			Value struct {
				MessagingProduct string `json:"messaging_product"`
				Metadata         struct {
					DisplayPhoneNumber string `json:"display_phone_number"`
					PhoneNumberID      string `json:"phone_number_id"`
				} `json:"metadata"`
				Contacts []struct {
					Profile struct {
						Name string `json:"name"`
					} `json:"profile"`
					WaID string `json:"wa_id"`
				} `json:"contacts"`
				Messages []struct {
					From      string `json:"from"`
					ID        string `json:"id"`
					Timestamp string `json:"timestamp"`
					Type      string `json:"type"`
					Text      *struct {
						Body string `json:"body"`
					} `json:"text,omitempty"`
					Image *struct {
						Caption  string `json:"caption"`
						MimeType string `json:"mime_type"`
						Sha256   string `json:"sha256"`
						ID       string `json:"id"`
					} `json:"image,omitempty"`
				} `json:"messages"`
				Statuses []struct {
					ID           string `json:"id"`
					Status       string `json:"status"`
					Timestamp    string `json:"timestamp"`
					RecipientID  string `json:"recipient_id"`
					Conversation struct {
						ID     string `json:"id"`
						Origin struct {
							Type string `json:"type"`
						} `json:"origin"`
					} `json:"conversation"`
					Pricing struct {
						Billable     bool   `json:"billable"`
						PricingModel string `json:"pricing_model"`
						Category     string `json:"category"`
					} `json:"pricing"`
				} `json:"statuses"`
			} `json:"value"`
			Field string `json:"field"`
		} `json:"changes"`
	} `json:"entry"`
}

// New creates a new WhatsApp client
func New(cfg Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}

	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
		DisableKeepAlives:   false,
	}

	return &Client{
		apiURL:        cfg.APIURL,
		accessToken:   cfg.AccessToken,
		phoneNumberID: cfg.PhoneNumberID,
		verifyToken:   cfg.VerifyToken,
		httpClient: &http.Client{
			Timeout:   cfg.Timeout,
			Transport: transport,
		},
		redisClient: cfg.RedisClient,
	}
}

// SendTextMessage sends a text message
func (c *Client) SendTextMessage(ctx context.Context, to, text string, previewURL bool) (*SendMessageResponse, error) {
	msg := Message{
		To:   to,
		Type: "text",
		Text: &TextContent{
			Body:       text,
			PreviewURL: previewURL,
		},
	}

	return c.sendMessage(ctx, msg)
}

// SendImageMessage sends an image message
func (c *Client) SendImageMessage(ctx context.Context, to, imageURL, caption string) (*SendMessageResponse, error) {
	msg := Message{
		To:   to,
		Type: "image",
		Image: &MediaContent{
			Link:    imageURL,
			Caption: caption,
		},
	}

	return c.sendMessage(ctx, msg)
}

// SendVideoMessage sends a video message
func (c *Client) SendVideoMessage(ctx context.Context, to, videoURL, caption string) (*SendMessageResponse, error) {
	msg := Message{
		To:   to,
		Type: "video",
		Video: &MediaContent{
			Link:    videoURL,
			Caption: caption,
		},
	}

	return c.sendMessage(ctx, msg)
}

// SendDocumentMessage sends a document message
func (c *Client) SendDocumentMessage(ctx context.Context, to, docURL, caption string) (*SendMessageResponse, error) {
	msg := Message{
		To:   to,
		Type: "document",
		Document: &MediaContent{
			Link:    docURL,
			Caption: caption,
		},
	}

	return c.sendMessage(ctx, msg)
}

// SendTemplateMessage sends a template message
func (c *Client) SendTemplateMessage(ctx context.Context, to, templateName, languageCode string, components []TemplateComponent) (*SendMessageResponse, error) {
	msg := Message{
		To:   to,
		Type: "template",
		Template: &Template{
			Name: templateName,
			Language: LanguageCode{
				Code: languageCode,
			},
			Components: components,
		},
	}

	return c.sendMessage(ctx, msg)
}

// sendMessage sends a message to WhatsApp API
func (c *Client) sendMessage(ctx context.Context, msg Message) (*SendMessageResponse, error) {
	url := fmt.Sprintf("%s/%s/messages", c.apiURL, c.phoneNumberID)

	payload, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err != nil {
			return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
		}
		return nil, fmt.Errorf("WhatsApp API error: %s (code: %d, trace: %s)",
			errResp.Error.Message, errResp.Error.Code, errResp.Error.FbTraceID)
	}

	var sendResp SendMessageResponse
	if err := json.Unmarshal(body, &sendResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &sendResp, nil
}

// VerifyWebhook verifies webhook request
func (c *Client) VerifyWebhook(mode, token, challenge string) (string, error) {
	if mode == "subscribe" && token == c.verifyToken {
		return challenge, nil
	}
	return "", fmt.Errorf("invalid verification request")
}

// MarkMessageAsRead marks a message as read
func (c *Client) MarkMessageAsRead(ctx context.Context, messageID string) error {
	url := fmt.Sprintf("%s/%s/messages", c.apiURL, c.phoneNumberID)

	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"status":            "read",
		"message_id":        messageID,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetMediaURL retrieves media URL by ID
func (c *Client) GetMediaURL(ctx context.Context, mediaID string) (string, error) {
	url := fmt.Sprintf("%s/%s", c.apiURL, mediaID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		URL      string `json:"url"`
		MimeType string `json:"mime_type"`
		Sha256   string `json:"sha256"`
		FileSize int64  `json:"file_size"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.URL, nil
}

// DownloadMedia downloads media content
func (c *Client) DownloadMedia(ctx context.Context, mediaURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", mediaURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read media: %w", err)
	}

	return data, nil
}
