package rss

import (
	"context"
	"time"

	"github.com/mmcdole/gofeed"
	"go.uber.org/zap"
)

type Client struct {
	fp     *gofeed.Parser
	config *Config
	logger *zap.Logger
}

type Config struct {
	Feeds           []string
	MaxItemsPerFeed int
	MinItemLength   int
	Enabled         bool
}

type Item struct {
	Title    string
	Text     string
	Link     string
	ImageURL string
	Source   string
	Time     time.Time
}

func NewClient(cfg *Config, logger *zap.Logger) *Client {
	return &Client{fp: gofeed.NewParser(), config: cfg, logger: logger}
}

func (c *Client) Fetch(ctx context.Context) ([]Item, error) {
	if !c.config.Enabled {
		return nil, nil
	}
	var items []Item
	for _, url := range c.config.Feeds {
		feed, err := c.fp.ParseURLWithContext(url, ctx)
		if err != nil {
			c.logger.Warn("Failed to fetch RSS", zap.String("feed", url), zap.Error(err))
			continue
		}
		count := 0
		for _, it := range feed.Items {
			if c.config.MaxItemsPerFeed > 0 && count >= c.config.MaxItemsPerFeed {
				break
			}
			text := it.Content
			if text == "" {
				text = it.Description
			}
			if c.config.MinItemLength > 0 && len(text) < c.config.MinItemLength {
				continue
			}
			var t time.Time
			if it.PublishedParsed != nil {
				t = *it.PublishedParsed
			} else {
				t = time.Now()
			}
			imageURL := ""
			if it.Image != nil {
				imageURL = it.Image.URL
			}
			items = append(items, Item{
				Title:    it.Title,
				Text:     text,
				Link:     it.Link,
				ImageURL: imageURL,
				Source:   feed.Title,
				Time:     t,
			})
			count++
		}
	}
	return items, nil
}

