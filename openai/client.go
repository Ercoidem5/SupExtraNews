package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

type Client struct {
	httpClient *http.Client
	config     *Config
	logger     *zap.Logger
}

type Config struct {
	APIKey         string
	Model          string
	MaxTokens      int
	Temperature    float64
	SystemPrompt   string
	RewritePrompt  string
	Enabled        bool
	MaxNewsLength  int
	MinNewsLength  int
	PreserveEmojis bool
	AddSource      bool
	Language       string
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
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
		c.logger.Info("OpenAI client disabled")
		return nil
	}

	if c.config.APIKey == "" {
		return fmt.Errorf("OpenAI API key is required")
	}

	// Set defaults if not provided
	if c.config.Model == "" {
		c.config.Model = "gpt-3.5-turbo"
	}
	if c.config.MaxTokens == 0 {
		c.config.MaxTokens = 1000
	}
	if c.config.Temperature == 0 {
		c.config.Temperature = 0.7
	}
	if c.config.SystemPrompt == "" {
		c.config.SystemPrompt = "Ты профессиональный редактор новостей. Переписывай новости, делая их более читаемыми и интересными, сохраняя основную информацию."
	}
	if c.config.RewritePrompt == "" {
		c.config.RewritePrompt = "Перепиши эту новость, сделав её более привлекательной и читаемой. Сохрани все важные факты и детали. Длина должна быть от {min_length} до {max_length} символов. Язык: {language}."
	}
	if c.config.Language == "" {
		c.config.Language = "русский"
	}

	c.logger.Info("OpenAI client initialized",
		zap.String("model", c.config.Model),
		zap.Int("max_tokens", c.config.MaxTokens),
		zap.Float64("temperature", c.config.Temperature),
	)

	return nil
}

func (c *Client) RewriteNews(ctx context.Context, originalText string) (string, error) {
	if !c.config.Enabled {
		return originalText, nil
	}

	// Prepare the rewrite prompt with parameters
	rewritePrompt := c.config.RewritePrompt
	rewritePrompt = replacePlaceholder(rewritePrompt, "{min_length}", fmt.Sprintf("%d", c.config.MinNewsLength))
	rewritePrompt = replacePlaceholder(rewritePrompt, "{max_length}", fmt.Sprintf("%d", c.config.MaxNewsLength))
	rewritePrompt = replacePlaceholder(rewritePrompt, "{language}", c.config.Language)

	// Add source information if enabled
	if c.config.AddSource {
		rewritePrompt += "\n\nВ конце добавь источник в формате: [Источник: оригинальный текст]"
	}

	// Prepare messages
	messages := []ChatMessage{
		{
			Role:    "system",
			Content: c.config.SystemPrompt,
		},
		{
			Role:    "user",
			Content: rewritePrompt + "\n\nТекст для переписывания:\n" + originalText,
		},
	}

	// Create request
	request := ChatRequest{
		Model:       c.config.Model,
		Messages:    messages,
		MaxTokens:   c.config.MaxTokens,
		Temperature: c.config.Temperature,
	}

	// Make API call
	response, err := c.makeAPIRequest(ctx, request)
	if err != nil {
		return originalText, fmt.Errorf("failed to rewrite news: %w", err)
	}

	rewrittenText := response.Choices[0].Message.Content

	// Validate length
	if len(rewrittenText) > c.config.MaxNewsLength {
		rewrittenText = rewrittenText[:c.config.MaxNewsLength-3] + "..."
	}

	if len(rewrittenText) < c.config.MinNewsLength {
		c.logger.Warn("Rewritten text is shorter than minimum length",
			zap.Int("length", len(rewrittenText)),
			zap.Int("min_length", c.config.MinNewsLength),
		)
	}

	c.logger.Info("News rewritten successfully",
		zap.Int("original_length", len(originalText)),
		zap.Int("rewritten_length", len(rewrittenText)),
	)

	return rewrittenText, nil
}

func (c *Client) makeAPIRequest(ctx context.Context, request ChatRequest) (*ChatResponse, error) {
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errorResp ChatResponse
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err == nil && errorResp.Error != nil {
			return nil, fmt.Errorf("OpenAI API error: %s", errorResp.Error.Message)
		}
		return nil, fmt.Errorf("OpenAI API returned status %d", resp.StatusCode)
	}

	var response ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(response.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	return &response, nil
}

func replacePlaceholder(text, placeholder, value string) string {
	// Simple placeholder replacement using strings.Replace
	return strings.ReplaceAll(text, placeholder, value)
}

func (c *Client) Close() error {
	return nil
}
