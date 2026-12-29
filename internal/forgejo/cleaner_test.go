package forgejo

import (
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

func TestNew_ConfigAndPolicyAreProvided_ReturnCleaner(t *testing.T) {
	policy := cleaner.NewPolicy(7 * 24 * time.Hour)

	const baseURL = "https://forgejo.example/"

	cfg := Config{
		baseURL:        baseURL,
		owner:          "platform",
		username:       "cleaner",
		password:       "secret",
		requestTimeout: 5 * time.Second,
	}

	got := New(policy, cfg)
	if got == nil {
		t.Fatal("New() returned nil cleaner")
	}

	if got.config.baseURL != baseURL {
		t.Errorf("New() baseURL = %s, want %s", got.config.baseURL, baseURL)
	}

	if got.config.owner != cfg.owner {
		t.Errorf("New() owner = %s, want %s", got.config.owner, cfg.owner)
	}

	if got.config.username != cfg.username {
		t.Errorf("New() username = %s, want %s", got.config.username, cfg.username)
	}

	if got.config.password != cfg.password {
		t.Errorf("New() password = %s, want %s", got.config.password, cfg.password)
	}

	if got.policy != policy {
		t.Errorf("New() policy = %#v, want %#v", got.policy, policy)
	}

	if got.http == nil {
		t.Fatal("New() returned cleaner with nil HTTP client")
	}

	wantTimeout := cfg.requestTimeout
	if got.http.Timeout != wantTimeout {
		t.Errorf("New() HTTP client timeout = %v, want %v", got.http.Timeout, wantTimeout)
	}
}
