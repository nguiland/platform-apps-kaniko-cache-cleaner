package forgejo

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestNewConfig_EnvironmentVariablesAreValid_ReturnConfig(t *testing.T) {
	seconds := 5

	t.Setenv(EnvVarURL, " https://forgejo.example/ ")
	t.Setenv(EnvVarOwner, " platform ")
	t.Setenv(EnvVarUsername, " cleaner ")
	t.Setenv(EnvVarPassword, "  secret  ")
	t.Setenv(EnvVarRequestTimeoutSeconds, strconv.Itoa(5))

	got, err := NewConfig()

	testutils.AssertNoError(t, err)

	want := Config{
		baseURL:        "https://forgejo.example/",
		owner:          "platform",
		credentials:    newCredentials("cleaner", "  secret  "),
		requestTimeout: time.Duration(seconds) * time.Second,
	}

	testutils.AssertEqual(t, got, want)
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
			key:       EnvVarURL,
			value:     "",
			wantError: fmt.Sprintf("%s is required", EnvVarURL),
		},
		{
			name:      "URL has invalid port syntax",
			key:       EnvVarURL,
			value:     "https://forgejo.example:abc",
			wantError: fmt.Sprintf("%s must be an HTTP(S) origin without credentials", EnvVarURL),
		},
		{
			name:      "URL has an out-of-range port",
			key:       EnvVarURL,
			value:     "https://forgejo.example:65536",
			wantError: fmt.Sprintf("%s must be an HTTP(S) origin without credentials", EnvVarURL),
		},
		{
			name:      "owner is blank",
			key:       EnvVarOwner,
			value:     " \t ",
			wantError: fmt.Sprintf("%s is required", EnvVarOwner),
		},
		{
			name:      "username is empty",
			key:       EnvVarUsername,
			value:     "",
			wantError: fmt.Sprintf("%s is required", EnvVarUsername),
		},
		{
			name:      "password is blank",
			key:       EnvVarPassword,
			value:     " \t ",
			wantError: fmt.Sprintf("%s is required", EnvVarPassword),
		},
		{
			name:      "request timeout is invalid",
			key:       EnvVarRequestTimeoutSeconds,
			value:     "x",
			wantError: fmt.Sprintf("%s is invalid", EnvVarRequestTimeoutSeconds),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnvironment(t)
			t.Setenv(tt.key, tt.value)

			_, err := NewConfig()

			testutils.AssertError(t, err)
			testutils.AssertContains(t, err.Error(), tt.wantError)
		})
	}
}

func TestRequestTimeout_EnvironmentVariableIsEmpty_ReturnDefaultDuration(t *testing.T) {
	t.Setenv(EnvVarRequestTimeoutSeconds, stringutils.Empty)

	got, err := requestTimeout()

	testutils.AssertNoError(t, err)

	want := time.Duration(DefaultRequestTimeoutSeconds) * time.Second

	testutils.AssertEqual(t, got, want)
}

func TestRequestTimeout_EnvironmentVariableIsValid_ReturnDuration(t *testing.T) {
	t.Setenv(EnvVarRequestTimeoutSeconds, "10")

	got, err := requestTimeout()

	testutils.AssertNoError(t, err)

	want := 10 * time.Second

	testutils.AssertEqual(t, got, want)
}

func TestRequestTimeout_EnvironmentVariableIsInvalid_ReturnError(t *testing.T) {
	t.Setenv(EnvVarRequestTimeoutSeconds, "abc")

	_, err := requestTimeout()

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), EnvVarRequestTimeoutSeconds)
}

func setValidEnvironment(t *testing.T) {
	t.Helper()

	t.Setenv(EnvVarURL, "https://forgejo.example")
	t.Setenv(EnvVarOwner, fakeOwner)
	t.Setenv(EnvVarUsername, fakeUsername)
	t.Setenv(EnvVarPassword, fakeToken)
	t.Setenv(EnvVarRequestTimeoutSeconds, "5")
}
