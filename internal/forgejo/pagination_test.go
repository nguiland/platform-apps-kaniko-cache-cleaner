package forgejo

import (
	"context"
	"encoding/json"
	"errors"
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
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestListAll_QueryParamAppenderReturnsError_ReturnError(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
	}))
	defer server.Close()

	cleaner := newFakeCleaner(t, time.Hour, server.URL, fakeOwner)
	cleaner.client.queryParamAppender = func(path, name, value string) (string, error) {
		return stringutils.Empty, errors.New("unexpected error")
	}

	_, err := cleaner.client.listAll[packageVersion](context.Background(), "http://[::1")

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), messageCouldNotBuildRegistryPaginationPath)
	testutils.AssertEqual(t, requests.Load(), 0)
}

func TestListAll_NextLinkIsPresent_FetchAllPagesWithAuthentication(t *testing.T) {
	var requests atomic.Int32

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		username, password, ok := r.BasicAuth()

		testutils.AssertEqual(t, username, fakeUsername)
		testutils.AssertEqual(t, password, fakeToken)
		testutils.AssertTrue(t, ok)

		if requests.Load() == 1 {
			w.Header().Set(headerNameLink, fakeNextLinkRelation(t, server.URL, "2"))
			fmt.Fprint(w, `[{"name":"first"}]`)
		} else {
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
	const page = 1

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerNameLink, fakeNextLinkRelation(t, server.URL, strconv.Itoa(page)))
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()

	_, err := fakeListAll(t, server.URL)

	testutils.AssertError(t, err)
	testutils.AssertEqual(t, err.Error(), fmt.Sprintf(messageFormatRegistryPaginationNextPageLinkPointsToWrongPage, page, page))
}

func TestListAll_NextLinkHasInvalidPage_ReturnError(t *testing.T) {
	page := "invalid"

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerNameLink, fakeNextLinkRelation(t, server.URL, page))
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()

	_, err := fakeListAll(t, server.URL)

	testutils.AssertError(t, err)

	errorMessage := err.Error()

	testutils.AssertContains(t, errorMessage, fmt.Sprintf(messageFormatInvalidNextPageLinkPageNumber, fakePageURL(t, server.URL, page)))
	testutils.AssertContains(t, errorMessage, messageCouldNotReadRegistryPaginationLink)
}

func TestListAll_TotalCountIsInvalid_ReturnError(t *testing.T) {
	const totalCount = "x"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerNameXTotalCount, totalCount)
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()

	_, err := fakeListAll(t, server.URL)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatRegistryReturnedInvalidHeaderValue, headerNameXTotalCount, totalCount))
}

func TestListAll_RetrievedPackageVersionCountIsLessThanTotalCountButCurrentPageIsEmpty_ReturnError(t *testing.T) {
	var requests atomic.Int32

	cachePath := fmt.Sprintf("%s/%s", fakeOwner, config.CacheName)

	now := time.Now().UTC()

	page1 := []packageVersion{
		newFakePackageVersion(1, cachePath, strings.Repeat("a", 64), now.Add(-4*time.Hour)),
		newFakePackageVersion(2, cachePath, strings.Repeat("b", 64), now.Add(-3*time.Hour)),
		newFakePackageVersion(3, cachePath, strings.Repeat("c", 64), now.Add(-2*time.Hour)),
	}
	page2 := []packageVersion{}
	page3 := []packageVersion{
		newFakePackageVersion(4, cachePath, strings.Repeat("d", 64), now.Add(time.Hour)),
	}

	pagesByNumber := map[int32][]packageVersion{
		1: page1,
		2: page2,
		3: page3,
	}

	// This test relies on the number of items retrieved so far
	// being less than the total number of items reported by the
	// server in the X-Total-Count header. So, add 1 to the total
	// number of page items to ensure this condition is met.
	totalCount := len(page1) + len(page2) + len(page3) + 1

	var retrievedPackageVersions []packageVersion

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		w.Header().Set(headerNameXTotalCount, strconv.Itoa(totalCount))

		pageNumber := requests.Load()

		page := pagesByNumber[pageNumber]
		retrievedPackageVersions = append(retrievedPackageVersions, page...)

		encoder := json.NewEncoder(w)

		_ = encoder.Encode(page)
	}))
	defer server.Close()

	_, err := fakeListAll(t, server.URL)

	testutils.AssertError(t, err)
	testutils.AssertEqual(t, err.Error(), fmt.Sprintf(messageFormatRegistryReportedCacheVersionsButPageIsEmpty, totalCount, 2))

	testutils.AssertEqual(t, len(retrievedPackageVersions), len(page1))

	for _, packageVersion := range page1 {
		t.Run(packageVersion.Version, func(t *testing.T) {
			testutils.AssertTrue(t, slices.Contains(retrievedPackageVersions, packageVersion))
		})
	}

	for _, packageVersion := range page3 {
		t.Run(packageVersion.Version, func(t *testing.T) {
			testutils.AssertFalse(t, slices.Contains(retrievedPackageVersions, packageVersion))
		})
	}
}

func TestPageNumberFromLink_LinkIsInvalid_ReturnError(t *testing.T) {
	const invalidBaseURL = "http://[::1"

	link := fakeNextLinkRelation(t, invalidBaseURL, "2")

	got, err := pageNumberFromLink(link)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatRegistryReturnedInvalidHeaderValue, headerNameLink, link))
	testutils.AssertEqual(t, got, 0)
}

func TestPageNumberFromLink_PageNumberIsInvalid_ReturnError(t *testing.T) {
	const baseURL = "http://[::1]"

	tests := []struct {
		name  string
		value string
	}{
		{
			name:  "page number is not a number",
			value: "x",
		},
		{
			name:  "page number is negative",
			value: "-1",
		},
		{
			name:  "page number is zero",
			value: "0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pageNumber := tt.value

			link := fakeNextLinkRelation(t, baseURL, pageNumber)

			got, err := pageNumberFromLink(link)

			testutils.AssertError(t, err)
			testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatInvalidNextPageLinkPageNumber, fakePageURL(t, baseURL, pageNumber)))
			testutils.AssertEqual(t, got, 0)
		})
	}
}

func TestPageNumberFromLink_PageNumberIsValid_ReturnPageNumber(t *testing.T) {
	const baseURL = "http://[::1]"

	tests := []struct {
		name  string
		value string
		want  int
	}{
		{
			name:  "page number is 1",
			value: "1",
			want:  1,
		},
		{
			name:  "page number is 5",
			value: "5",
			want:  5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link := fakeNextLinkRelation(t, baseURL, tt.value)

			got, err := pageNumberFromLink(link)

			testutils.AssertNoError(t, err)
			testutils.AssertEqual(t, got, tt.want)
		})
	}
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

	cleaner := newFakeCleaner(t, time.Hour, baseURL, fakeOwner)

	packagesPath := containerPackagesPath(fakeOwner)

	return cleaner.client.listAll[packageVersion](ctx, packagesPath)
}

func fakePageURL(t *testing.T, baseURL, page string) string {
	t.Helper()

	url := strings.TrimSuffix(baseURL, "/")
	path := strings.TrimPrefix(packagesPath(fakeOwner), "/")
	return fmt.Sprintf("%s/%s?%s=%s", url, path, queryParameterPage, page)
}

func fakeNextLinkRelation(t *testing.T, baseURL, page string) string {
	t.Helper()

	url := fakePageURL(t, baseURL, page)
	return fmt.Sprintf("<%s>; %s=%q", url, linkParameterRelation, linkRelationNext)
}
