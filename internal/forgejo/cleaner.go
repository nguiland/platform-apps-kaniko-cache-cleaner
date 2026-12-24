package forgejo

import (
	"net/http"
	"strings"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

type Cleaner struct {
	baseURL  string
	username string
	password string
	http     *http.Client
}

var _ cleaner.Cleaner = (*Cleaner)(nil)

func New(baseURL, username, password string) *Cleaner {
	return &Cleaner{
		baseURL:  strings.TrimRight(baseURL, "/") + "/api/v1",
		username: username,
		password: password,
		http:     &http.Client{Timeout: 20 * time.Second},
	}
}
