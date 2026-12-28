package forgejo

import (
	"testing"
	"time"
)

const (
	fakeUsername = "user"
	fakeToken    = "token"
	fakeOwner    = "tenant"
)

func newFakeConfig(t *testing.T, baseURL string) Config {
	t.Helper()

	return Config{
		baseURL:        baseURL,
		username:       fakeUsername,
		password:       fakeToken,
		owner:          fakeOwner,
		requestTimeout: time.Hour,
	}
}
