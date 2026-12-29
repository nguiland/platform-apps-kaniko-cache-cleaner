package forgejo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

func listAll[T any](ctx context.Context, c *Cleaner, path string) ([]T, error) {
	var allItems []T
	page := 1
	for {
		pagePath, err := pathForPage(path, page)
		if err != nil {
			return nil, fmt.Errorf("could not build registry pagination path: %w", err)
		}
		var items []T
		headers, err := c.do(ctx, http.MethodGet, pagePath, &items)
		if err != nil {
			return nil, err
		}
		allItems = append(allItems, items...)

		nextPage, hasNextPage, err := nextPageNumber(headers.Get(headerNameLink))
		if err != nil {
			return nil, fmt.Errorf("could not read registry pagination link: %w", err)
		}
		if hasNextPage {
			if nextPage <= page {
				return nil, fmt.Errorf("registry pagination link points to page %d after page %d", nextPage, page)
			}
			page = nextPage
			continue
		}

		totalCount := headers.Get(headerNameXTotalCount)
		if totalCount == "" {
			return allItems, nil
		}
		total, err := strconv.Atoi(totalCount)
		if err != nil {
			return nil, fmt.Errorf("registry returned invalid %s %s: %w", headerNameXTotalCount, totalCount, err)
		}
		if total < 0 {
			return nil, fmt.Errorf("registry returned a negative %s: %d", headerNameXTotalCount, total)
		}
		if len(allItems) >= total {
			return allItems, nil
		}
		if len(items) == 0 {
			return nil, fmt.Errorf("registry reported %d items but returned an empty page %d", total, page)
		}
		page++
	}
}

func pathForPage(path string, page int) (string, error) {
	parsedPath, err := url.Parse(path)
	if err != nil {
		return "", err
	}
	query := parsedPath.Query()
	query.Set(queryParameterPage, strconv.Itoa(page))
	parsedPath.RawQuery = query.Encode()
	return parsedPath.String(), nil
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
		return 0, err
	}
	page, err := strconv.Atoi(parsedURL.Query().Get(queryParameterPage))
	if err != nil || page < 1 {
		return 0, fmt.Errorf(messageFormatInvalidNextPageLinkPageNumber, linkURL)
	}
	return page, nil
}
