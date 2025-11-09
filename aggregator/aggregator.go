package aggregator

import (
	"context"
	"fmt"
	"time"

	"tgcbot/config"
	"tgcbot/instagram"
	"tgcbot/moderator"
	"tgcbot/mtproto"
	"tgcbot/openai"
	"tgcbot/rss"
	"tgcbot/twitter"

	"go.uber.org/zap"
)

type Aggregator struct {
	config     *config.Config
	mtproto    *mtproto.Client
	twitter    *twitter.Client
	rss        *rss.Client
	instagram  *instagram.Client
	openai     *openai.Client
	mod        *moderator.Moderator
	logger     *zap.Logger
	lastUpdate time.Time
}

func NewAggregator(config *config.Config, logger *zap.Logger) *Aggregator {
	return &Aggregator{
		config:     config,
		logger:     logger,
		lastUpdate: time.Now(),
	}
}

func (a *Aggregator) Initialize(ctx context.Context) error {
	if a.config.MTProto.Enabled {
		mtprotoConfig := &mtproto.Config{
			APIID:     a.config.MTProto.APIID,
			APIHash:   a.config.MTProto.APIHash,
			Phone:     a.config.MTProto.Phone,
			AuthCode:  a.config.MTProto.AuthCode,
			UseTestDC: a.config.MTProto.UseTestDC,
		}

		a.mtproto = mtproto.NewClient(mtprotoConfig, a.logger)

		// Try to connect
		if err := a.mtproto.Connect(ctx); err != nil {
			return fmt.Errorf("failed to connect MTProto client: %w", err)
		}

		// Try to authenticate with retries
		maxRetries := 3
		for i := 0; i < maxRetries; i++ {
			err := a.mtproto.Authenticate(ctx)
			if err == nil {
				break
			}
			if i == maxRetries-1 {
				return fmt.Errorf("failed to authenticate MTProto client after %d attempts: %w", maxRetries, err)
			}
			a.logger.Warn("Authentication failed, retrying...",
				zap.Int("attempt", i+1),
				zap.Error(err),
			)
			time.Sleep(time.Second * 2)
		}
	}

	if a.config.Twitter.Enabled {
		twitterConfig := &twitter.Config{
			ConsumerKey:      a.config.Twitter.ConsumerKey,
			ConsumerSecret:   a.config.Twitter.ConsumerSecret,
			AccessToken:      a.config.Twitter.AccessToken,
			AccessSecret:     a.config.Twitter.AccessSecret,
			Enabled:          a.config.Twitter.Enabled,
			Users:            a.config.Twitter.Users,
			MaxTweetsPerUser: a.config.Twitter.MaxTweetsPerUser,
			IncludeRetweets:  a.config.Twitter.IncludeRetweets,
			IncludeReplies:   a.config.Twitter.IncludeReplies,
			MinTweetLength:   a.config.Twitter.MinTweetLength,
		}

		a.twitter = twitter.NewClient(twitterConfig, a.logger)
		if err := a.twitter.Initialize(); err != nil {
			return fmt.Errorf("failed to initialize Twitter client: %w", err)
		}
	}

	if a.config.RSS.Enabled {
		rssConfig := &rss.Config{
			Feeds:           a.config.RSS.Feeds,
			MaxItemsPerFeed: a.config.RSS.MaxItemsPerFeed,
			MinItemLength:   a.config.RSS.MinItemLength,
			Enabled:         a.config.RSS.Enabled,
		}
		a.rss = rss.NewClient(rssConfig, a.logger)
	}

	if a.config.Instagram.Enabled {
		instaCfg := &instagram.Config{
			PageAccessToken:         a.config.Instagram.PageAccessToken,
			InstagramBusinessUserID: a.config.Instagram.InstagramBusinessUserID,
			DefaultImageURL:         a.config.Instagram.DefaultImageURL,
			Enabled:                 a.config.Instagram.Enabled,
		}
		a.instagram = instagram.NewClient(instaCfg, a.logger)
		if err := a.instagram.Initialize(); err != nil {
			return fmt.Errorf("failed to initialize Instagram client: %w", err)
		}
	}

	// Initialize OpenAI client
	if a.config.OpenAI.Enabled {
		openaiCfg := &openai.Config{
			APIKey:         a.config.OpenAI.APIKey,
			Model:          a.config.OpenAI.Model,
			MaxTokens:      a.config.OpenAI.MaxTokens,
			Temperature:    a.config.OpenAI.Temperature,
			SystemPrompt:   a.config.OpenAI.SystemPrompt,
			RewritePrompt:  a.config.OpenAI.RewritePrompt,
			Enabled:        a.config.OpenAI.Enabled,
			MaxNewsLength:  a.config.OpenAI.MaxNewsLength,
			MinNewsLength:  a.config.OpenAI.MinNewsLength,
			PreserveEmojis: a.config.OpenAI.PreserveEmojis,
			AddSource:      a.config.OpenAI.AddSource,
			Language:       a.config.OpenAI.Language,
		}
		a.openai = openai.NewClient(openaiCfg, a.logger)
		if err := a.openai.Initialize(); err != nil {
			return fmt.Errorf("failed to initialize OpenAI client: %w", err)
		}
	}

	// Initialize moderator bot
	a.mod = moderator.NewModerator(a.config.TelegramToken, a.config.AdminUserIDs, a.config.AllowedUserIDs, a.logger)

	// Устанавливаем URL Mini App если настроен
	if a.config.API.MiniAppURL != "" {
		a.mod.SetMiniAppURL(a.config.API.MiniAppURL)
	}

	if err := a.mod.Start(ctx); err != nil {
		return fmt.Errorf("failed to start moderator: %w", err)
	}

	// Wire approval callback
	a.mod.OnApprove(func(text string, imageURL string) {
		// Publish to public Telegram channel
		if err := a.mtproto.SendMessage(context.Background(), a.config.PublicChannelID, text); err != nil {
			a.logger.Error("Failed to publish approved item to public channel", zap.Error(err))
		}

		// Publish to Instagram if enabled
		if a.instagram != nil {
			img := imageURL
			if img == "" {
				img = a.config.Instagram.DefaultImageURL
			}
			if img != "" {
				if err := a.instagram.PostPhoto(context.Background(), img, text); err != nil {
					a.logger.Error("Failed to publish to Instagram", zap.Error(err))
				}
			}
		}
	})

	return nil
}

