package meta

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
)

var (
	ErrMarketingForbidden = errors.New("meta: marketing template trigger words strictly forbidden")
)

var marketingTriggerWords = []string{
	"discount", "offer", "sale", "free", "promo", "deal", "save", "bonus",
}

type Client struct {
	AccessToken   string
	PhoneNumberID string
	BaseURL       string
	HTTPClient    *http.Client
}

func NewClient() *Client {
	token := os.Getenv("WHATSAPP_ACCESS_TOKEN")
	phoneID := os.Getenv("WHATSAPP_PHONE_NUMBER_ID")
	baseURL := os.Getenv("WHATSAPP_BASE_URL")
	if baseURL == "" {
		baseURL = "https://graph.facebook.com/v18.0"
	}

	return &Client{
		AccessToken:   token,
		PhoneNumberID: phoneID,
		BaseURL:       baseURL,
		HTTPClient:    &http.Client{},
	}
}

func (c *Client) SendUtilityTemplate(ctx context.Context, to, templateName string, parameters []string) error {
	lowerName := strings.ToLower(templateName)
	for _, word := range marketingTriggerWords {
		if strings.Contains(lowerName, word) {
			return fmt.Errorf("%w: found '%s'", ErrMarketingForbidden, word)
		}
	}
	for _, param := range parameters {
		lowerParam := strings.ToLower(param)
		for _, word := range marketingTriggerWords {
			if strings.Contains(lowerParam, word) {
				return fmt.Errorf("%w: found '%s' in parameter", ErrMarketingForbidden, word)
			}
		}
	}

	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"to":               to,
		"type":             "template",
		"template": map[string]interface{}{
			"name": templateName,
			"language": map[string]string{
				"code": "en",
			},
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal whatsapp payload: %w", err)
	}

	url := fmt.Sprintf("%s/%s/messages", c.BaseURL, c.PhoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create whatsapp request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute whatsapp request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("whatsapp api error status code: %d", resp.StatusCode)
	}

	return nil
}
