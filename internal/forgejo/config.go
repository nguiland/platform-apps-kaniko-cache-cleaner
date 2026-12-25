package forgejo

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

func NewFromEnv(policy cleaner.Policy) (*Cleaner, string, error) {
	baseURL := os.Getenv("FORGEJO_URL")
	owner := os.Getenv("FORGEJO_OWNER")
	username := os.Getenv("FORGEJO_USERNAME")
	password := os.Getenv("FORGEJO_PASSWORD")
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.User != nil || (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, "", fmt.Errorf("FORGEJO_URL must be an HTTP(S) origin without credentials")
	}
	if strings.TrimSpace(owner) == "" || strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" {
		return nil, "", fmt.Errorf("FORGEJO_OWNER, FORGEJO_USERNAME, and FORGEJO_PASSWORD are required")
	}
	return New(baseURL, username, password, policy), owner, nil
}
