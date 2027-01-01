package forgejo

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/errorutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/request"
	queryutils "github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils/query"
)

type pagination[T request.PageContext[T]] struct {
	queryParamAppender queryutils.ParamAppender
	do                 paginationDoFunc[T]
}

type paginationDoFunc[T request.PageContext[T]] func(T) (http.Header, error)

func newPagination[T request.PageContext[T]](
	queryParamAppender queryutils.ParamAppender,
	do paginationDoFunc[T],
) *pagination[T] {
	return &pagination[T]{
		queryParamAppender: queryParamAppender,
		do:                 do,
	}
}

func (p *pagination[T]) list[U any](requestContext T) ([]U, error) {
	var allItems []U
	page := 1
	for {
		requestContext.WithPage(page)
		items, header, err := p.pageContent[U](requestContext)
		if err != nil {
			return nil, err
		}
		allItems = append(allItems, items...)

		nextPage, hasNextPage, err := p.validateNextPage(header, page)
		if err != nil {
			return nil, err
		}
		if hasNextPage {
			page = nextPage
			continue
		}

		total, err := p.parseTotalCount(header)
		if err != nil {
			return nil, err
		}
		if len(allItems) >= total {
			return allItems, nil
		}
		if len(items) == 0 {
			return nil, fmt.Errorf(messageFormatRegistryReportedCacheVersionsButPageIsEmpty, total, page)
		}
		page++
	}
}

func (p *pagination[T]) pageContent[U any](paginationCtx T) ([]U, http.Header, error) {
	path, err := p.queryParamAppender(paginationCtx.Path(), queryParameterPage, strconv.Itoa(paginationCtx.Page()))
	if err != nil {
		return nil, nil, errorutils.Wrap(messageCouldNotBuildRegistryPaginationPath, err)
	}
	var items []U
	paginationCtx.WithPath(path).WithMethod(http.MethodGet).WithResult(&items)
	header, err := p.do(paginationCtx)
	if err != nil {
		return nil, nil, err
	}
	return items, header, nil
}

func (p *pagination[T]) validateNextPage(header http.Header, currentPage int) (int, bool, error) {
	nextPage, hasNextPage, err := p.nextPageNumber(header.Get(headerNameLink))
	if err != nil {
		return 0, false, errorutils.Wrap(messageCouldNotReadRegistryPaginationLink, err)
	}
	if !hasNextPage {
		return 0, false, nil
	}
	if nextPage <= currentPage {
		return 0, false, fmt.Errorf(messageFormatRegistryPaginationNextPageLinkPointsToWrongPage, nextPage, currentPage)
	}
	return nextPage, true, nil
}

func (p *pagination[T]) nextPageNumber(linkHeaderValue string) (int, bool, error) {
	for link := range strings.SplitSeq(linkHeaderValue, ",") {
		if !p.linkHasRelation(link, linkRelationNext) {
			continue
		}
		page, err := p.pageNumberFromLink(link)
		if err != nil {
			return 0, false, err
		}
		return page, true, nil
	}
	return 0, false, nil
}

func (p *pagination[T]) linkHasRelation(link, relation string) bool {
	parts := strings.Split(link, ";")
	for _, parameter := range parts[1:] {
		name, value, ok := strings.Cut(strings.TrimSpace(parameter), "=")
		if ok && name == linkParameterRelation && slices.Contains(strings.Fields(strings.Trim(value, "\"")), relation) {
			return true
		}
	}
	return false
}

func (p *pagination[T]) pageNumberFromLink(link string) (int, error) {
	linkTarget, _, _ := strings.Cut(link, ";")
	linkURL := strings.TrimSpace(strings.Trim(linkTarget, " <>"))
	parsedURL, err := url.Parse(linkURL)
	if err != nil {
		return 0, errorutils.Wrap(fmt.Sprintf(messageFormatRegistryReturnedInvalidHeaderValue, headerNameLink, link), err)
	}
	page, err := strconv.Atoi(parsedURL.Query().Get(queryParameterPage))
	if err != nil || page < 1 {
		return 0, fmt.Errorf(messageFormatInvalidNextPageLinkPageNumber, linkURL)
	}
	return page, nil
}

func (p *pagination[T]) parseTotalCount(header http.Header) (int, error) {
	value := strings.TrimSpace(header.Get(headerNameXTotalCount))
	if stringutils.IsEmpty(value) {
		return 0, nil
	}
	total, err := strconv.Atoi(value)
	if err != nil {
		return 0, errorutils.Wrap(fmt.Sprintf(messageFormatRegistryReturnedInvalidHeaderValue, headerNameXTotalCount, value), err)
	}
	if total < 0 {
		return 0, fmt.Errorf(messageFormatRegistryReturnedNegativeHeaderValue, headerNameXTotalCount, total)
	}
	return total, nil
}
