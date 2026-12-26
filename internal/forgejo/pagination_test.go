package forgejo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

func TestListAll_NextLinkIsPresent_FetchAllPagesWithAuthentication(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()
		if !ok || username != "user" || password != "token" {
			t.Error("Missing Forgejo credentials")
		}
		switch r.URL.Query().Get("page") {
		case "1":
			w.Header().Set("Link", `</api/v1/packages/platform?page=2>; rel="next"`)
			fmt.Fprint(w, `[{"name":"first"}]`)
		case "2":
			fmt.Fprint(w, `[{"name":"second"}]`)
		default:
			t.Errorf("Unexpected page: %s", r.URL.RawQuery)
			http.Error(w, "unexpected page", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	policy := cleaner.NewPolicy(time.Hour)
	cfg := Config{
		baseURL:        server.URL,
		owner:          "platform",
		username:       "user",
		password:       "token",
		requestTimeout: 5 * time.Second,
	}
	items, err := listAll[packageVersion](context.Background(), New(policy, cfg), "/packages/platform?limit=50")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Name != "first" || items[1].Name != "second" {
		t.Fatalf("Unexpected items: %+v", items)
	}
}

func TestListAll_NextLinkDoesNotAdvance_ReturnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Link", `</api/v1/packages/platform?page=1>; rel="next"`)
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()

	policy := cleaner.NewPolicy(time.Hour)
	cfg := Config{
		baseURL:        server.URL,
		owner:          "platform",
		username:       "user",
		password:       "token",
		requestTimeout: 5 * time.Second,
	}
	_, err := listAll[packageVersion](context.Background(), New(policy, cfg), "/packages/platform")
	if err == nil || !strings.Contains(err.Error(), "after page 1") {
		t.Fatalf("Expected pagination error, got %v", err)
	}
}

func TestListAll_NextLinkHasInvalidPage_ReturnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Link", `</api/v1/packages/platform?page=invalid>; rel="next"`)
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()

	policy := cleaner.NewPolicy(time.Hour)
	cfg := Config{
		baseURL:        server.URL,
		owner:          "platform",
		username:       "user",
		password:       "token",
		requestTimeout: 5 * time.Second,
	}
	_, err := listAll[packageVersion](context.Background(), New(policy, cfg), "/packages/platform")
	if err == nil || !strings.Contains(err.Error(), "Next-page link") {
		t.Fatalf("Expected invalid next-page error, got %v", err)
	}
}
