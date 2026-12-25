package cleaner

import (
	"strings"
	"testing"
	"time"
)

func TestIsCacheVersion_NameAndVersionVary_MatchOnlyReservedPattern(t *testing.T) {
	tests := []struct {
		name        string
		packageName string
		version     string
		want        bool
	}{
		{"valid cache", "apps/service/kaniko-cache", strings.Repeat("a", 64), true},
		{"missing image", "/kaniko-cache", strings.Repeat("a", 64), false},
		{"image package", "apps/service", strings.Repeat("a", 64), false},
		{"wrong suffix", "apps/service/kaniko-cache-extra", strings.Repeat("a", 64), false},
		{"short tag", "apps/service/kaniko-cache", strings.Repeat("a", 63), false},
		{"uppercase tag", "apps/service/kaniko-cache", strings.Repeat("A", 64), false},
		{"nonhex tag", "apps/service/kaniko-cache", strings.Repeat("g", 64), false},
	}
	policy := NewPolicy(time.Hour)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := policy.IsCacheVersion(tt.packageName, tt.version); got != tt.want {
				t.Fatalf("IsCacheVersion(%q, %q) = %t, want %t", tt.packageName, tt.version, got, tt.want)
			}
		})
	}
}

func TestIsExpired_CreationTimeIsAtRetentionBoundary_ExpireOnlyOlderVersions(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	retention := 30 * 24 * time.Hour
	cutoff := now.Add(-retention)
	policy := NewPolicy(retention)
	for _, tt := range []struct {
		name      string
		createdAt time.Time
		want      bool
	}{
		{"older", cutoff.Add(-time.Nanosecond), true},
		{"exact boundary", cutoff, false},
		{"newer", cutoff.Add(time.Nanosecond), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := policy.IsExpired(tt.createdAt, now); got != tt.want {
				t.Fatalf("IsExpired(%s, %s) = %t, want %t", tt.createdAt, now, got, tt.want)
			}
		})
	}
}
