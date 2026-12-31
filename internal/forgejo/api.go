package forgejo

import (
	"fmt"
	"strings"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils"
)

func resourcePath(path string) string {
	return apiBasePath + "/" + strings.TrimLeft(path, "/")
}

func packagesPath(owner string) string {
	return resourcePath(pathSegmentPackages) + "/" + urlutils.Escape(owner)
}

func containerPackagesPath(owner string) string {
	packagesPath := packagesPath(owner)
	return fmt.Sprintf(
		"%s?%s=%s&%s=%s&%s=%d",
		packagesPath,
		queryParameterType,
		versionTypeContainer,
		queryParameterQ,
		config.CacheName,
		queryParameterLimit,
		pageSize,
	)
}

func containerPackageVersionPath(owner string, version packageVersion) string {
	packagesPath := packagesPath(owner)
	return fmt.Sprintf(
		"%s/%s/%s/%s",
		packagesPath,
		versionTypeContainer,
		urlutils.Escape(version.Name),
		urlutils.Escape(version.Version),
	)
}
