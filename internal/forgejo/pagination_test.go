package forgejo

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/request"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestList_PageContentReturnsError_ReturnError(t *testing.T) {
	const errorMessage = "internal server error"

	args := samplePaginationArgs[*request.Page]{do: func(*request.Page) (http.Header, error) {
		return nil, errors.New(errorMessage)
	}}

	pagination := newSamplePagination(t, args)

	items, err := pagination.list[packageVersion](&request.Page{})

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), errorMessage)
	testutils.AssertNil(t, items)
}

func TestList_TotalCountHeaderIsMissingButNextLinkIsValid_ReturnItems(t *testing.T) {
	args := samplePaginationArgs[*request.Page]{
		omitTotalCountHeader: true,
	}

	pagination := newSamplePagination(t, args)

	items, err := pagination.list[packageVersion](&request.Page{})

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, len(items), 2)
	testutils.AssertEqual(t, items[0].Name, "first")
	testutils.AssertEqual(t, items[1].Name, "second")
}

func TestList_PaginationHeadersAreMissing_ReturnItems(t *testing.T) {
	args := samplePaginationArgs[*request.Page]{
		omitTotalCountHeader: true,
		omitNextLink:         true,
	}

	pagination := newSamplePagination(t, args)

	items, err := pagination.list[packageVersion](&request.Page{})

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, len(items), 1)
	testutils.AssertEqual(t, items[0].Name, "first")
}

func TestList_ValidateNextPageReturnsError_ReturnError(t *testing.T) {
	tests := []struct {
		name        string
		currentPage int
		nextPage    int
	}{
		{
			name:        "current page is equal to next page",
			currentPage: 1,
			nextPage:    1,
		},
		{
			name:        "current page is greater than next page",
			currentPage: 2,
			nextPage:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var nextPage int

			args := samplePaginationArgs[*request.Page]{
				do: func(pageContext *request.Page) (http.Header, error) {
					currentPage := pageContext.Page()
					nextPage = currentPage + 1
					if currentPage == tt.currentPage {
						nextPage = tt.nextPage
					}

					header := http.Header{
						headerNameLink: {
							fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(nextPage)),
						},
					}
					return header, nil
				},
			}

			pagination := newSamplePagination(t, args)

			items, err := pagination.list[packageVersion](&request.Page{})

			testutils.AssertError(t, err)
			testutils.AssertEqual(t, err.Error(), fmt.Sprintf(messageFormatRegistryPaginationNextPageLinkPointsToWrongPage, nextPage, tt.currentPage))
			testutils.AssertNil(t, items)
		})
	}
}

func TestList_ParseTotalCountReturnsError_ReturnError(t *testing.T) {
	const totalCount = -2

	args := samplePaginationArgs[*request.Page]{
		totalCount: new(totalCount),
	}

	pagination := newSamplePagination(t, args)

	items, err := pagination.list[packageVersion](&request.Page{})

	testutils.AssertError(t, err)
	testutils.AssertEqual(t, err.Error(), fmt.Sprintf(messageFormatRegistryReturnedNegativeHeaderValue, headerNameXTotalCount, totalCount))
	testutils.AssertNil(t, items)
}

func TestList_ItemsExist_ReturnItems(t *testing.T) {
	pagination := newSamplePagination[*request.Page](t)

	items, err := pagination.list[packageVersion](&request.Page{})

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, len(items), 2)
	testutils.AssertEqual(t, items[0].Name, "first")
	testutils.AssertEqual(t, items[1].Name, "second")
}

func TestList_CurrentPageIsEmptyBeforeTotalCountIsReached_ReturnError(t *testing.T) {
	const (
		totalCount = 3
		emptyPage  = 3
	)

	args := samplePaginationArgs[*request.Page]{
		totalCount: new(totalCount),
	}

	pagination := newSamplePagination(t, args)

	items, err := pagination.list[packageVersion](&request.Page{})

	testutils.AssertError(t, err)
	testutils.AssertEqual(t, err.Error(), fmt.Sprintf(messageFormatRegistryReportedCacheVersionsButPageIsEmpty, totalCount, emptyPage))
	testutils.AssertNil(t, items)
}

