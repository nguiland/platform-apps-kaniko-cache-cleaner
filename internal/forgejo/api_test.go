package forgejo

import (
	"fmt"
	"testing"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
)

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
