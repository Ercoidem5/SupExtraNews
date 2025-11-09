package twitter

import (
	"context"
	"fmt"
	"time"

	"github.com/dghubble/go-twitter/twitter"
	"github.com/dghubble/oauth1"
	"go.uber.org/zap"
)

type Client struct {
	client *twitter.Client
	config *Config
	logger *zap.Logger
}

type Config struct {
	ConsumerKey      string
	ConsumerSecret   string
	AccessToken      string
	AccessSecret     string
	Enabled          bool
	Users            []string
	MaxTweetsPerUser int
	IncludeRetweets  bool
	IncludeReplies   bool
	MinTweetLength   int
}

func NewClient(config *Config, logger *zap.Logger) *Client {
	return &Client{
		config: config,
		logger: logger,
	}
}

func (c *Client) Initialize() error {
	if !c.config.Enabled {
		return nil
	}

	config := oauth1.NewConfig(c.config.ConsumerKey, c.config.ConsumerSecret)
	token := oauth1.NewToken(c.config.AccessToken, c.config.AccessSecret)
	httpClient := config.Client(oauth1.NoContext, token)

	c.client = twitter.NewClient(httpClient)
	return nil
}

func (c *Client) GetUserTweets(ctx context.Context, username string) ([]twitter.Tweet, error) {
	if !c.config.Enabled {
		return nil, nil
	}

	user, _, err := c.client.Users.Show(&twitter.UserShowParams{
		ScreenName: username,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	tweets, _, err := c.client.Timelines.UserTimeline(&twitter.UserTimelineParams{
		UserID:          user.ID,
		Count:           c.config.MaxTweetsPerUser,
		IncludeRetweets: &c.config.IncludeRetweets,
		ExcludeReplies:  &c.config.IncludeReplies,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get tweets: %w", err)
	}

	// Filter tweets by length
	var filteredTweets []twitter.Tweet
	for _, tweet := range tweets {
		if len(tweet.Text) >= c.config.MinTweetLength {
			filteredTweets = append(filteredTweets, tweet)
		}
	}

	return filteredTweets, nil
}

func (c *Client) FormatTweet(tweet twitter.Tweet) string {
	// Format tweet with source and timestamp
	timestamp := tweet.CreatedAt
	parsedTime, err := time.Parse(time.RubyDate, timestamp)
	if err != nil {
		c.logger.Error("Failed to parse tweet timestamp",
			zap.Error(err),
		)
		parsedTime = time.Now()
	}

	formattedTime := parsedTime.Format("2006-01-02 15:04:05")

	return fmt.Sprintf("🐦 From @%s (%s):\n\n%s\n\n🔗 Source: https://twitter.com/%s/status/%s",
		tweet.User.ScreenName,
		formattedTime,
		tweet.Text,
		tweet.User.ScreenName,
		tweet.IDStr,
	)
}

func (c *Client) Close() error {
	// Twitter client doesn't require explicit cleanup
	return nil
}
