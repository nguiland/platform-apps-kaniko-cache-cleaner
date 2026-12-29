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
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
)

func TestClean_OwnerIsBlank_ReturnError(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, stringutils.Empty)

	_, err := cleaner.Clean(context.Background(), time.Now().UTC())

	if err == nil {
		t.Fatal("Clean() returned no error, want error")
	}

	if got := err.Error(); got != errorMessagePackageOwnerBlank {
		t.Errorf("Clean() returned unexpected error %v, want %s", err, errorMessagePackageOwnerBlank)
	}

	if got := requests.Load(); got != 0 {
		t.Fatalf("unexpected request count: got %d, want 0", got)
	}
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

	if err == nil {
		t.Fatal("Clean() returned no error, want error")
	}

	wantErr := fmt.Sprintf(messageFormatCouldNotListOwnerPackages, fakeOwner)

	if got := err.Error(); !strings.Contains(got, wantErr) {
		t.Errorf("Clean() returned unexpected error %v, want error containing %q", err, wantErr)
	}

	if got := requests.Load(); got != 1 {
		t.Errorf("unexpected request count: got %d, want 1", got)
	}
}

func TestClean_ExpiredAndUnexpiredVersionsExist_DeleteOnlyExpiredVersions(t *testing.T) {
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

	pagesByNumber := map[string][]packageVersion{
		"1": page1,
		"2": page2,
	}

	var deletedPaths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		encoder := json.NewEncoder(w)
		if r.URL.Path == packagesPath(fakeOwner) {
			w.Header().Set(headerNameXTotalCount, strconv.Itoa(versionCount))
			query := r.URL.Query()
			if err := encoder.Encode(pagesByNumber[query.Get(queryParameterPage)]); err != nil {
				t.Error(err)
			}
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
	if err != nil {
		t.Fatal(err)
	}

	if count != 2 || count != len(deletedPaths) {
		t.Fatalf("expected %d versions to be deleted, got %d: %v", count, len(deletedPaths), deletedPaths)
	}

	wantDeletedSuffixes := []string{
		"/" + twoDaysBeforeCutoffTag,
		"/" + oneDayBeforeCutoffTag,
	}
	for _, suffix := range wantDeletedSuffixes {
		found := slices.ContainsFunc(deletedPaths, func(path string) bool {
			return strings.HasSuffix(path, suffix)
		})
		if !found {
			t.Errorf("expected %s to be deleted, but it wasn't", suffix)
		}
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

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionID, version.Name, version.Version)) {
		t.Errorf("expected invalid ID error, got %v", err)
	}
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

	deleted, _ := cleaner.cleanVersion(context.Background(), fakeOwner, version, now)

	if deleted {
		t.Errorf("cleanVersion() = %t, want %t", deleted, false)
	}
}

func TestCleanVersion_IDIsInvalid_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(-1, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(version)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.cleanVersion(context.Background(), fakeOwner, version, now)

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionID, version.Name, version.Version)) {
		t.Fatalf("expected invalid ID error, got %v", err)
	}
	if deleted {
		t.Errorf("cleanVersion() = %t, want %t", deleted, false)
	}
}

func TestCleanVersion_CreationTimeIsInvalid_ReturnError(t *testing.T) {
	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), time.Time{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(version)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.cleanVersion(context.Background(), fakeOwner, version, time.Now().UTC())

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionCreationTime, version.Name, version.Version)) {
		t.Fatalf("expected invalid creation time error, got %v", err)
	}
	if deleted {
		t.Errorf("cleanVersion() = %t, want %t", deleted, false)
	}
}

func TestCleanVersion_VersionIsNotExpired_ReturnFalse(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(version)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.cleanVersion(context.Background(), fakeOwner, version, now)

	if err != nil {
		t.Fatalf("cleanVersion() returned unexpected error: %v", err)
	}
	if deleted {
		t.Errorf("cleanVersion() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.cleanVersion(context.Background(), fakeOwner, version, now)

	if err != nil {
		t.Fatalf("cleanVersion() returned unexpected error: %v", err)
	}
	if !deleted {
		t.Errorf("cleanVersion() = %t, want %t", deleted, true)
	}
}

func TestDeleteIfUnchanged_VersionIsNotFound_ReturnFalse(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "version not found", http.StatusNotFound)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err != nil {
		t.Fatalf("deleteIfUnchanged() returned unexpected error: %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
}

func TestDeleteIfUnchanged_RegistryReturnsError_ReturnError(t *testing.T) {
	now := time.Now().UTC()

	version := newFakePackageVersion(1, config.CacheName, strings.Repeat("a", 64), now)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatCouldNotInspectCacheVersion, version.Name, version.Version)) {
		t.Errorf("expected cache version error, got %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionID, current.Name, current.Version)) {
		t.Fatalf("expected invalid ID error, got %v", err)
	}
	if deleted {
		t.Errorf("cleanVersion() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatInvalidCacheVersionCreationTime, current.Name, current.Version)) {
		t.Fatalf("expected invalid creation time error, got %v", err)
	}
	if deleted {
		t.Errorf("cleanVersion() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatRegistryReturnedInvalidCacheVersion, current.Name, current.Version)) {
		t.Fatalf("expected invalid cache version error, got %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatRegistryReturnedVersionWithMismatchingName, version.Name, version.Version)) {
		t.Fatalf("expected cache version name mismatch error, got %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatRegistryReturnedVersionWithMismatchingTag, version.Name, version.Version)) {
		t.Fatalf("expected cache version tag mismatch error, got %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err != nil {
		t.Fatalf("deleteIfUnchanged() returned unexpected error: %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err != nil {
		t.Fatalf("deleteIfUnchanged() returned unexpected error: %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err != nil {
		t.Fatalf("deleteIfUnchanged() returned unexpected error: %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err != nil {
		t.Fatalf("deleteIfUnchanged() returned unexpected error: %v", err)
	}
	if !deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, true)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err != nil {
		t.Fatalf("deleteIfUnchanged() returned unexpected error: %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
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

	deleted, err := cleaner.deleteIfUnchanged(context.Background(), fakeOwner, version, now)

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatCouldNotDeleteVersion, version.Name, version.Version)) {
		t.Fatalf("expected version delete error, got %v", err)
	}
	if deleted {
		t.Errorf("deleteIfUnchanged() = %t, want %t", deleted, false)
	}
}
