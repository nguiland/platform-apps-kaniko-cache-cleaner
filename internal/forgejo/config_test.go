package forgejo

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
)

func TestNewConfig_EnvironmentVariablesAreValid_ReturnConfig(t *testing.T) {
	seconds := 5

	t.Setenv(envVarURL, " https://forgejo.example/ ")
	t.Setenv(envVarOwner, " platform ")
	t.Setenv(envVarUsername, " cleaner ")
	t.Setenv(envVarPassword, "  secret  ")
	t.Setenv(envVarRequestTimeoutSeconds, strconv.Itoa(5))

	got, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig() returned unexpected error: %q", err)
	}

	want := Config{
		baseURL:        "https://forgejo.example/",
		owner:          "platform",
		username:       "cleaner",
		password:       "  secret  ",
		requestTimeout: time.Duration(seconds) * time.Second,
	}

	if got != want {
		t.Errorf("NewConfig() = %#v, want %#v", got, want)
	}
}

func TestNewConfig_EnvironmentVariableIsInvalid_ReturnError(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		value     string
		wantError string
	}{
		{
			name:      "URL is empty",
			key:       envVarURL,
			value:     "",
			wantError: fmt.Sprintf("%s is required", envVarURL),
		},
		{
			name:      "URL has invalid port syntax",
			key:       envVarURL,
			value:     "https://forgejo.example:abc",
			wantError: fmt.Sprintf("%s must be an HTTP(S) origin without credentials", envVarURL),
		},
		{
			name:      "URL has an out-of-range port",
			key:       envVarURL,
			value:     "https://forgejo.example:65536",
			wantError: fmt.Sprintf("%s must be an HTTP(S) origin without credentials", envVarURL),
		},
		{
			name:      "owner is blank",
			key:       envVarOwner,
			value:     " \t ",
			wantError: fmt.Sprintf("%s is required", envVarOwner),
		},
		{
			name:      "username is empty",
			key:       envVarUsername,
			value:     "",
			wantError: fmt.Sprintf("%s is required", envVarUsername),
		},
		{
			name:      "password is blank",
			key:       envVarPassword,
			value:     " \t ",
			wantError: fmt.Sprintf("%s is required", envVarPassword),
		},
		{
			name:      "request timeout is invalid",
			key:       envVarRequestTimeoutSeconds,
			value:     "x",
			wantError: fmt.Sprintf("%s is invalid", envVarRequestTimeoutSeconds),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnvironment(t)
			t.Setenv(tt.key, tt.value)

			_, err := NewConfig()
			if err == nil {
				t.Fatalf("NewConfig() did not return an error, want error containing %q", tt.wantError)
			}

			if !strings.Contains(err.Error(), tt.wantError) {
				t.Errorf("NewConfig() error = %q, want error containing %q", err, tt.wantError)
			}
		})
	}
}

func TestIsValidBaseURL_URLIsNil_ReturnFalse(t *testing.T) {
	if isValidBaseURL(nil) {
		t.Error("isValidBaseURL(nil) = true, want false")
	}
}

func TestIsValidBaseURL_URLIsValid_ReturnTrue(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{
			name:  "HTTP",
			value: "http://forgejo.example",
		},
		{
			name:  "HTTPS",
			value: "https://forgejo.example",
		},
		{
			name:  "root path",
			value: "https://forgejo.example/",
		},
		{
			name:  "minimum port",
			value: "https://forgejo.example:1",
		},
		{
			name:  "maximum port",
			value: "https://forgejo.example:65535",
		},
		{
			name:  "IPv6 hostname",
			value: "https://[::1]:8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := url.Parse(tt.value)
			if err != nil {
				t.Fatalf("url.Parse(%q) returned unexpected error: %q", tt.value, err)
			}

			if !isValidBaseURL(parsed) {
				t.Errorf("isValidBaseURL(%q) = false, want true", tt.value)
			}
		})
	}
}

func TestIsValidBaseURL_URLIsInvalid_ReturnFalse(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{
			name:  "hostname is empty",
			value: "https://:8080",
		},
		{
			name:  "scheme is unsupported",
			value: "ftp://forgejo.example",
		},
		{
			name:  "scheme is missing",
			value: "//forgejo.example",
		},
		{
			name:  "credentials are present",
			value: "https://user:password@forgejo.example",
		},
		{
			name:  "path is not root",
			value: "https://forgejo.example/api",
		},
		{
			name:  "query is present",
			value: "https://forgejo.example?owner=platform",
		},
		{
			name:  "empty query delimiter is present",
			value: "https://forgejo.example?",
		},
		{
			name:  "fragment is present",
			value: "https://forgejo.example#section",
		},
		{
			name:  "fragment contains whitespace",
			value: "https://forgejo.example# ",
		},
		{
			name:  "port is zero",
			value: "https://forgejo.example:0",
		},
		{
			name:  "port exceeds maximum",
			value: "https://forgejo.example:65536",
		},
		{
			name:  "port is empty",
			value: "https://forgejo.example:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := url.Parse(tt.value)
			if err != nil {
				t.Fatalf("url.Parse(%q) returned unexpected error: %q", tt.value, err)
			}

			if isValidBaseURL(parsed) {
				t.Errorf("isValidBaseURL(%q) = true, want false", tt.value)
			}
		})
	}
}

func TestRequestTimeout_EnvironmentVariableIsEmpty_ReturnDefaultDuration(t *testing.T) {
	t.Setenv(envVarRequestTimeoutSeconds, stringutils.Empty)

	got, err := requestTimeout()
	if err != nil {
		t.Fatalf("requestTimeout() returned unexpected error: %q", err)
	}

	want := time.Duration(defaultRequestTimeoutSeconds) * time.Second

	if got != want {
		t.Errorf("requestTimeout() = %q, want %q", got, want)
	}
}

func TestRequestTimeout_EnvironmentVariableIsValid_ReturnDuration(t *testing.T) {
	t.Setenv(envVarRequestTimeoutSeconds, "10")

	got, err := requestTimeout()
	if err != nil {
		t.Fatalf("requestTimeout() returned unexpected error: %q", err)
	}

	want := 10 * time.Second

	if got != want {
		t.Errorf("requestTimeout() = %q, want %q", got, want)
	}
}

func TestRequestTimeout_EnvironmentVariableIsInvalid_ReturnError(t *testing.T) {
	t.Setenv(envVarRequestTimeoutSeconds, "abc")

	_, err := requestTimeout()
	if err == nil {
		t.Fatalf("requestTimeout() did not return an error, want error")
	}

	if !strings.Contains(err.Error(), envVarRequestTimeoutSeconds) {
		t.Errorf("requestTimeout() error = %q, want error containing %q", err, envVarRequestTimeoutSeconds)
	}
}

func setValidEnvironment(t *testing.T) {
	t.Helper()

	t.Setenv(envVarURL, "https://forgejo.example")
	t.Setenv(envVarOwner, "platform")
	t.Setenv(envVarUsername, "cleaner")
	t.Setenv(envVarPassword, "secret")
	t.Setenv(envVarRequestTimeoutSeconds, "5")
}
