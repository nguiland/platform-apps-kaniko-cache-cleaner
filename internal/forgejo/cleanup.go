package forgejo

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type packageVersion struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Name      string    `json:"name"`
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
}

// Clean removes old Kaniko cache versions owned by one organization.
func (c *Cleaner) Clean(ctx context.Context, now time.Time) (int, error) {
	owner := c.owner
	if strings.TrimSpace(owner) == "" {
		return 0, fmt.Errorf("Forgejo package owner must not be empty")
	}

	path := fmt.Sprintf("/packages/%s?type=container&q=kaniko-cache&limit=50", escape(owner))
	versions, err := listAll[packageVersion](ctx, c, path)
	if err != nil {
		return 0, fmt.Errorf("Could not list packages for %q: %w", owner, err)
	}

	deleted := 0
	for _, version := range versions {
		removed, err := c.cleanVersion(ctx, owner, version, now)
		if err != nil {
			return deleted, err
		}
		if removed {
			deleted++
		}
	}
	return deleted, nil
}

func (c *Cleaner) Scope() string {
	return c.owner
}

func (c *Cleaner) cleanVersion(ctx context.Context, owner string, version packageVersion, now time.Time) (bool, error) {
	if !c.isContainerCacheVersion(version) {
		return false, nil
	}
	if version.ID <= 0 || version.CreatedAt.IsZero() {
		return false, fmt.Errorf("Cache version %q:%s has no valid ID or creation time", version.Name, version.Version)
	}
	if !c.policy.IsExpired(version.CreatedAt, now) {
		return false, nil
	}
	return c.deleteIfUnchanged(ctx, owner, version, now)
}

func (c *Cleaner) deleteIfUnchanged(ctx context.Context, owner string, version packageVersion, now time.Time) (bool, error) {
	versionPath := fmt.Sprintf("/packages/%s/container/%s/%s", escape(owner), escape(version.Name), escape(version.Version))
	var current packageVersion
	if err := c.get(ctx, versionPath, &current); err != nil {
		if isStatus(err, 404) {
			return false, nil
		}
		return false, fmt.Errorf("Could not inspect cache version %q:%s: %w", version.Name, version.Version, err)
	}
	if !c.isContainerCacheVersion(current) || current.Name != version.Name || current.Version != version.Version || current.ID <= 0 || current.CreatedAt.IsZero() {
		return false, fmt.Errorf("Forgejo returned an invalid cache version for %q:%s", version.Name, version.Version)
	}
	if current.ID != version.ID || !current.CreatedAt.Equal(version.CreatedAt) || !c.policy.IsExpired(current.CreatedAt, now) {
		return false, nil
	}
	if err := c.delete(ctx, versionPath); err != nil {
		if isStatus(err, 404) {
			return false, nil
		}
		return false, fmt.Errorf("Could not delete cache version %q:%s: %w", version.Name, version.Version, err)
	}
	return true, nil
}

func (c *Cleaner) isContainerCacheVersion(version packageVersion) bool {
	return version.Type == versionTypeContainer && c.policy.IsCacheVersion(version.Name, version.Version)
}
