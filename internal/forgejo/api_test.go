package forgejo

import (
	"fmt"
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
)

func TestPackagesPath_OwnerContainsSpecialCharacters_ReturnEscapedPath(t *testing.T) {
	got := packagesPath("tenant name")

	want := fmt.Sprintf(
		"%s/%s/%s",
		apiBasePath,
		pathSegmentPackages,
		"tenant%20name",
	)

	if got != want {
		t.Errorf("packagesPath() = %q, want %q", got, want)
	}
}

func TestContainerPackagesPath_OwnerContainsSpecialCharacters_ReturnEscapedPath(t *testing.T) {
	got := containerPackagesPath("tenant name")

	want := fmt.Sprintf(
		"%s/%s/%s?%s=%s&%s=%s&%s=%d",
		apiBasePath,
		pathSegmentPackages,
		"tenant%20name",
		queryParameterType,
		versionTypeContainer,
		queryParameterQ,
		config.CacheName,
		queryParameterLimit,
		pageSize,
	)

	if got != want {
		t.Errorf("containerPackagesPath() = %q, want %q", got, want)
	}
}

func TestContainerPackageVersionPath_OwnerAndVersionContainSpecialCharacters_ReturnEscapedPath(t *testing.T) {
	version := newFakePackageVersion(1, "apps/service", "some tag", time.Now().UTC())

	got := containerPackageVersionPath("tenant name", version)

	want := fmt.Sprintf(
		"%s/%s/%s/%s/%s/%s",
		apiBasePath,
		pathSegmentPackages,
		"tenant%20name",
		versionTypeContainer,
		"apps%2Fservice",
		"some%20tag",
	)

	if got != want {
		t.Errorf("containerPackageVersionPath() = %q, want %q", got, want)
	}
}
