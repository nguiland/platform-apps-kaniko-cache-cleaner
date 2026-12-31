package forgejo

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/nguiland/go-libs-commons/strconvutils"
	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils"
)

type Config struct {
	baseURL        string
	owner          string
	credentials    credentials
	requestTimeout time.Duration
}

func NewConfig() (Config, error) {
	timeout, err := requestTimeout()
	if err != nil {
		return Config{}, err
	}
	baseURL := strings.TrimSpace(os.Getenv(EnvVarURL))
	if stringutils.IsEmpty(baseURL) {
		return Config{}, fmt.Errorf("%s is required", EnvVarURL)
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || !urlutils.IsValidBaseURL(parsed) {
		return Config{}, fmt.Errorf("%s must be an HTTP(S) origin without credentials", EnvVarURL)
	}
	owner := strings.TrimSpace(os.Getenv(EnvVarOwner))
	if stringutils.IsEmpty(owner) {
		return Config{}, fmt.Errorf("%s is required", EnvVarOwner)
	}
	username := strings.TrimSpace(os.Getenv(EnvVarUsername))
	if stringutils.IsEmpty(username) {
		return Config{}, fmt.Errorf("%s is required", EnvVarUsername)
	}
	password := os.Getenv(EnvVarPassword)
	if stringutils.IsBlank(password) {
		return Config{}, fmt.Errorf("%s is required", EnvVarPassword)
	}
	return Config{
		baseURL:        baseURL,
		owner:          owner,
		credentials:    newCredentials(username, password),
		requestTimeout: timeout,
	}, nil
}

func requestTimeout() (time.Duration, error) {
	timeout := strings.TrimSpace(os.Getenv(EnvVarRequestTimeoutSeconds))

	if stringutils.IsEmpty(timeout) {
		return time.Duration(DefaultRequestTimeoutSeconds) * time.Second, nil
	}

	seconds, err := strconvutils.ParseNumberInClosedInterval(
		timeout,
		MinRequestTimeoutSeconds,
		MaxRequestTimeoutSeconds,
	)
	if err != nil {
		return 0, fmt.Errorf("%s is invalid: %w", EnvVarRequestTimeoutSeconds, err)
	}

	return time.Duration(seconds) * time.Second, nil
}
