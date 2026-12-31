package urlutils

import (
	"net/url"
	"testing"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestEscape_ValueContainsReservedCharacters_EscapeValue(t *testing.T) {
	const value = "tenant name"

	got := Escape(value)

	want := "tenant%20name"

	testutils.AssertEqual(t, got, want)
}

func TestIsValidBaseURL_URLIsNil_ReturnFalse(t *testing.T) {
	testutils.AssertFalse(t, IsValidBaseURL(nil))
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

			testutils.AssertNoError(t, err)
			testutils.AssertTrue(t, IsValidBaseURL(parsed))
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

			testutils.AssertNoError(t, err)
			testutils.AssertFalse(t, IsValidBaseURL(parsed))
		})
	}
}