func (a *Aggregator) ProcessTelegramChannels(ctx context.Context) error {
	if !a.config.MTProto.Enabled {
		return nil
	}

	for _, channel := range a.config.TelegramChannels {
		messages, err := a.mtproto.GetChannelMessages(ctx, channel, 10)
		if err != nil {
			a.logger.Error("Failed to get messages from channel",
				zap.String("channel", channel),
				zap.Error(err),
			)
			continue
		}

		for _, msg := range messages {
			msgTime := time.Unix(int64(msg.Date), 0)
			if msgTime.Before(a.lastUpdate) {
				continue
			}

			// Format message with source
			formattedMsg := fmt.Sprintf("📢 From %s:\n\n%s\n\n🔗 Source: https://t.me/%s/%d",
				channel,
				msg.Message,
				channel,
				msg.ID,
			)

			// Rewrite with OpenAI if enabled
			if a.openai != nil {
				rewritten, err := a.openai.RewriteNews(ctx, formattedMsg)
				if err != nil {
					a.logger.Error("Failed to rewrite news with OpenAI",
						zap.String("channel", channel),
						zap.Error(err),
					)
					// Continue with original message if rewriting fails
				} else {
					formattedMsg = rewritten
				}
			}

			// Truncate if needed
			if len(formattedMsg) > a.config.MaxNewsLength && a.config.EnableSmartTruncation {
				formattedMsg = formattedMsg[:a.config.MaxNewsLength-3] + "..."
			}

			// Send to moderator for approval
			a.mod.Submit(formattedMsg, "")
		}
	}

	return nil
}

func (a *Aggregator) ProcessTwitter(ctx context.Context) error {
	if !a.config.Twitter.Enabled {
		return nil
	}

	for _, username := range a.config.Twitter.Users {
		tweets, err := a.twitter.GetUserTweets(ctx, username)
		if err != nil {
			a.logger.Error("Failed to get tweets from user",
				zap.String("username", username),
				zap.Error(err),
			)
			continue
		}

		for _, tweet := range tweets {
			// Format tweet
			formattedTweet := a.twitter.FormatTweet(tweet)

			// Rewrite with OpenAI if enabled
			if a.openai != nil {
				rewritten, err := a.openai.RewriteNews(ctx, formattedTweet)
				if err != nil {
					a.logger.Error("Failed to rewrite tweet with OpenAI",
						zap.String("username", username),
						zap.Error(err),
					)
					// Continue with original tweet if rewriting fails
				} else {
					formattedTweet = rewritten
				}
			}

			// Truncate if needed
			if len(formattedTweet) > a.config.MaxNewsLength && a.config.EnableSmartTruncation {
				formattedTweet = formattedTweet[:a.config.MaxNewsLength-3] + "..."
			}

			// Send to moderator for approval
			a.mod.Submit(formattedTweet, "")
		}
	}

	return nil
}

func (a *Aggregator) ProcessRSS(ctx context.Context) error {
	if a.rss == nil {
		return nil
	}
	items, err := a.rss.Fetch(ctx)
	if err != nil {
		return err
	}
	for _, it := range items {
		text := fmt.Sprintf("📰 %s\n\n%s\n\n🔗 %s", it.Title, it.Text, it.Link)

		// Rewrite with OpenAI if enabled
		if a.openai != nil {
			rewritten, err := a.openai.RewriteNews(ctx, text)
			if err != nil {
				a.logger.Error("Failed to rewrite RSS item with OpenAI",
					zap.String("title", it.Title),
					zap.Error(err),
				)
				// Continue with original text if rewriting fails
			} else {
				text = rewritten
			}
		}

		if len(text) > a.config.MaxNewsLength && a.config.EnableSmartTruncation {
			text = text[:a.config.MaxNewsLength-3] + "..."
		}
		a.mod.Submit(text, it.ImageURL)
	}
	return nil
}

// GetModerator возвращает экземпляр модератора для внешнего доступа
func (a *Aggregator) GetModerator() *moderator.Moderator {
	return a.mod
}

func (a *Aggregator) Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Duration(a.config.NewsCheckMinutes) * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := a.ProcessTelegramChannels(ctx); err != nil {
				a.logger.Error("Failed to process Telegram channels",
					zap.Error(err),
				)
			}

			if err := a.ProcessTwitter(ctx); err != nil {
				a.logger.Error("Failed to process Twitter",
					zap.Error(err),
				)
			}

			if err := a.ProcessRSS(ctx); err != nil {
				a.logger.Error("Failed to process RSS",
					zap.Error(err),
				)
			}

			a.lastUpdate = time.Now()
		}
	}
}

func (a *Aggregator) Close() error {
	if a.mtproto != nil {
		if err := a.mtproto.Close(); err != nil {
			return err
		}
	}

	if a.twitter != nil {
		if err := a.twitter.Close(); err != nil {
			return err
		}
	}

	if a.instagram != nil {
		if err := a.instagram.Close(); err != nil {
			return err
		}
	}

	if a.openai != nil {
		if err := a.openai.Close(); err != nil {
			return err
		}
	}

	return nil
}
