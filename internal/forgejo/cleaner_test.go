package forgejo

import (
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestNew_ConfigAndPolicyAreProvided_ReturnCleaner(t *testing.T) {
	policy := cleaner.NewPolicy(7 * 24 * time.Hour)

	cfg := newFakeConfig(t, "https://forgejo.example/")

	got := New(policy, cfg)

	testutils.AssertNotNil(t, got)
	testutils.AssertEqual(t, got.config, cfg)
	testutils.AssertEqual(t, got.policy, policy)
	testutils.AssertNotNil(t, got.http)
	testutils.AssertEqual(t, got.http.Timeout, cfg.requestTimeout)
}
