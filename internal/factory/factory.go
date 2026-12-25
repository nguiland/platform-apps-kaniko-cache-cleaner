package factory

import (
	"fmt"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/forgejo"
)

func New(backend string, retention time.Duration) (cleaner.Cleaner, string, error) {
	policy := cleaner.NewPolicy(retention)
	switch backend {
	case "", "forgejo":
		return forgejo.NewFromEnv(policy)
	default:
		return nil, "", fmt.Errorf("Unsupported registry backend %q", backend)
	}
}
