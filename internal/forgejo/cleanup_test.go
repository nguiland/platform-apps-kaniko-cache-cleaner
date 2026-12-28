package forgejo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
)

func TestClean_PaginatedVersionsVary_DeleteOnlyUnchangedExpiredCacheVersions(t *testing.T) {
	now := time.Now().UTC()
	old := now.Add(-31 * 24 * time.Hour)
	fresh := now.Add(-29 * 24 * time.Hour)
	version := func(id int64, name, tag string, created time.Time) packageVersion {
		return packageVersion{ID: id, Type: versionTypeContainer, Name: name, Version: tag, CreatedAt: created}
	}
	tag := strings.Repeat("a", 64)
	refreshedTag := strings.Repeat("b", 64)
	cachePath := fmt.Sprintf("apps/service/%s", config.CacheName)
	oldCache := version(1, cachePath, tag, old)
	refreshedCache := version(2, cachePath, refreshedTag, old)
	nonContainer := version(6, cachePath, strings.Repeat("d", 64), old)
	nonContainer.Type = "maven"
	pages := map[string][]packageVersion{
		"1": {
			oldCache,
			version(3, "apps/service", tag, old),
			version(4, cachePath, "latest", old),
			version(5, cachePath, strings.Repeat("c", 64), fresh),
			nonContainer,
		},
		"2": {refreshedCache},
	}
	var deleted []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == packagesPath(fakeOwner) {
			if r.URL.Query().Get("type") != versionTypeContainer || r.URL.Query().Get(queryParameterQ) != config.CacheName {
				t.Errorf("unexpected list query: %s", r.URL.RawQuery)
			}
			w.Header().Set(headerNameXTotalCount, "6")
			if err := json.NewEncoder(w).Encode(pages[r.URL.Query().Get(queryParameterPage)]); err != nil {
				t.Error(err)
			}
			return
		}
		if !strings.Contains(r.URL.EscapedPath(), "apps%2Fservice%2F"+config.CacheName) {
			t.Errorf("package name was not escaped: %s", r.URL.EscapedPath())
		}
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/"+tag):
			_ = json.NewEncoder(w).Encode(oldCache)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/"+refreshedTag):
			refreshedCache.ID = 20
			refreshedCache.CreatedAt = fresh
			_ = json.NewEncoder(w).Encode(refreshedCache)
		case r.Method == http.MethodDelete:
			deleted = append(deleted, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	policy := cleaner.NewPolicy(30 * 24 * time.Hour)
	cfg := newFakeConfig(t, server.URL)
	count, err := New(policy, cfg).Clean(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(deleted) != 1 || !strings.HasSuffix(deleted[0], "/"+tag) {
		t.Fatalf("deleted %d versions: %v", count, deleted)
	}
}

func TestClean_CacheVersionMetadataIsMissing_ReturnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != packagesPath(fakeOwner) {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode([]packageVersion{{
			Type: versionTypeContainer, Name: fmt.Sprintf("app/%s", config.CacheName), Version: strings.Repeat("a", 64),
		}})
	}))
	defer server.Close()

	policy := cleaner.NewPolicy(time.Hour)
	cfg := newFakeConfig(t, server.URL)
	_, err := New(policy, cfg).Clean(context.Background(), time.Now())
	if err == nil || !strings.Contains(err.Error(), "no valid ID or creation time") {
		t.Fatalf("expected metadata error, got %v", err)
	}
}

func TestClean_DeleteIsForbidden_ReturnError(t *testing.T) {
	now := time.Now().UTC()
	item := packageVersion{
		ID: 1, Type: versionTypeContainer, Name: fmt.Sprintf("app/%s", config.CacheName),
		Version: strings.Repeat("a", 64), CreatedAt: now.Add(-31 * 24 * time.Hour),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == packagesPath(fakeOwner):
			_ = json.NewEncoder(w).Encode([]packageVersion{item})
		case r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(item)
		case r.Method == http.MethodDelete:
			http.Error(w, "denied", http.StatusForbidden)
		default:
			http.Error(w, "unexpected request", http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	policy := cleaner.NewPolicy(time.Hour)
	cfg := newFakeConfig(t, server.URL)
	count, err := New(policy, cfg).Clean(context.Background(), now)
	if count != 0 || err == nil || !strings.Contains(err.Error(), fmt.Sprint(http.StatusForbidden)) {
		t.Fatalf("expected deletion error, got count=%d, error=%v", count, err)
	}
}
