package instagram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type Client struct {
	httpClient *http.Client
	config     *Config
	logger     *zap.Logger
}

type Config struct {
	PageAccessToken         string
	InstagramBusinessUserID string
	DefaultImageURL         string
	Enabled                 bool
}

func NewClient(config *Config, logger *zap.Logger) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		config:     config,
		logger:     logger,
	}
}

func (c *Client) Initialize() error {
	if !c.config.Enabled {
		return nil
	}
	return nil
}

// PostPhoto publishes a photo to Instagram Business account via Graph API v20.0
func (c *Client) PostPhoto(ctx context.Context, imageURL string, caption string) error {
	if !c.config.Enabled {
		return nil
	}

	// Step 1: Create media container
	mediaEndpoint := fmt.Sprintf("https://graph.facebook.com/v20.0/%s/media", c.config.InstagramBusinessUserID)
	body1 := map[string]string{
		"image_url":    imageURL,
		"caption":      caption,
		"access_token": c.config.PageAccessToken,
	}
	payload1, _ := json.Marshal(body1)
	req1, err := http.NewRequestWithContext(ctx, http.MethodPost, mediaEndpoint, bytes.NewReader(payload1))
	if err != nil {
		return err
	}
	req1.Header.Set("Content-Type", "application/json")
	resp1, err := c.httpClient.Do(req1)
	if err != nil {
		c.logger.Error("Failed to create Instagram media container", zap.Error(err))
		return err
	}
	defer resp1.Body.Close()
	if resp1.StatusCode < 200 || resp1.StatusCode >= 300 {
		var errorResp struct {
			Error struct {
				Message string `json:"message"`
				Type    string `json:"type"`
				Code    int    `json:"code"`
			} `json:"error"`
		}
		if err := json.NewDecoder(resp1.Body).Decode(&errorResp); err == nil {
			c.logger.Error("Instagram media create failed",
				zap.String("message", errorResp.Error.Message),
				zap.String("type", errorResp.Error.Type),
				zap.Int("code", errorResp.Error.Code),
			)
			return fmt.Errorf("instagram media create failed: %s (code: %d)", errorResp.Error.Message, errorResp.Error.Code)
		}
		return fmt.Errorf("instagram media create failed: %s", resp1.Status)
	}
	var mediaResp struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp1.Body).Decode(&mediaResp); err != nil {
		return err
	}

	// Step 2: Publish media container
	publishEndpoint := fmt.Sprintf("https://graph.facebook.com/v20.0/%s/media_publish", c.config.InstagramBusinessUserID)
	body2 := map[string]string{
		"creation_id":  mediaResp.ID,
		"access_token": c.config.PageAccessToken,
	}
	payload2, _ := json.Marshal(body2)
	req2, err := http.NewRequestWithContext(ctx, http.MethodPost, publishEndpoint, bytes.NewReader(payload2))
	if err != nil {
		return err
	}
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := c.httpClient.Do(req2)
	if err != nil {
		c.logger.Error("Failed to publish Instagram media", zap.Error(err))
		return err
	}
	defer resp2.Body.Close()
	if resp2.StatusCode < 200 || resp2.StatusCode >= 300 {
		var errorResp struct {
			Error struct {
				Message string `json:"message"`
				Type    string `json:"type"`
				Code    int    `json:"code"`
			} `json:"error"`
		}
		if err := json.NewDecoder(resp2.Body).Decode(&errorResp); err == nil {
			c.logger.Error("Instagram publish failed",
				zap.String("message", errorResp.Error.Message),
				zap.String("type", errorResp.Error.Type),
				zap.Int("code", errorResp.Error.Code),
			)
			return fmt.Errorf("instagram publish failed: %s (code: %d)", errorResp.Error.Message, errorResp.Error.Code)
		}
		return fmt.Errorf("instagram publish failed: %s", resp2.Status)
	}
	c.logger.Info("Successfully published to Instagram",
		zap.String("media_id", mediaResp.ID),
	)
	return nil
}

func (c *Client) Close() error { return nil }

