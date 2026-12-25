package forgejo

import (
	"strings"
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

func TestNewFromEnv_URLHasPath_ReturnError(t *testing.T) {
	t.Setenv("FORGEJO_URL", "https://example.com/api")

	_, _, err := NewFromEnv(cleaner.NewPolicy(time.Hour))
	if err == nil || !strings.Contains(err.Error(), "FORGEJO_URL") {
		t.Fatalf("Expected URL error, got %v", err)
	}
}

func TestNewFromEnv_CredentialsAreMissing_ReturnError(t *testing.T) {
	t.Setenv("FORGEJO_URL", "https://example.com")
	t.Setenv("FORGEJO_OWNER", "tenant")
	t.Setenv("FORGEJO_USERNAME", "bot")
	t.Setenv("FORGEJO_PASSWORD", "")

	_, _, err := NewFromEnv(cleaner.NewPolicy(time.Hour))
	if err == nil || !strings.Contains(err.Error(), "FORGEJO_PASSWORD") {
		t.Fatalf("Expected credentials error, got %v", err)
	}
}
