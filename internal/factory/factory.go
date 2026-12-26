package factory

import (
	"fmt"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/forgejo"
)

func New(backend string, retention time.Duration) (cleaner.Cleaner, error) {
	policy := cleaner.NewPolicy(retention)
	switch backend {
	case stringutils.Empty, backendForgejo:
		cfg, err := forgejo.NewConfig()
		if err != nil {
			return nil, err
		}
		return forgejo.New(policy, cfg), nil
	default:
		return nil, fmt.Errorf("Unsupported registry backend %q", backend)
	}
}
