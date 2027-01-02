package forgejo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/pagination"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestNew_InputsAreProvided_ReturnCleaner(t *testing.T) {
	policy := cleaner.NewPolicy(7 * 24 * time.Hour)

	cfg := newFakeConfig(t, "https://forgejo.example/")

	got := New(policy, cfg, fakeAppendQueryParam)

	testutils.AssertNotNil(t, got)
	testutils.AssertEqual(t, got.config, cfg)
	testutils.AssertEqual(t, got.policy, policy)
	testutils.AssertNotNil(t, got.client.http)
	testutils.AssertEqual(t, got.client.http.Timeout, cfg.requestTimeout)
}

func TestClean_OwnerIsBlank_ReturnError(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, stringutils.Empty)

	_, err := cleaner.Clean(context.Background(), time.Now().UTC())

	testutils.AssertError(t, err)
	testutils.AssertEqual(t, err.Error(), messagePackageOwnerMustNotBeEmpty)
	testutils.AssertEqual(t, requests.Load(), 0)
}

func TestClean_RegistryReturnsError_ReturnError(t *testing.T) {
	var requests atomic.Int32

	const errorMessage = "internal server error"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		http.Error(w, errorMessage, http.StatusInternalServerError)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	_, err := cleaner.Clean(context.Background(), time.Now().UTC())

	testutils.AssertError(t, err)

	wantErr := fmt.Sprintf(messageFormatCouldNotListOwnerPackages, fakeOwner)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), wantErr)
	testutils.AssertEqual(t, requests.Load(), 1)
}

func TestClean_ExpiredAndUnexpiredVersionsExist_DeleteOnlyExpiredVersions(t *testing.T) {
	var requests atomic.Int32

	var retentionDays time.Duration = 7

	now := time.Now().UTC()
	twoDaysBeforeCutoff := now.Add(-(retentionDays + 2) * 24 * time.Hour)
	oneDayBeforeCutoff := now.Add(-(retentionDays + 1) * 24 * time.Hour)
	oneDayAfterCutoff := now.Add(-(retentionDays - 1) * 24 * time.Hour)

	twoDaysBeforeCutoffTag := strings.Repeat("a", 64)
	oneDayBeforeCutoffTag := strings.Repeat("b", 64)

	cachePath := fmt.Sprintf("apps/service/%s", config.CacheName)

	twoDaysBeforeCutoffVersion := newFakePackageVersion(1, cachePath, twoDaysBeforeCutoffTag, twoDaysBeforeCutoff)
	oneDayBeforeCutoffVersion := newFakePackageVersion(2, cachePath, oneDayBeforeCutoffTag, oneDayBeforeCutoff)

	page1 := []packageVersion{
		twoDaysBeforeCutoffVersion,
		newFakePackageVersion(3, cachePath, strings.Repeat("d", 64), oneDayAfterCutoff),
	}
	page2 := []packageVersion{oneDayBeforeCutoffVersion}

	versionCount := len(page1) + len(page2)

	pagesByNumber := map[int32][]packageVersion{
		1: page1,
		2: page2,
	}

	var deletedPaths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		encoder := json.NewEncoder(w)
		if r.URL.Path == packagesPath(fakeOwner) {
			w.Header().Set(pagination.DefaultTotalCountHeaderName, strconv.Itoa(versionCount))
			err := encoder.Encode(pagesByNumber[requests.Load()])

			testutils.AssertNoError(t, err)

			return
		}
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/"+oneDayBeforeCutoffTag):
			_ = encoder.Encode(oneDayBeforeCutoffVersion)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/"+twoDaysBeforeCutoffTag):
			_ = encoder.Encode(twoDaysBeforeCutoffVersion)
		case r.Method == http.MethodDelete:
			deletedPaths = append(deletedPaths, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, retentionDays*24*time.Hour, server.URL, fakeOwner)

	count, err := cleaner.Clean(context.Background(), now)

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, count, 2)
	testutils.AssertEqual(t, count, len(deletedPaths))

	tests := []struct {
		name   string
		suffix string
	}{
		{
			name:   "version was created two days before cutoff",
			suffix: "/" + twoDaysBeforeCutoffTag,
		},
		{
			name:   "version was created one day before cutoff",
			suffix: "/" + oneDayBeforeCutoffTag,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := slices.ContainsFunc(deletedPaths, func(path string) bool {
				return strings.HasSuffix(path, tt.suffix)
			})

			testutils.AssertTrue(t, found)
		})
	}
}

