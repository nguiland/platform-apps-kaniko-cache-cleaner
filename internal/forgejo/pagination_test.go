package forgejo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestListAll_NextLinkIsPresent_FetchAllPagesWithAuthentication(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()

		testutils.AssertEqual(t, username, fakeUsername)
		testutils.AssertEqual(t, password, fakeToken)
		testutils.AssertTrue(t, ok)

		switch r.URL.Query().Get(queryParameterPage) {
		case "1":
			w.Header().Set(headerNameLink, fakeNextLinkRelation(t, "2"))
			fmt.Fprint(w, `[{"name":"first"}]`)
		case "2":
			fmt.Fprint(w, `[{"name":"second"}]`)
		}
	}))
	defer server.Close()

	items, err := fakeListAll(t, server.URL)

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, len(items), 2)
	testutils.AssertEqual(t, items[0].Name, "first")
	testutils.AssertEqual(t, items[1].Name, "second")
}

func TestListAll_NextLinkDoesNotAdvance_ReturnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerNameLink, fakeNextLinkRelation(t, "1"))
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()

	_, err := fakeListAll(t, server.URL)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), "after page 1")
}

func TestListAll_NextLinkHasInvalidPage_ReturnError(t *testing.T) {
	page := "invalid"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerNameLink, fakeNextLinkRelation(t, page))
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()

	_, err := fakeListAll(t, server.URL)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatInvalidNextPageLinkPageNumber, fakePageURL(t, page)))
}

func TestParseTotalCount_HeaderIsMissing_ReturnZero(t *testing.T) {
	header := http.Header{}

	got, err := parseTotalCount(header)

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, got, 0)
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

			testutils.AssertNoError(t, err)
			testutils.AssertEqual(t, got, 0)
		})
	}
}

func TestParseTotalCount_HeaderValueIsInvalid_ReturnError(t *testing.T) {
	const value = "5x"

	header := http.Header{
		headerNameXTotalCount: {value},
	}

	got, err := parseTotalCount(header)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatRegistryReturnedInvalidHeaderValue, headerNameXTotalCount, value))
	testutils.AssertEqual(t, got, 0)
}

func TestParseTotalCount_HeaderValueIsNegative_ReturnError(t *testing.T) {
	const totalCount = -5

	value := strconv.Itoa(totalCount)

	header := http.Header{
		headerNameXTotalCount: {value},
	}

	got, err := parseTotalCount(header)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatRegistryReturnedNegativeHeaderValue, headerNameXTotalCount, totalCount))
	testutils.AssertEqual(t, got, 0)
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

			testutils.AssertNoError(t, err)
			testutils.AssertEqual(t, got, tt.want)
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
