package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	TelegramToken    string   `json:"telegram_token"`
	OpenAIToken      string   `json:"openai_token"`
	PublicChannelID  int64    `json:"public_channel_id"`
	ModerationChatID int64    `json:"moderation_chat_id"`
	AdminUserIDs     []int64  `json:"admin_user_ids"`
	AllowedUserIDs   []int64  `json:"allowed_user_ids"`
	TelegramChannels []string `json:"telegram_channels"`
	OpenAI           struct {
		APIKey         string  `json:"api_key"`
		Model          string  `json:"model"`
		MaxTokens      int     `json:"max_tokens"`
		Temperature    float64 `json:"temperature"`
		SystemPrompt   string  `json:"system_prompt"`
		RewritePrompt  string  `json:"rewrite_prompt"`
		Enabled        bool    `json:"enabled"`
		MaxNewsLength  int     `json:"max_news_length"`
		MinNewsLength  int     `json:"min_news_length"`
		PreserveEmojis bool    `json:"preserve_emojis"`
		AddSource      bool    `json:"add_source"`
		Language       string  `json:"language"`
	} `json:"openai"`
	MTProto struct {
		APIID     int    `json:"api_id"`
		APIHash   string `json:"api_hash"`
		Phone     string `json:"phone"`
		Enabled   bool   `json:"enabled"`
		AuthCode  string `json:"auth_code"`
		UseTestDC bool   `json:"use_test_dc"`
	} `json:"mtproto"`
	Twitter struct {
		ConsumerKey      string   `json:"consumer_key"`
		ConsumerSecret   string   `json:"consumer_secret"`
		AccessToken      string   `json:"access_token"`
		AccessSecret     string   `json:"access_secret"`
		Enabled          bool     `json:"enabled"`
		Users            []string `json:"users"`
		MaxTweetsPerUser int      `json:"max_tweets_per_user"`
		IncludeRetweets  bool     `json:"include_retweets"`
		IncludeReplies   bool     `json:"include_replies"`
		MinTweetLength   int      `json:"min_tweet_length"`
	} `json:"twitter"`
	Instagram struct {
		Enabled                 bool   `json:"enabled"`
		PageAccessToken         string `json:"page_access_token"`
		InstagramBusinessUserID string `json:"instagram_business_user_id"`
		DefaultImageURL         string `json:"default_image_url"`
	} `json:"instagram"`
	RSS struct {
		Enabled         bool     `json:"enabled"`
		Feeds           []string `json:"feeds"`
		MaxItemsPerFeed int      `json:"max_items_per_feed"`
		MinItemLength   int      `json:"min_item_length"`
	} `json:"rss"`
	NewsCheckMinutes      int  `json:"news_check_minutes"`
	MaxNewsLength         int  `json:"max_news_length"`
	EnableSmartTruncation bool `json:"enable_smart_truncation"`
	API                   struct {
		Port       string `json:"port"`
		MiniAppURL string `json:"miniapp_url"`
	} `json:"api"`
}

// getEnvString returns environment variable value or default if not set
func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt64 returns environment variable value as int64 or default if not set
func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvBool returns environment variable value as bool or default if not set
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

// getEnvFloat64 returns environment variable value as float64 or default if not set
func getEnvFloat64(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

// getEnvStringSlice returns environment variable value as string slice or default if not set
func getEnvStringSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}

