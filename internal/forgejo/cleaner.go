package forgejo

import (
	"net/http"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

type Cleaner struct {
	baseURL  string
	username string
	password string
	owner    string
	http     *http.Client
	policy   cleaner.Policy
}

var _ cleaner.Cleaner = (*Cleaner)(nil)

func New(policy cleaner.Policy, cfg Config) *Cleaner {
	return &Cleaner{
		baseURL:  cfg.baseURL,
		username: cfg.username,
		password: cfg.password,
		owner:    cfg.owner,
		http:     &http.Client{Timeout: cfg.requestTimeout},
		policy:   policy,
	}
}
