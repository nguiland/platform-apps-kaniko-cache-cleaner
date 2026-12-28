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
		if !ok || username != fakeUsername || password != fakeToken {
			t.Error("missing Forgejo credentials")
		}
		switch r.URL.Query().Get(queryParameterPage) {
		case "1":
			w.Header().Set(headerNameLink, fakeNextLinkRelation(t, "2"))
			fmt.Fprint(w, `[{"name":"first"}]`)
		case "2":
			fmt.Fprint(w, `[{"name":"second"}]`)
		default:
			t.Errorf("unexpected page: %s", r.URL.RawQuery)
			http.Error(w, "unexpected page", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	items, err := fakeListAll(t, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Name != "first" || items[1].Name != "second" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

func TestListAll_NextLinkDoesNotAdvance_ReturnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerNameLink, fakeNextLinkRelation(t, "1"))
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()

	_, err := fakeListAll(t, server.URL)
	if err == nil || !strings.Contains(err.Error(), "after page 1") {
		t.Fatalf("expected pagination error, got %v", err)
	}
}

func TestListAll_NextLinkHasInvalidPage_ReturnError(t *testing.T) {
	page := "invalid"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerNameLink, fakeNextLinkRelation(t, page))
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()

	_, err := fakeListAll(t, server.URL)
	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf(messageFormatInvalidNextPageLinkPageNumber, fakePageURL(t, page))) {
		t.Fatalf("expected invalid next-page error, got %v", err)
	}
}

func fakeListAll(t *testing.T, baseURL string) ([]packageVersion, error) {
	t.Helper()

	ctx := context.Background()

	policy := cleaner.NewPolicy(time.Hour)
	cfg := newFakeConfig(t, baseURL)
	c := New(policy, cfg)

	packagesPath := containerPackagesPath(fakeOwner)

	return listAll[packageVersion](ctx, c, packagesPath)
}

func fakePageURL(t *testing.T, page string) string {
	t.Helper()

	return fmt.Sprintf("%s?%s=%s", packagesPath(fakeOwner), queryParameterPage, page)
}

func fakeNextLinkRelation(t *testing.T, page string) string {
	t.Helper()

	url := fakePageURL(t, page)
	return fmt.Sprintf("<%s>; %s=%q", url, linkParameterRelation, linkRelationNext)
}