func TestPageContent_QueryParamAppenderReturnsError_ReturnError(t *testing.T) {
	const errorMessage = "invalid URL format"

	args := samplePaginationArgs[*request.Page]{
		queryParamAppender: func(path, name, value string) (string, error) {
			return stringutils.Empty, errors.New(errorMessage)
		},
	}

	pagination := newSamplePagination(t, args)

	pageContext := request.NewPage(1)

	got, header, err := pagination.pageContent[packageVersion](pageContext)

	testutils.AssertError(t, err)

	gotErrorMessage := err.Error()
	testutils.AssertContains(t, gotErrorMessage, messageCouldNotBuildRegistryPaginationPath)
	testutils.AssertContains(t, gotErrorMessage, errorMessage)

	testutils.AssertNil(t, header)
	testutils.AssertNil(t, got)
}

func TestPageContent_DoFunctionReturnsError_ReturnError(t *testing.T) {
	requestError := errors.New("internal server error")

	args := samplePaginationArgs[*request.Page]{
		queryParamAppender: func(path, name, value string) (string, error) {
			return path, nil
		},
		do: func(*request.Page) (http.Header, error) {
			return nil, requestError
		},
	}

	pagination := newSamplePagination(t, args)

	pageContext := request.NewPage(1)

	got, header, err := pagination.pageContent[packageVersion](pageContext)

	testutils.AssertError(t, err)
	testutils.AssertEqual(t, err, requestError)
	testutils.AssertNil(t, header)
	testutils.AssertNil(t, got)
}

func TestPageContent_DoFunctionReturnsItems_ReturnItems(t *testing.T) {
	pagination := newSamplePagination[*request.Page](t)

	const (
		currentPage       = 1
		nextPage          = 2
		expectedItemCount = 1
	)

	pageContext := request.NewPage(currentPage)

	got, header, err := pagination.pageContent[packageVersion](pageContext)

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, len(got), expectedItemCount)
	testutils.AssertEqual(t, got[0].Name, "first")

	testutils.AssertNotNil(t, header)
	testutils.AssertNotNil(t, header[headerNameLink])

	nextPageHeaderValue := fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(nextPage))

	testutils.AssertTrue(t, slices.Contains(header[headerNameLink], nextPageHeaderValue))
}

func TestValidateNextPage_NextPageNumberReturnsError_ReturnError(t *testing.T) {
	const nextPage = -1

	header := http.Header{
		headerNameLink: {
			fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(nextPage)),
		},
	}

	pagination := newSamplePagination[*request.Page](t)

	got, ok, err := pagination.validateNextPage(header, 1)

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), messageCouldNotReadRegistryPaginationLink)
	testutils.AssertFalse(t, ok)
	testutils.AssertEqual(t, got, 0)
}

func TestValidateNextPage_LinkHeaderIsMissing_ReturnNoNextPage(t *testing.T) {
	header := http.Header{}

	pagination := newSamplePagination[*request.Page](t)

	got, ok, err := pagination.validateNextPage(header, 1)

	testutils.AssertNoError(t, err)
	testutils.AssertFalse(t, ok)
	testutils.AssertEqual(t, got, 0)
}

func TestValidateNextPage_NextPageIsNotGreaterThanCurrentPage_ReturnError(t *testing.T) {
	tests := []struct {
		name        string
		nextPage    int
		currentPage int
	}{
		{
			name:        "next page is equal to current page",
			nextPage:    1,
			currentPage: 1,
		},
		{
			name:        "next page is less than current page",
			nextPage:    1,
			currentPage: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header := http.Header{
				headerNameLink: {
					fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(tt.nextPage)),
				},
			}

			pagination := newSamplePagination[*request.Page](t)

			got, ok, err := pagination.validateNextPage(header, tt.currentPage)

			testutils.AssertError(t, err)
			testutils.AssertContains(t, err.Error(), fmt.Sprintf(messageFormatRegistryPaginationNextPageLinkPointsToWrongPage, tt.nextPage, tt.currentPage))
			testutils.AssertFalse(t, ok)
			testutils.AssertEqual(t, got, 0)
		})
	}
}

func TestValidateNextPage_NextPageIsGreaterThanCurrentPage_ReturnNextPage(t *testing.T) {
	const (
		nextPage    = 2
		currentPage = 1
	)

	header := http.Header{
		headerNameLink: {
			fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(nextPage)),
		},
	}

	pagination := newSamplePagination[*request.Page](t)

	got, ok, err := pagination.validateNextPage(header, currentPage)

	testutils.AssertNoError(t, err)
	testutils.AssertTrue(t, ok)
	testutils.AssertEqual(t, got, nextPage)
}

