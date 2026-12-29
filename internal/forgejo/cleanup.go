package forgejo

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/errorutils"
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
		return 0, fmt.Errorf("package owner must not be empty")
	}
	path := containerPackagesPath(owner)
	versions, err := listAll[packageVersion](ctx, c, path)
	if err != nil {
		return 0, errorutils.Wrap(fmt.Sprintf(messageFormatCouldNotListOwnerPackages, owner), err)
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
	if version.ID <= 0 {
		return false, fmt.Errorf(messageFormatInvalidCacheVersionID, version.Name, version.Version)
	}
	if version.CreatedAt.IsZero() {
		return false, fmt.Errorf(messageFormatInvalidCacheVersionCreationTime, version.Name, version.Version)
	}
	if !c.policy.IsExpired(version.CreatedAt, now) {
		return false, nil
	}
	return c.deleteIfUnchanged(ctx, owner, version, now)
}

func (c *Cleaner) deleteIfUnchanged(ctx context.Context, owner string, version packageVersion, now time.Time) (bool, error) {
	versionPath := containerPackageVersionPath(owner, version)
	var current packageVersion
	if err := c.get(ctx, versionPath, &current); err != nil {
		if isStatus(err, 404) {
			return false, nil
		}
		return false, errorutils.Wrap(fmt.Sprintf(messageFormatCouldNotInspectCacheVersion, version.Name, version.Version), err)
	}
	if current.ID <= 0 {
		return false, fmt.Errorf(messageFormatInvalidCacheVersionID, current.Name, current.Version)
	}
	if current.CreatedAt.IsZero() {
		return false, fmt.Errorf(messageFormatInvalidCacheVersionCreationTime, current.Name, current.Version)
	}
	if !c.isContainerCacheVersion(current) {
		return false, fmt.Errorf(messageFormatRegistryReturnedInvalidCacheVersion, current.Name, current.Version)
	}
	if current.Name != version.Name {
		return false, fmt.Errorf(messageFormatRegistryReturnedVersionWithMismatchingName, version.Name, version.Version)
	}
	if current.Version != version.Version {
		return false, fmt.Errorf(messageFormatRegistryReturnedVersionWithMismatchingTag, version.Name, version.Version)
	}
	if current.ID != version.ID || !current.CreatedAt.Equal(version.CreatedAt) || !c.policy.IsExpired(current.CreatedAt, now) {
		return false, nil
	}
	if err := c.delete(ctx, versionPath); err != nil {
		if isStatus(err, 404) {
			return false, nil
		}
		return false, errorutils.Wrap(fmt.Sprintf(messageFormatCouldNotDeleteVersion, version.Name, version.Version), err)
	}
	return true, nil
}

func (c *Cleaner) isContainerCacheVersion(version packageVersion) bool {
	return version.Type == versionTypeContainer && c.policy.IsCacheVersion(version.Name, version.Version)
}
