package forgejo

import (
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestNew_InputsAreProvided_ReturnCleaner(t *testing.T) {
	policy := cleaner.NewPolicy(7 * 24 * time.Hour)

	cfg := newFakeConfig(t, "https://forgejo.example/")

	got := New(policy, cfg, fakeAppendQueryParam)

	testutils.AssertNotNil(t, got)
	testutils.AssertEqual(t, got.config, cfg)
	testutils.AssertEqual(t, got.policy, policy)
	testutils.AssertNotNil(t, got.client.http)
	testutils.AssertEqual(t, got.client.http.Timeout, cfg.requestTimeout)
}