func TestClean_VersionIDIsInvalid_ReturnError(t *testing.T) {
	version := packageVersion{
		Type:    versionTypeContainer,
		Name:    fmt.Sprintf("%s/%s", fakeOwner, config.CacheName),
		Version: strings.Repeat("a", 64),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]packageVersion{version})
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	_, err := cleaner.Clean(context.Background(), time.Now().UTC())

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionID, version))
}

func TestCleanVersion_VersionTypeIsNotContainer_ReturnFalse(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CachePath, "latest", now)
	version.Type = "maven"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(version)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, _ := cleaner.cleanVersion(context.Background(), version, now)

	testutils.AssertFalse(t, deleted)
}

func TestCleanVersion_IDIsInvalid_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(-1, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(version)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.cleanVersion(context.Background(), version, now)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionID, version))
	testutils.AssertFalse(t, deleted)
}

func TestCleanVersion_CreationTimeIsInvalid_ReturnError(t *testing.T) {
	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), time.Time{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(version)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.cleanVersion(context.Background(), version, time.Now().UTC())

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionCreationTime, version))
	testutils.AssertFalse(t, deleted)
}

func TestCleanVersion_VersionIsNotExpired_ReturnFalse(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(version)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.cleanVersion(context.Background(), version, now)

	testutils.AssertNoError(t, err)
	testutils.AssertFalse(t, deleted)
}

func TestCleanVersion_VersionIsExpired_ReturnTrue(t *testing.T) {
	now := time.Now().UTC()

	createdAt := now.Add(-2 * time.Hour)

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), createdAt)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(version)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.cleanVersion(context.Background(), version, now)

	testutils.AssertNoError(t, err)
	testutils.AssertTrue(t, deleted)
}

func TestDeleteIfUnchanged_VersionIsNotFound_ReturnFalse(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "version not found", http.StatusNotFound)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertNoError(t, err)
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_RegistryReturnsError_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatCouldNotInspectCacheVersion, version))
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_CurrentVersionIDIsInvalid_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	current := newFakePackageVersion(-1, config.CacheName, strings.Repeat("b", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(current)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionID, current))
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_CurrentVersionCreationTimeIsInvalid_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	current := newFakePackageVersion(1, config.CacheName, strings.Repeat("b", 64), time.Time{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(current)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionCreationTime, current))
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_CureentVersionTypeIsNotContainer_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, "latest", now)

	current := newFakePackageVersion(1, config.CacheName, strings.Repeat("b", 64), now)
	current.Type = "maven"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(current)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatRegistryReturnedInvalidCacheVersion, current))
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_VersionNamesMismatch_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	current := newFakePackageVersion(1, fakeOwner+"/"+config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(current)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatRegistryReturnedVersionWithMismatchingName, version))
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_VersionTagsMismatch_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	current := newFakePackageVersion(1, config.CacheName, strings.Repeat("b", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(current)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatRegistryReturnedVersionWithMismatchingTag, version))
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_RegistryReturnsVersionWithDifferentID_ReturnFalse(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	current := newFakePackageVersion(2, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(current)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertNoError(t, err)
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_RegistryReturnsVersionWithDifferentCreationDate_ReturnFalse(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now.Add(-time.Hour))

	current := newFakePackageVersion(2, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(current)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertNoError(t, err)
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_VersionHasNotExpired_ReturnFalse(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	current := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(current)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertNoError(t, err)
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_VersionHasExpired_ReturnTrue(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now.Add(-7*time.Hour))

	current := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now.Add(-7*time.Hour))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(current)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertNoError(t, err)
	testutils.AssertTrue(t, deleted)
}

func TestDeleteIfUnchanged_VersionWasAlreadyDeleted_ReturnFalse(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now.Add(-7*time.Hour))

	current := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now.Add(-7*time.Hour))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			http.Error(w, "version not found", http.StatusNotFound)
		} else {
			json.NewEncoder(w).Encode(current)
		}
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertNoError(t, err)
	testutils.AssertFalse(t, deleted)
}

func TestDeleteIfUnchanged_VersionCouldNotBeDeleted_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now.Add(-7*time.Hour))

	current := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now.Add(-7*time.Hour))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		} else {
			json.NewEncoder(w).Encode(current)
		}
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), version, now)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatCouldNotDeleteVersion, version))
	testutils.AssertFalse(t, deleted)
}
