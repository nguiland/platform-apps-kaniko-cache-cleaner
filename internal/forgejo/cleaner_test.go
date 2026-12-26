package forgejo

import (
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

func TestNew_ConfigAndPolicyAreProvided_ReturnCleaner(t *testing.T) {
	policy := cleaner.NewPolicy(7 * 24 * time.Hour)

	cfg := Config{
		baseURL:        "https://forgejo.example/",
		owner:          "platform",
		username:       "cleaner",
		password:       "secret",
		requestTimeout: 5 * time.Second,
	}

	got := New(policy, cfg)
	if got == nil {
		t.Fatal("New() returned nil cleaner")
	}

	if got.baseURL != "https://forgejo.example/api/v1" {
		t.Errorf("New() baseURL = %q, want %q",
			got.baseURL, "https://forgejo.example/api/v1")
	}

	if got.owner != cfg.owner {
		t.Errorf("New() owner = %q, want %q", got.owner, cfg.owner)
	}

	if got.username != cfg.username {
		t.Errorf("New() username = %q, want %q", got.username, cfg.username)
	}

	if got.password != cfg.password {
		t.Errorf("New() password = %q, want %q", got.password, cfg.password)
	}

	if got.policy != policy {
		t.Errorf("New() policy = %#v, want %#v", got.policy, policy)
	}

	if got.http == nil {
		t.Fatal("New() returned cleaner with nil HTTP client")
	}

	wantTimeout := cfg.requestTimeout
	if got.http.Timeout != wantTimeout {
		t.Errorf("New() HTTP client timeout = %v, want %v",
			got.http.Timeout, wantTimeout)
	}
}
