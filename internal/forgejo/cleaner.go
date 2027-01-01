package forgejo

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/errorutils"
	httperrors "github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/errorutils/http"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/request"
	queryutils "github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils/query"
)

type Cleaner struct {
	config Config
	policy cleaner.Policy
	client *client
}

var _ cleaner.Cleaner = (*Cleaner)(nil)

func New(
	policy cleaner.Policy,
	cfg Config,
	queryParamAppender queryutils.ParamAppender,
) *Cleaner {
	return &Cleaner{
		config: cfg,
		policy: policy,
		client: newClient(
			cfg.baseURL,
			cfg.credentials,
			&http.Client{Timeout: cfg.requestTimeout},
			queryParamAppender,
		),
	}
}

// Clean removes old Kaniko cache versions owned by one organization.
func (c *Cleaner) Clean(ctx context.Context, now time.Time) (int, error) {
	owner := c.config.owner
	if strings.TrimSpace(owner) == "" {
		return 0, fmt.Errorf(messagePackageOwnerMustNotBeEmpty)
	}
	path := containerPackagesPath(owner)
	pageReq := (&request.Page{}).WithCtx(ctx).WithPath(path)
	versions, err := c.client.list[*request.Page, packageVersion](pageReq)
	if err != nil {
		return 0, errorutils.Wrap(fmt.Sprintf(messageFormatCouldNotListOwnerPackages, owner), err)
	}

	deleted := 0
	for _, version := range versions {
		removed, err := c.cleanVersion(ctx, version, now)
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
	return c.config.owner
}

func (c *Cleaner) cleanVersion(ctx context.Context, version packageVersion, now time.Time) (bool, error) {
	if !c.isContainerCacheVersion(version) {
		return false, nil
	}
	if version.ID <= 0 {
		return false, fmt.Errorf(messageFormatInvalidCacheVersionID, version)
	}
	if version.CreatedAt.IsZero() {
		return false, fmt.Errorf(messageFormatInvalidCacheVersionCreationTime, version)
	}
	if !c.policy.IsExpired(version.CreatedAt, now) {
		return false, nil
	}
	return c.deleteIfUnchanged(ctx, version, now)
}

func (c *Cleaner) deleteIfUnchanged(ctx context.Context, version packageVersion, now time.Time) (bool, error) {
	versionPath := containerPackageVersionPath(c.config.owner, version)
	var current packageVersion
	pageRequest := (&request.Page{}).WithCtx(ctx).WithPath(versionPath).WithResult(&current)
	if err := c.client.get(pageRequest); err != nil {
		if httperrors.IsStatus(err, 404) {
			return false, nil
		}
		return false, errorutils.Wrap(fmt.Sprintf(messageFormatCouldNotInspectCacheVersion, version), err)
	}
	if current.ID <= 0 {
		return false, fmt.Errorf(messageFormatInvalidCacheVersionID, current)
	}
	if current.CreatedAt.IsZero() {
		return false, fmt.Errorf(messageFormatInvalidCacheVersionCreationTime, current)
	}
	if !c.isContainerCacheVersion(current) {
		return false, fmt.Errorf(messageFormatRegistryReturnedInvalidCacheVersion, current)
	}
	if current.Name != version.Name {
		return false, fmt.Errorf(messageFormatRegistryReturnedVersionWithMismatchingName, version)
	}
	if current.Version != version.Version {
		return false, fmt.Errorf(messageFormatRegistryReturnedVersionWithMismatchingTag, version)
	}
	if current.ID != version.ID || !current.CreatedAt.Equal(version.CreatedAt) || !c.policy.IsExpired(current.CreatedAt, now) {
		return false, nil
	}
	if err := c.client.delete(pageRequest); err != nil {
		if httperrors.IsStatus(err, 404) {
			return false, nil
		}
		return false, errorutils.Wrap(fmt.Sprintf(messageFormatCouldNotDeleteVersion, version), err)
	}
	return true, nil
}

func (c *Cleaner) isContainerCacheVersion(version packageVersion) bool {
	return version.Type == versionTypeContainer && c.policy.IsCacheVersion(version.Name, version.Version)
}
