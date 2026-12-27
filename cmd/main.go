package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/command"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/factory"
)

func main() {
	if err := run(config.New, factory.New, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(
	configSupplier func() (config.Config, error),
	cleanerSupplier func(cfg config.Config) (cleaner.Cleaner, error),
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
