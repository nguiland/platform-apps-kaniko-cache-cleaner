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

	if got.config != cfg {
		t.Errorf("New() config = %#v, want %#v", got.config, cfg)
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
