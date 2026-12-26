package forgejo

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/nguiland/go-libs-commons/strconvutils"
	"github.com/nguiland/go-libs-commons/stringutils"
)

type Config struct {
	baseURL        string
	owner          string
	username       string
	password       string
	requestTimeout time.Duration
}

func NewConfig() (Config, error) {
	timeout, err := requestTimeout()
	if err != nil {
		return Config{}, err
	}
	baseURL := strings.TrimSpace(os.Getenv(envVarURL))
	if stringutils.IsEmpty(baseURL) {
		return Config{}, fmt.Errorf("%s is required", envVarURL)
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || !isValidBaseURL(parsed) {
		return Config{}, fmt.Errorf("%s must be an HTTP(S) origin without credentials", envVarURL)
	}
	owner := strings.TrimSpace(os.Getenv(envVarOwner))
	if stringutils.IsEmpty(owner) {
		return Config{}, fmt.Errorf("%s is required", envVarOwner)
	}
	username := strings.TrimSpace(os.Getenv(envVarUsername))
	if stringutils.IsEmpty(username) {
		return Config{}, fmt.Errorf("%s is required", envVarUsername)
	}
	password := os.Getenv(envVarPassword)
	if stringutils.IsBlank(password) {
		return Config{}, fmt.Errorf("%s is required", envVarPassword)
	}
	return Config{
		baseURL:        baseURL,
		owner:          owner,
		username:       username,
		password:       password,
		requestTimeout: timeout,
	}, nil
}

func isValidBaseURL(baseURL *url.URL) bool {
	if baseURL == nil {
		return false
	}

	if strings.HasSuffix(baseURL.Host, ":") {
		return false
	}

	if port := baseURL.Port(); port != "" {
		portNumber, err := strconv.ParseUint(port, 10, 16)
		if err != nil || portNumber == 0 {
			return false
		}
	}

	return stringutils.IsNotEmpty(baseURL.Hostname()) &&
		(baseURL.Scheme == "http" || baseURL.Scheme == "https") &&
		baseURL.User == nil &&
		(stringutils.IsEmpty(baseURL.Path) || baseURL.Path == "/") &&
		stringutils.IsEmpty(baseURL.RawQuery) &&
		!baseURL.ForceQuery &&
		stringutils.IsEmpty(baseURL.Fragment)
}

func requestTimeout() (time.Duration, error) {
	timeout := strings.TrimSpace(os.Getenv(envVarRequestTimeoutSeconds))

	if stringutils.IsEmpty(timeout) {
		return time.Duration(defaultRequestTimeoutSeconds) * time.Second, nil
	}

	seconds, err := strconvutils.ParseNumberInClosedInterval(
		timeout,
		minRequestTimeoutSeconds,
		maxRequestTimeoutSeconds,
	)
	if err != nil {
		return 0, fmt.Errorf("%s is invalid: %w", envVarRequestTimeoutSeconds, err)
	}

	return time.Duration(seconds) * time.Second, nil
}
