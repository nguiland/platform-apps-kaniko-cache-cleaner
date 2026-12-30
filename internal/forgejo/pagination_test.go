package forgejo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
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

func TestParseTotalCount_HeaderIsMissing_ReturnZero(t *testing.T) {
	header := http.Header{}

	got, err := parseTotalCount(header)

	if err != nil {
		t.Fatalf("parseTotalCount() returned unexpected error: %v", err)
	}

	if got != 0 {
		t.Errorf("parseTotalCount() = %d, want %d", got, 0)
	}
}

func TestParseTotalCount_HeaderValueIsBlank_ReturnZero(t *testing.T) {
	tests := []struct {
		name       string
		totalCount string
	}{
		{
			name:       "blank",
			totalCount: stringutils.Empty,
		},
		{
			name:       "space",
			totalCount: " ",
		},
		{
			name:       "tab",
			totalCount: "\t",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header := http.Header{
				headerNameXTotalCount: {tt.totalCount},
			}

			got, err := parseTotalCount(header)

			if err != nil {
				t.Fatalf("parseTotalCount() returned unexpected error: %v", err)
			}

			if got != 0 {
				t.Errorf("parseTotalCount() = %d, want %d", got, 0)
			}
		})
	}
}

func TestParseTotalCount_HeaderValueIsInvalid_ReturnError(t *testing.T) {
	const value = "5x"

	header := http.Header{
		headerNameXTotalCount: {value},
	}

	got, err := parseTotalCount(header)

	if err == nil {
		t.Fatal("parseTotalCount() returned no error, want error")
	}

	wantError := fmt.Sprintf(messageFormatRegistryReturnedInvalidHeaderValue, headerNameXTotalCount, value)
	if got := err.Error(); !strings.Contains(got, wantError) {
		t.Errorf("parseTotalCount() error = %v, want an error containing %q", err, wantError)
	}

	if got != 0 {
		t.Errorf("parseTotalCount() = %d, want %d", got, 0)
	}
}

func TestParseTotalCount_HeaderValueIsNegative_ReturnError(t *testing.T) {
	const totalCount = -5

	value := strconv.Itoa(totalCount)

	header := http.Header{
		headerNameXTotalCount: {value},
	}

	got, err := parseTotalCount(header)

	if err == nil {
		t.Fatal("parseTotalCount() returned no error, want error")
	}

	wantError := fmt.Sprintf(messageFormatRegistryReturnedNegativeHeaderValue, headerNameXTotalCount, totalCount)
	if got := err.Error(); !strings.Contains(got, wantError) {
		t.Errorf("parseTotalCount() error = %v, want an error containing %q", err, wantError)
	}

	if got != 0 {
		t.Errorf("parseTotalCount() = %d, want %d", got, 0)
	}
}

func TestParseTotalCount_HeaderValueIsNonNegative_ReturnTotal(t *testing.T) {
	tests := []struct {
		name       string
		totalCount string
		want       int
	}{
		{
			name:       "zero",
			totalCount: "0",
			want:       0,
		},
		{
			name:       "five",
			totalCount: "5",
			want:       5,
		},
		{
			name:       "surrounding spaces",
			totalCount: " 5 ",
			want:       5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header := http.Header{
				headerNameXTotalCount: {tt.totalCount},
			}

			got, err := parseTotalCount(header)

			if err != nil {
				t.Fatalf("parseTotalCount() returned unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("parseTotalCount() = %d, want %d", got, tt.want)
			}
		})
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
