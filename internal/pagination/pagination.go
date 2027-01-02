package pagination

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

type Pagination[T request.PageContext[T]] struct {
	queryParamAppender   queryutils.ParamAppender
	do                   DoFunc[T]
	pageQueryParameter   string
	totalCountHeaderName string
}

type DoFunc[T request.PageContext[T]] func(T) (http.Header, error)

func NewBuilder[T request.PageContext[T]]() *builder[T] {
	return &builder[T]{}
}

func (p *Pagination[T]) List[U any](pageContext T) ([]U, error) {
	var allItems []U
	page := 1
	for {
		pageContext.WithPage(page)
		items, header, err := p.pageContent[U](pageContext)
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
			return nil, fmt.Errorf(messageFormatPageIsEmptyBeforeTotalCountIsReached, total, page)
		}
		page++
	}
}

func (p *Pagination[T]) pageContent[U any](pageContext T) ([]U, http.Header, error) {
	pageQueryParameter := stringutils.DefaultIfBlank(p.pageQueryParameter, DefaultPageQueryParameter)
	path, err := p.queryParamAppender(pageContext.Path(), pageQueryParameter, strconv.Itoa(pageContext.Page()))
	if err != nil {
		return nil, nil, errorutils.Wrap(messageCouldNotBuildPaginationPath, err)
	}
	var items []U
	pageContext.WithPath(path).WithMethod(http.MethodGet).WithResult(&items)
	header, err := p.do(pageContext)
	if err != nil {
		return nil, nil, err
	}
	return items, header, nil
}

func (p *Pagination[T]) validateNextPage(header http.Header, currentPage int) (int, bool, error) {
	nextPage, hasNextPage, err := p.nextPageNumber(header.Get(headerNameLink))
	if err != nil {
		return 0, false, errorutils.Wrap(messageCouldNotReadPaginationLink, err)
	}
	if !hasNextPage {
		return 0, false, nil
	}
	if nextPage <= currentPage {
		return 0, false, fmt.Errorf(messageFormatNextPageLinkPointsToWrongPage, nextPage, currentPage)
	}
	return nextPage, true, nil
}

func (p *Pagination[T]) nextPageNumber(linkHeaderValue string) (int, bool, error) {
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

func (p *Pagination[T]) linkHasRelation(link, relation string) bool {
	parts := strings.Split(link, ";")
	for _, parameter := range parts[1:] {
		name, value, ok := strings.Cut(strings.TrimSpace(parameter), "=")
		if ok && name == linkParameterRelation && slices.Contains(strings.Fields(strings.Trim(value, "\"")), relation) {
			return true
		}
	}
	return false
}

func (p *Pagination[T]) pageNumberFromLink(link string) (int, error) {
	linkTarget, _, _ := strings.Cut(link, ";")
	linkURL := strings.TrimSpace(strings.Trim(linkTarget, " <>"))
	parsedURL, err := url.Parse(linkURL)
	if err != nil {
		return 0, errorutils.Wrap(fmt.Sprintf(messageFormatInvalidHeaderValue, headerNameLink, link), err)
	}
	pageQueryParameter := stringutils.DefaultIfBlank(p.pageQueryParameter, DefaultPageQueryParameter)
	page, err := strconv.Atoi(parsedURL.Query().Get(pageQueryParameter))
	if err != nil || page < 1 {
		return 0, fmt.Errorf(messageFormatInvalidPageNumberInNextLink, linkURL)
	}
	return page, nil
}

func (p *Pagination[T]) parseTotalCount(header http.Header) (int, error) {
	totalCountHeaderName := stringutils.DefaultIfBlank(p.totalCountHeaderName, DefaultTotalCountHeaderName)
	value := strings.TrimSpace(header.Get(totalCountHeaderName))
	if stringutils.IsEmpty(value) {
		return 0, nil
	}
	total, err := strconv.Atoi(value)
	if err != nil {
		return 0, errorutils.Wrap(fmt.Sprintf(messageFormatInvalidHeaderValue, totalCountHeaderName, value), err)
	}
	if total < 0 {
		return 0, fmt.Errorf(messageFormatNegativeHeaderValue, totalCountHeaderName, total)
	}
	return total, nil
}
