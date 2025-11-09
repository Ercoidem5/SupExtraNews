package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"tgcbot/aggregator"
	"tgcbot/api"
	"tgcbot/config"

	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	// Load configuration from environment variables
	cfg, err := config.LoadConfig("")
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
	}

	// Create aggregator
	agg := aggregator.NewAggregator(cfg, logger)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize aggregator
	if err := agg.Initialize(ctx); err != nil {
		logger.Fatal("Failed to initialize aggregator", zap.Error(err))
	}

	// Start API server if port is configured
	if cfg.API.Port != "" {
		mod := agg.GetModerator()
		if mod != nil {
			apiServer := api.NewServer(mod, logger, cfg.TelegramToken, cfg.API.Port)
			go func() {
				if err := apiServer.Start(ctx); err != nil {
					logger.Error("API server error", zap.Error(err))
				}
			}()
		}
	}

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Received shutdown signal")
		cancel()
	}()

	// Run aggregator
	logger.Info("Starting news aggregator")
	if err := agg.Run(ctx); err != nil {
		logger.Error("Aggregator stopped with error", zap.Error(err))
	}

	// Cleanup
	if err := agg.Close(); err != nil {
		logger.Error("Error during cleanup", zap.Error(err))
	}

	logger.Info("Shutdown complete")
}
