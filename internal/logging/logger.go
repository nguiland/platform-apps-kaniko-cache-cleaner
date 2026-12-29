package logging

import (
	"log/slog"
	"os"
)

func New() *slog.Logger {
	return slog.New(&handler{
		stdoutHandler: slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
		stderrHandler: slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelError,
		}),
	})
}
