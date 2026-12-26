package factory

import (
	"strings"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/forgejo"
)

func TestNew_BackendIsEmptyOrForgejo_SelectForgejo(t *testing.T) {
	t.Setenv("FORGEJO_URL", "https://example.com")
	t.Setenv("FORGEJO_OWNER", "tenant")
	t.Setenv("FORGEJO_USERNAME", "bot")
	t.Setenv("FORGEJO_PASSWORD", "token")

	for _, backend := range []string{stringutils.Empty, backendForgejo} {
		cfg := config.Config{
			RegistryBackend: backend,
			Retention:       time.Hour,
		}
		t.Run("backend="+backend, func(t *testing.T) {
			c, err := New(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := c.(*forgejo.Cleaner); !ok {
				t.Fatalf("Unexpected cleaner: %T", c)
			}
		})
	}
}

func TestNew_BackendIsUnsupported_ReturnError(t *testing.T) {
	cfg := config.Config{
		RegistryBackend: "unsupported",
		Retention:       time.Hour,
	}
	_, err := New(cfg)
	if err == nil || !strings.Contains(err.Error(), `Unsupported registry backend "unsupported"`) {
		t.Fatalf("Expected unsupported backend error, got %v", err)
	}
}

func TestNew_ForgejoConfigIsInvalid_ReturnError(t *testing.T) {
	t.Setenv("FORGEJO_URL", stringutils.Empty)

	cfg := config.Config{
		RegistryBackend: backendForgejo,
		Retention:       time.Hour,
	}
	_, err := New(cfg)
	if err == nil {
		t.Fatalf("New() did not return an error, want error")
	}
}
