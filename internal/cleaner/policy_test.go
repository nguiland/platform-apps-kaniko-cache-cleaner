package cleaner

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
)

func TestIsCacheVersion_NameAndVersionVary_MatchOnlyReservedPattern(t *testing.T) {
	imagePackage := "apps/service"
	serviceCachePath := fmt.Sprintf("%s/%s", imagePackage, config.CacheName)
	tests := []struct {
		name        string
		packageName string
		version     string
		want        bool
	}{
		{"valid image cache", serviceCachePath, strings.Repeat("a", 64), true},
		{"valid owner cache", config.CacheName, strings.Repeat("a", 64), true},
		{"missing image", config.CachePath, strings.Repeat("a", 64), false},
		{"image package", imagePackage, strings.Repeat("a", 64), false},
		{"wrong suffix", fmt.Sprintf("%s/%s-extra", imagePackage, config.CacheName), strings.Repeat("a", 64), false},
		{"short tag", serviceCachePath, strings.Repeat("a", 63), false},
		{"uppercase tag", serviceCachePath, strings.Repeat("A", 64), false},
		{"nonhex tag", serviceCachePath, strings.Repeat("g", 64), false},
	}
	policy := NewPolicy(time.Hour)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := policy.IsCacheVersion(tt.packageName, tt.version); got != tt.want {
				t.Fatalf("IsCacheVersion(%s, %s) = %t, want %t", tt.packageName, tt.version, got, tt.want)
			}
		})
	}
}

func TestIsExpired_CreationTimeIsGiven_ReturnExpirationStatus(t *testing.T) {
	now := time.Now().UTC()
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
