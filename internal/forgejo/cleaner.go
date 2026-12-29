package forgejo

import (
	"net/http"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

type Cleaner struct {
	config Config
	http   *http.Client
	policy cleaner.Policy
}

var _ cleaner.Cleaner = (*Cleaner)(nil)

func New(policy cleaner.Policy, cfg Config) *Cleaner {
	return &Cleaner{
		config: cfg,
		http:   &http.Client{Timeout: cfg.requestTimeout},
		policy: policy,
	}
}
