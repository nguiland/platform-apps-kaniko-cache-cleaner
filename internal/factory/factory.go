package factory

import (
	"fmt"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/forgejo"
)

func New(backend string) (cleaner.Cleaner, string, error) {
	switch backend {
	case "", "forgejo":
		return forgejo.NewFromEnv()
	default:
		return nil, "", fmt.Errorf("Unsupported registry backend %q", backend)
	}
}
