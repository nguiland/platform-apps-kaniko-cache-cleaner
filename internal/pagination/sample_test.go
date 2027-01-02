package pagination

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/request"
	queryutils "github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils/query"
)

type sampleItem struct {
	name string
}

var sampleItem1 = sampleItem{name: "item 1"}
var sampleItem2 = sampleItem{name: "item 2"}

const (
	samplePageQueryParameter   = "p"
	sampleTotalCountHeaderName = "X-Item-Count"
)

type samplePaginationArgs[T request.PageContext[T]] struct {
	totalCount           *int
	queryParamAppender   queryutils.ParamAppender
	do                   DoFunc[T]
	omitTotalCountHeader bool
	omitNextLink         bool
}

func newSamplePagination[T request.PageContext[T]](t *testing.T, args ...samplePaginationArgs[T]) Pagination[T] {
	t.Helper()

	if len(args) > 1 {
		t.Fatalf("newSamplePagination accepts at most one argument")
	}

	var paginationArgs samplePaginationArgs[T]
	if len(args) > 0 {
		paginationArgs = args[0]
	}

	queryParamAppender := paginationArgs.queryParamAppender
	if queryParamAppender == nil {
		queryParamAppender = queryutils.AppendParam
	}

	do := paginationArgs.do
	if do == nil {
		do = func(pageContext T) (http.Header, error) {
			return sampleDo(t, pageContext, paginationArgs)
		}
	}

	return *NewBuilder[T]().
		WithQueryParamAppender(queryParamAppender).
		WithDo(do).
		WithPageQueryParameter(samplePageQueryParameter).
		WithTotalCountHeaderName(sampleTotalCountHeaderName).
		Build()
}

func sampleDo[T request.PageContext[T]](
	t *testing.T,
	pageContext T,
	paginationArgs samplePaginationArgs[T],
) (http.Header, error) {
	t.Helper()

	header := http.Header{}

	if !paginationArgs.omitTotalCountHeader {
		count := 2
		if paginationArgs.totalCount != nil {
			count = *paginationArgs.totalCount
		}
		header = newFakeTotalCountHeader(strconv.Itoa(count))
	}

	items := pageContext.Result().(*[]sampleItem)

	page := pageContext.Page()
	switch page {
	case 1:
		if !paginationArgs.omitNextLink {
			header[headerNameLink] = []string{
				fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(page+1)),
			}
		}
		*items = []sampleItem{sampleItem1}
	case 2:
		*items = []sampleItem{sampleItem2}
	}

	return header, nil
}

func fakePageURL(t *testing.T, baseURL, page string) string {
	t.Helper()

	url := strings.TrimSuffix(baseURL, "/")
	return fmt.Sprintf("%s/%s?%s=%s", url, "items", samplePageQueryParameter, page)
}

func fakeNextLinkHeaderValue(t *testing.T, baseURL, page string) string {
	t.Helper()

	return fakeCustomLinkHeaderValue(t, baseURL, page, linkRelationNext)
}

func fakeCustomLinkHeaderValue(t *testing.T, baseURL, page, relation string) string {
	t.Helper()

	url := fakePageURL(t, baseURL, page)
	return fmt.Sprintf("<%s>; %s=%q", url, linkParameterRelation, relation)
}

func newFakeTotalCountHeader(totalCount string) http.Header {
	header := http.Header{}
	header.Set(sampleTotalCountHeaderName, totalCount)
	return header
}
