package main

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/command"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/factory"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/logging"
)

func main() {
	logger := logging.New()

	if err := run(config.New, factory.New, os.Stdout); err != nil {
		logger.Error(errorMessage, errorKey, err)
		os.Exit(1)
	}
}

func run(
	configSupplier func() (config.Config, error),
	cleanerSupplier func(config.Config) (cleaner.Cleaner, error),
	stdout io.Writer,
) error {
	cfg, err := configSupplier()
	if err != nil {
		return err
	}
	cleaner, err := cleanerSupplier(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	return command.Run(ctx, cleaner, time.Now(), stdout)
}
