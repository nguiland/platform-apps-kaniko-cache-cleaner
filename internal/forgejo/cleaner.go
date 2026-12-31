package forgejo

import (
	"net/http"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils"
)

type Cleaner struct {
	config Config
	policy cleaner.Policy
	client *client
}

var _ cleaner.Cleaner = (*Cleaner)(nil)

func New(
	policy cleaner.Policy,
	cfg Config,
	queryParamAppender urlutils.QueryParamAppender,
) *Cleaner {
	return &Cleaner{
		config: cfg,
		policy: policy,
		client: newClient(
			cfg.baseURL,
			cfg.credentials,
			&http.Client{Timeout: cfg.requestTimeout},
			queryParamAppender,
		),
	}
}
