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
)

func TestClean_PaginatedVersionsVary_DeleteOnlyUnchangedExpiredCacheVersions(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	old := now.Add(-31 * 24 * time.Hour)
	fresh := now.Add(-29 * 24 * time.Hour)
	version := func(id int64, name, tag string, created time.Time) packageVersion {
		return packageVersion{ID: id, Type: "container", Name: name, Version: tag, CreatedAt: created}
	}
	tag := strings.Repeat("a", 64)
	refreshedTag := strings.Repeat("b", 64)
	oldCache := version(1, "apps/service/kaniko-cache", tag, old)
	refreshedCache := version(2, "apps/service/kaniko-cache", refreshedTag, old)
	nonContainer := version(6, "apps/service/kaniko-cache", strings.Repeat("d", 64), old)
	nonContainer.Type = "maven"
	pages := map[string][]packageVersion{
		"1": {
			oldCache,
			version(3, "apps/service", tag, old),
			version(4, "apps/service/kaniko-cache", "latest", old),
			version(5, "apps/service/kaniko-cache", strings.Repeat("c", 64), fresh),
			nonContainer,
		},
		"2": {refreshedCache},
	}
	var deleted []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/packages/platform" {
			if r.URL.Query().Get("type") != "container" || r.URL.Query().Get("q") != "kaniko-cache" {
				t.Errorf("Unexpected list query: %s", r.URL.RawQuery)
			}
			w.Header().Set("X-Total-Count", "6")
			if err := json.NewEncoder(w).Encode(pages[r.URL.Query().Get("page")]); err != nil {
				t.Error(err)
			}
			return
		}
		if !strings.Contains(r.URL.EscapedPath(), "apps%2Fservice%2Fkaniko-cache") {
			t.Errorf("Package name was not escaped: %s", r.URL.EscapedPath())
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
			t.Errorf("Unexpected request: %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	policy := cleaner.NewPolicy(30 * 24 * time.Hour)
	cfg := Config{
		baseURL:  server.URL,
		username: "user",
		password: "token",
		owner:    "platform",
	}
	count, err := New(policy, cfg).Clean(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(deleted) != 1 || !strings.HasSuffix(deleted[0], "/"+tag) {
		t.Fatalf("Deleted %d versions: %v", count, deleted)
	}
}

func TestClean_CacheVersionMetadataIsMissing_ReturnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/packages/platform" {
			t.Errorf("Unexpected request: %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode([]packageVersion{{
			Type: "container", Name: "app/kaniko-cache", Version: strings.Repeat("a", 64),
		}})
	}))
	defer server.Close()

	policy := cleaner.NewPolicy(time.Hour)
	cfg := Config{
		baseURL:  server.URL,
		username: "user",
		password: "token",
		owner:    "platform",
	}
	_, err := New(policy, cfg).Clean(context.Background(), time.Now())
	if err == nil || !strings.Contains(err.Error(), "no valid ID or creation time") {
		t.Fatalf("Expected metadata error, got %v", err)
	}
}

func TestClean_DeleteIsForbidden_ReturnError(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	item := packageVersion{
		ID: 1, Type: "container", Name: "app/kaniko-cache",
		Version: strings.Repeat("a", 64), CreatedAt: now.Add(-31 * 24 * time.Hour),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/packages/platform":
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
	cfg := Config{
		baseURL:  server.URL,
		username: "user",
		password: "token",
		owner:    "platform",
	}
	count, err := New(policy, cfg).Clean(context.Background(), now)
	if count != 0 || err == nil || !strings.Contains(err.Error(), fmt.Sprint(http.StatusForbidden)) {
		t.Fatalf("Expected deletion error, got count=%d, error=%v", count, err)
	}
}
