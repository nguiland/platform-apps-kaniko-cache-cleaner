package forgejo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/errorutils"
)

func (c *client) listAll[T any](ctx context.Context, path string) ([]T, error) {
	var allItems []T
	page := 1
	for {
		items, header, err := c.pageContent[T](ctx, path, page)
		if err != nil {
			return nil, err
		}
		allItems = append(allItems, items...)

		nextPage, hasNextPage, err := validateNextPage(header, page)
		if err != nil {
			return nil, err
		}
		if hasNextPage {
			page = nextPage
			continue
		}

		total, err := parseTotalCount(header)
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

func (c *client) pageContent[T any](ctx context.Context, path string, page int) ([]T, http.Header, error) {
	pagePath, err := c.queryParamAppender(path, queryParameterPage, strconv.Itoa(page))
	if err != nil {
		return nil, nil, errorutils.Wrap(messageCouldNotBuildRegistryPaginationPath, err)
	}
	var items []T
	header, err := c.do(ctx, http.MethodGet, pagePath, &items)
	if err != nil {
		return nil, nil, err
	}
	return items, header, nil
}

func validateNextPage(header http.Header, currentPage int) (int, bool, error) {
	nextPage, hasNextPage, err := nextPageNumber(header.Get(headerNameLink))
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

func nextPageNumber(linkHeader string) (int, bool, error) {
	for link := range strings.SplitSeq(linkHeader, ",") {
		if !linkHasRelation(link, linkRelationNext) {
			continue
		}
		page, err := pageNumberFromLink(link)
		if err != nil {
			return 0, false, err
		}
		return page, true, nil
	}
	return 0, false, nil
}

func linkHasRelation(link, targetRelation string) bool {
	parts := strings.Split(link, ";")
	for _, parameter := range parts[1:] {
		name, value, ok := strings.Cut(strings.TrimSpace(parameter), "=")
		if ok && name == linkParameterRelation && slices.Contains(strings.Fields(strings.Trim(value, "\"")), targetRelation) {
			return true
		}
	}
	return false
}

func pageNumberFromLink(link string) (int, error) {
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

func parseTotalCount(header http.Header) (int, error) {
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