// getEnvInt64Slice returns environment variable value as int64 slice or default if not set
func getEnvInt64Slice(key string, defaultValue []int64) []int64 {
	if value := os.Getenv(key); value != "" {
		parts := strings.Split(value, ",")
		result := make([]int64, 0, len(parts))
		for _, part := range parts {
			if intValue, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
				result = append(result, intValue)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}

func LoadConfig(configPath string) (*Config, error) {
	config := &Config{}

	// Try to load from JSON file first
	if configPath != "" {
		absPath, err := filepath.Abs(configPath)
		if err == nil {
			if file, err := os.ReadFile(absPath); err == nil {
				json.Unmarshal(file, config)
			}
		}
	}

	// Override with environment variables if they exist
	config.TelegramToken = getEnvString("TELEGRAM_TOKEN", config.TelegramToken)
	config.OpenAIToken = getEnvString("OPENAI_TOKEN", config.OpenAIToken)
	config.PublicChannelID = getEnvInt64("PUBLIC_CHANNEL_ID", config.PublicChannelID)
	config.ModerationChatID = getEnvInt64("MODERATION_CHAT_ID", config.ModerationChatID)
	config.AdminUserIDs = getEnvInt64Slice("ADMIN_USER_IDS", config.AdminUserIDs)
	config.AllowedUserIDs = getEnvInt64Slice("ALLOWED_USER_IDS", config.AllowedUserIDs)
	config.TelegramChannels = getEnvStringSlice("TELEGRAM_CHANNELS", config.TelegramChannels)

	// OpenAI settings
	config.OpenAI.APIKey = getEnvString("OPENAI_API_KEY", config.OpenAI.APIKey)
	config.OpenAI.Model = getEnvString("OPENAI_MODEL", config.OpenAI.Model)
	config.OpenAI.MaxTokens = int(getEnvInt64("OPENAI_MAX_TOKENS", int64(config.OpenAI.MaxTokens)))
	config.OpenAI.Temperature = getEnvFloat64("OPENAI_TEMPERATURE", config.OpenAI.Temperature)
	config.OpenAI.SystemPrompt = getEnvString("OPENAI_SYSTEM_PROMPT", config.OpenAI.SystemPrompt)
	config.OpenAI.RewritePrompt = getEnvString("OPENAI_REWRITE_PROMPT", config.OpenAI.RewritePrompt)
	config.OpenAI.Enabled = getEnvBool("OPENAI_ENABLED", config.OpenAI.Enabled)
	config.OpenAI.MaxNewsLength = int(getEnvInt64("OPENAI_MAX_NEWS_LENGTH", int64(config.OpenAI.MaxNewsLength)))
	config.OpenAI.MinNewsLength = int(getEnvInt64("OPENAI_MIN_NEWS_LENGTH", int64(config.OpenAI.MinNewsLength)))
	config.OpenAI.PreserveEmojis = getEnvBool("OPENAI_PRESERVE_EMOJIS", config.OpenAI.PreserveEmojis)
	config.OpenAI.AddSource = getEnvBool("OPENAI_ADD_SOURCE", config.OpenAI.AddSource)
	config.OpenAI.Language = getEnvString("OPENAI_LANGUAGE", config.OpenAI.Language)

	// MTProto settings
	config.MTProto.APIID = int(getEnvInt64("MT_PROTO_API_ID", int64(config.MTProto.APIID)))
	config.MTProto.APIHash = getEnvString("MT_PROTO_API_HASH", config.MTProto.APIHash)
	config.MTProto.Phone = getEnvString("MT_PROTO_PHONE", config.MTProto.Phone)
	config.MTProto.Enabled = getEnvBool("MT_PROTO_ENABLED", config.MTProto.Enabled)
	config.MTProto.AuthCode = getEnvString("MT_PROTO_AUTH_CODE", config.MTProto.AuthCode)
	config.MTProto.UseTestDC = getEnvBool("MT_PROTO_USE_TEST_DC", config.MTProto.UseTestDC)

	// Twitter settings
	config.Twitter.ConsumerKey = getEnvString("TWITTER_CONSUMER_KEY", config.Twitter.ConsumerKey)
	config.Twitter.ConsumerSecret = getEnvString("TWITTER_CONSUMER_SECRET", config.Twitter.ConsumerSecret)
	config.Twitter.AccessToken = getEnvString("TWITTER_ACCESS_TOKEN", config.Twitter.AccessToken)
	config.Twitter.AccessSecret = getEnvString("TWITTER_ACCESS_SECRET", config.Twitter.AccessSecret)
	config.Twitter.Enabled = getEnvBool("TWITTER_ENABLED", config.Twitter.Enabled)
	config.Twitter.Users = getEnvStringSlice("TWITTER_USERS", config.Twitter.Users)
	config.Twitter.MaxTweetsPerUser = int(getEnvInt64("TWITTER_MAX_TWEETS_PER_USER", int64(config.Twitter.MaxTweetsPerUser)))
	config.Twitter.IncludeRetweets = getEnvBool("TWITTER_INCLUDE_RETWEETS", config.Twitter.IncludeRetweets)
	config.Twitter.IncludeReplies = getEnvBool("TWITTER_INCLUDE_REPLIES", config.Twitter.IncludeReplies)
	config.Twitter.MinTweetLength = int(getEnvInt64("TWITTER_MIN_TWEET_LENGTH", int64(config.Twitter.MinTweetLength)))

	// Instagram settings
	config.Instagram.Enabled = getEnvBool("INSTAGRAM_ENABLED", config.Instagram.Enabled)
	config.Instagram.PageAccessToken = getEnvString("INSTAGRAM_PAGE_ACCESS_TOKEN", config.Instagram.PageAccessToken)
	config.Instagram.InstagramBusinessUserID = getEnvString("INSTAGRAM_BUSINESS_USER_ID", config.Instagram.InstagramBusinessUserID)
	config.Instagram.DefaultImageURL = getEnvString("INSTAGRAM_DEFAULT_IMAGE_URL", config.Instagram.DefaultImageURL)

	// RSS settings
	config.RSS.Enabled = getEnvBool("RSS_ENABLED", config.RSS.Enabled)
	config.RSS.Feeds = getEnvStringSlice("RSS_FEEDS", config.RSS.Feeds)
	config.RSS.MaxItemsPerFeed = int(getEnvInt64("RSS_MAX_ITEMS_PER_FEED", int64(config.RSS.MaxItemsPerFeed)))
	config.RSS.MinItemLength = int(getEnvInt64("RSS_MIN_ITEM_LENGTH", int64(config.RSS.MinItemLength)))

	// General settings
	config.NewsCheckMinutes = int(getEnvInt64("NEWS_CHECK_MINUTES", int64(config.NewsCheckMinutes)))
	config.MaxNewsLength = int(getEnvInt64("MAX_NEWS_LENGTH", int64(config.MaxNewsLength)))
	config.EnableSmartTruncation = getEnvBool("ENABLE_SMART_TRUNCATION", config.EnableSmartTruncation)

	// API settings
	// Railway автоматически устанавливает переменную PORT
	// Используем её если доступна, иначе используем API_PORT или дефолт
	if port := os.Getenv("PORT"); port != "" {
		config.API.Port = port
	} else {
		config.API.Port = getEnvString("API_PORT", "8080")
	}
	config.API.MiniAppURL = getEnvString("MINIAPP_URL", "")

	return config, nil
}
