package cleaner

import (
	"regexp"
	"strings"
	"time"
)

const (
	cacheName = "kaniko-cache"
	cachePath = "/" + cacheName
)

var cacheVersion = regexp.MustCompile(`^[0-9a-f]{64}$`)

type Policy struct {
	retention time.Duration
}

func NewPolicy(retention time.Duration) Policy {
	return Policy{
		retention: retention,
	}
}

// IsCacheVersion reports whether a package name and version use the reserved cache pattern.
func (p Policy) IsCacheVersion(name, version string) bool {
	return (name == cacheName ||
		(len(name) > len(cachePath) && strings.HasSuffix(name, cachePath))) &&
		cacheVersion.MatchString(version)
}

// IsExpired reports whether a validated creation time is more than 30 days old.
func (p Policy) IsExpired(createdAt, now time.Time) bool {
	return createdAt.Before(now.Add(-p.retention))
}
