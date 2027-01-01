package forgejo

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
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
		credentials:    newCredentials(fakeUsername, fakeToken),
		owner:          fakeOwner,
		requestTimeout: time.Hour,
	}
}

func newFakeCleaner(
	t *testing.T,
	retention time.Duration,
	baseURL string,
	owner string,
) *Cleaner {
	t.Helper()

	policy := cleaner.NewPolicy(retention)
	cfg := newFakeConfig(t, baseURL)
	cfg.owner = owner
	return New(policy, cfg, fakeAppendQueryParam)
}

func newFakePackageVersion(
	id int64,
	name string,
	tag string,
	created time.Time,
) packageVersion {
	return packageVersion{
		ID:        id,
		Type:      versionTypeContainer,
		Name:      name,
		Version:   tag,
		CreatedAt: created,
	}
}

func fakeAppendQueryParam(path, name, value string) (string, error) {
	return path, nil
}

func newFakeHeader(totalCount int) http.Header {
	header := http.Header{
		headerNameXTotalCount: {
			strconv.Itoa(totalCount),
		},
	}
	return header
}
