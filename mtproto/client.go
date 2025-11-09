package mtproto

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"go.uber.org/zap"
)

type Client struct {
	client *telegram.Client
	api    *tg.Client
	config *Config
	logger *zap.Logger
}

type Config struct {
	APIID     int
	APIHash   string
	Phone     string
	AuthCode  string
	UseTestDC bool
}

type codeAuthenticator struct {
	phone  string
	code   chan string
	logger *zap.Logger
}

func (a *codeAuthenticator) Phone(_ context.Context) (string, error) {
	return a.phone, nil
}

func (a *codeAuthenticator) Password(_ context.Context) (string, error) {
	return "", nil
}

func (a *codeAuthenticator) AcceptTermsOfService(_ context.Context, tos *tg.HelpTermsOfService) error {
	return nil
}

func (a *codeAuthenticator) SignUp(_ context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, nil
}

func (a *codeAuthenticator) Code(_ context.Context, sentCode *tg.AuthSentCode) (string, error) {
	a.logger.Info("Telegram sent authentication code",
		zap.String("phone", a.phone),
		zap.String("type", sentCode.Type.String()),
	)

	// Wait for the code to be entered
	a.logger.Info("Please enter the code you received from Telegram")
	code := <-a.code
	a.logger.Info("Code received, attempting authentication")
	return code, nil
}

func NewClient(config *Config, logger *zap.Logger) *Client {
	return &Client{
		config: config,
		logger: logger,
	}
}

func (c *Client) Connect(ctx context.Context) error {
	c.logger.Info("Connecting to Telegram...")

	opts := telegram.Options{
		Logger: c.logger,
	}

	if c.config.UseTestDC {
		opts.DC = 2
	}

	client := telegram.NewClient(c.config.APIID, c.config.APIHash, opts)

	// Create a new context for the client run that won't be cancelled
	clientCtx := context.Background()

	// Run the client in a separate goroutine
	go func() {
		c.logger.Info("Starting client run...")
		if err := client.Run(clientCtx, func(ctx context.Context) error {
			c.client = client
			c.api = client.API()
			c.logger.Info("Client initialized successfully")
			return nil
		}); err != nil {
			c.logger.Error("Client run failed", zap.Error(err))
		}
	}()

	// Wait for client to be initialized
	c.logger.Info("Waiting for client initialization...")
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(5 * time.Second):
		if c.client == nil {
			return fmt.Errorf("client initialization timeout")
		}
		c.logger.Info("Client initialized")
	}

	return nil
}

func (c *Client) Authenticate(ctx context.Context) error {
	c.logger.Info("Starting authentication process",
		zap.String("phone", c.config.Phone))

	// Create a channel for receiving the authentication code
	codeChan := make(chan string, 1)
	authenticator := &codeAuthenticator{
		phone:  c.config.Phone,
		code:   codeChan,
		logger: c.logger,
	}

	// Create auth flow
	flow := auth.NewFlow(
		auth.CodeOnly(c.config.Phone, authenticator),
		auth.SendCodeOptions{},
	)

	// Run authentication in a separate goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := c.client.Auth().IfNecessary(ctx, flow); err != nil {
			errChan <- fmt.Errorf("failed to authenticate: %w", err)
			return
		}
		errChan <- nil
	}()

	// Wait for the code to be entered
	select {
	case <-ctx.Done():
		return ctx.Err()
	case code := <-codeChan:
		c.logger.Info("Received authentication code")
		// Send the code back to the authenticator
		codeChan <- code
	case err := <-errChan:
		return err
	}

	// Wait for authentication to complete
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errChan:
		return err
	}
}

func (c *Client) GetChannelMessages(ctx context.Context, channel string, limit int) ([]*tg.Message, error) {
	// Convert channel string to int64
	channelID, err := strconv.ParseInt(channel, 10, 64)
	if err != nil {
		// If not a number, try to resolve username
		resolved, err := c.api.ContactsResolveUsername(ctx, channel)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve username: %w", err)
		}
		channelID = resolved.Chats[0].(*tg.Channel).ID
	}

	// Get channel info
	channels, err := c.api.ChannelsGetChannels(ctx, []tg.InputChannelClass{
		&tg.InputChannel{
			ChannelID:  channelID,
			AccessHash: 0, // This will be filled by Telegram
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get channel info: %w", err)
	}

	// Get messages
	messages, err := c.api.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{
		Channel: channels.GetChats()[0].(*tg.Channel).AsInput(),
		ID:      []tg.InputMessageClass{&tg.InputMessageID{ID: 0}},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}

	// Convert to []*tg.Message
	var result []*tg.Message
	switch m := messages.(type) {
	case *tg.MessagesChannelMessages:
		for _, msg := range m.Messages {
			if message, ok := msg.(*tg.Message); ok {
				result = append(result, message)
			}
		}
	case *tg.MessagesMessages:
		for _, msg := range m.Messages {
			if message, ok := msg.(*tg.Message); ok {
				result = append(result, message)
			}
		}
	default:
		return nil, fmt.Errorf("unexpected messages type: %T", messages)
	}

	return result, nil
}

func (c *Client) SendMessage(ctx context.Context, channelID int64, message string) error {
	_, err := c.api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{
		Peer: &tg.InputPeerChannel{
			ChannelID:  channelID,
			AccessHash: 0, // This will be filled by Telegram
		},
		Message: message,
	})
	return err
}

func (c *Client) Close() error {
	if c.client != nil {
		// The client will be stopped automatically when the context is cancelled
		return nil
	}
	return nil
}
