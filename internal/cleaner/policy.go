package cleaner

import (
	"regexp"
	"strings"
	"time"
)

const retention = 30 * 24 * time.Hour

const cachePath = "/kaniko-cache"

var cacheVersion = regexp.MustCompile(`^[0-9a-f]{64}$`)

// IsCacheVersion reports whether a package name and version use the reserved cache pattern.
func IsCacheVersion(name, version string) bool {
	return len(name) > len(cachePath) &&
		strings.HasSuffix(name, cachePath) &&
		cacheVersion.MatchString(version)
}

// IsExpired reports whether a validated creation time is more than 30 days old.
func IsExpired(createdAt, now time.Time) bool {
	return createdAt.Before(now.Add(-retention))
}
