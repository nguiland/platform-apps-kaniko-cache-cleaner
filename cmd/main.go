package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/factory"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/logging"
)

func main() {
	logger := logging.New()

	scope, deleted, err := run(config.New, factory.New)
	if err != nil {
		logger.Error(messageErrorHasOccurred, logEntryKeyError, err)
		os.Exit(1)
	}

	logger.Info(fmt.Sprintf(messageFormatCleanupComplete, deleted), logEntryKeyScope, scope)
}

func run(
	configSupplier func() (config.Config, error),
	cleanerSupplier func(config.Config) (cleaner.Cleaner, error),
) (string, int, error) {
	cfg, err := configSupplier()
	if err != nil {
		return stringutils.Empty, 0, err
	}
	cleaner, err := cleanerSupplier(cfg)
	if err != nil {
		return stringutils.Empty, 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	deleted, err := cleaner.Clean(ctx, time.Now())
	return cleaner.Scope(), deleted, err
}
