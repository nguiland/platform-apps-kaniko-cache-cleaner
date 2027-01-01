package forgejo

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/request"
	queryutils "github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils/query"
)

type samplePaginationArgs[T request.PageContext[T]] struct {
	totalCount           *int
	queryParamAppender   queryutils.ParamAppender
	do                   paginationDoFunc[T]
	omitTotalCountHeader bool
	omitNextLink         bool
}

func newSamplePagination[T request.PageContext[T]](t *testing.T, args ...samplePaginationArgs[T]) pagination[T] {
	t.Helper()

	if len(args) > 1 {
		t.Fatalf("newSamplePagination accepts at most one argument")
	}

	var paginationArgs samplePaginationArgs[T]
	if len(args) > 0 {
		paginationArgs = args[0]
	}

	pagination := pagination[T]{
		queryParamAppender: queryutils.AppendParam,
		do: func(paginationCtx T) (http.Header, error) {
			header := http.Header{}

			if !paginationArgs.omitTotalCountHeader {
				count := 2
				if paginationArgs.totalCount != nil {
					count = *paginationArgs.totalCount
				}
				header = newFakeHeader(count)
			}

			items := paginationCtx.Result().(*[]packageVersion)

			switch paginationCtx.Page() {
			case 1:
				if !paginationArgs.omitNextLink {
					header[headerNameLink] = []string{
						fakeNextLinkHeaderValue(t, "http://localhost", strconv.Itoa(paginationCtx.Page()+1)),
					}
				}
				*items = []packageVersion{{Name: "first"}}
			case 2:
				*items = []packageVersion{{Name: "second"}}
			}

			return header, nil
		},
	}

	if paginationArgs.queryParamAppender != nil {
		pagination.queryParamAppender = paginationArgs.queryParamAppender
	}

	if paginationArgs.do != nil {
		pagination.do = paginationArgs.do
	}

	return pagination
}

func fakePageURL(t *testing.T, baseURL, page string) string {
	t.Helper()

	url := strings.TrimSuffix(baseURL, "/")
	path := strings.TrimPrefix(packagesPath(fakeOwner), "/")
	return fmt.Sprintf("%s/%s?%s=%s", url, path, queryParameterPage, page)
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