func TestNextPageNumber_RelAttributeValueIsNextAndPageNumberIsValid_ReturnPageNumber(t *testing.T) {
	const page = 1

	link := fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(page))

	pagination := newSamplePagination[*request.Page](t)

	got, ok, err := pagination.nextPageNumber(link)

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, got, page)
	testutils.AssertTrue(t, ok)
}

func TestNextPageNumber_RelAttributeValueIsNextAndPageNumberIsNotValid_ReturnError(t *testing.T) {
	const page = -1

	linkHeaderValue := fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(page))

	pagination := newSamplePagination[*request.Page](t)

	got, ok, err := pagination.nextPageNumber(linkHeaderValue)

	testutils.AssertError(t, err)
	testutils.AssertEqual(t, got, 0)
	testutils.AssertFalse(t, ok)
}

func TestNextPageNumber_RelAttributeValueIsNotNext_ReturnNoNextPage(t *testing.T) {
	linkHeaderValue := fakeCustomLinkHeaderValue(t, "http://localhost", "1", "stylesheet")

	pagination := newSamplePagination[*request.Page](t)

	got, ok, err := pagination.nextPageNumber(linkHeaderValue)

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, got, 0)
	testutils.AssertFalse(t, ok)
}

func TestNextPageNumber_FirstRelationIsNotNextButLastIsNextWithValidPageNumber_ReturnPageNumber(t *testing.T) {
	const page = 2

	previousLink := fakeCustomLinkHeaderValue(t, "http://localhost", "1", "prev")
	nextLink := fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(page))
	linkHeaderValue := strings.Join([]string{previousLink, nextLink}, ", ")

	pagination := newSamplePagination[*request.Page](t)

	got, ok, err := pagination.nextPageNumber(linkHeaderValue)

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, got, page)
	testutils.AssertTrue(t, ok)
}

func TestLinkHasRelation_RelAttributeValueMatchesInput_ReturnTrue(t *testing.T) {
	link := fakeNextLinkHeaderValue(t, "http://localhost", "1")

	pagination := newSamplePagination[*request.Page](t)

	got := pagination.linkHasRelation(link, linkRelationNext)

	testutils.AssertTrue(t, got)
}

func TestLinkHasRelation_RelAttributeValueDoesNotMatchInput_ReturnFalse(t *testing.T) {
	link := fakeNextLinkHeaderValue(t, "http://localhost", "1")

	pagination := newSamplePagination[*request.Page](t)

	got := pagination.linkHasRelation(link, "stylesheet")

	testutils.AssertFalse(t, got)
}

func TestPageNumberFromLink_LinkIsInvalid_ReturnError(t *testing.T) {
	const invalidBaseURL = "http://[::1"

	link := fakeNextLinkHeaderValue(t, invalidBaseURL, "2")

	pagination := newSamplePagination[*request.Page](t)

	got, err := pagination.pageNumberFromLink(link)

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

			link := fakeNextLinkHeaderValue(t, baseURL, pageNumber)

			pagination := newSamplePagination[*request.Page](t)

			got, err := pagination.pageNumberFromLink(link)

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
			link := fakeNextLinkHeaderValue(t, baseURL, tt.value)

			pagination := newSamplePagination[*request.Page](t)

			got, err := pagination.pageNumberFromLink(link)

			testutils.AssertNoError(t, err)
			testutils.AssertEqual(t, got, tt.want)
		})
	}
}

func TestParseTotalCount_HeaderIsMissing_ReturnZero(t *testing.T) {
	header := http.Header{}

	pagination := newSamplePagination[*request.Page](t)

	got, err := pagination.parseTotalCount(header)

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

			pagination := newSamplePagination[*request.Page](t)

			got, err := pagination.parseTotalCount(header)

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

	pagination := newSamplePagination[*request.Page](t)

	got, err := pagination.parseTotalCount(header)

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

	pagination := newSamplePagination[*request.Page](t)

	got, err := pagination.parseTotalCount(header)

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

			pagination := newSamplePagination[*request.Page](t)

			got, err := pagination.parseTotalCount(header)

			testutils.AssertNoError(t, err)
			testutils.AssertEqual(t, got, tt.want)
		})
	}
}
