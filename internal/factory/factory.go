package factory

import (
	"fmt"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/forgejo"
	queryutils "github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils/query"
)

func New(cfg config.Config) (cleaner.Cleaner, error) {
	policy := cleaner.NewPolicy(cfg.Retention)
	switch cfg.RegistryBackend {
	case stringutils.Empty, config.BackendForgejo:
		cfg, err := forgejo.NewConfig()
		if err != nil {
			return nil, err
		}
		return forgejo.New(policy, cfg, queryutils.AppendParam), nil
	default:
		return nil, fmt.Errorf(messageFormatUnsupportedRegistry, cfg.RegistryBackend)
	}
}
