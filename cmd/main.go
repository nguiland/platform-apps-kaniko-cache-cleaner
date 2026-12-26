package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/command"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/factory"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.New()
	if err != nil {
		return err
	}
	cleaner, err := factory.New(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	return command.Run(ctx, cleaner, time.Now(), os.Stdout)
}
