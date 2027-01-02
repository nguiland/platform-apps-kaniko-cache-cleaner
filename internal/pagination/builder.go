package pagination

import (
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/request"
	queryutils "github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/urlutils/query"
)

type builder[T request.PageContext[T]] struct {
	queryParamAppender   queryutils.ParamAppender
	do                   DoFunc[T]
	pageQueryParameter   string
	totalCountHeaderName string
}

func (b *builder[T]) WithQueryParamAppender(
	appender queryutils.ParamAppender,
) *builder[T] {
	b.queryParamAppender = appender
	return b
}

func (b *builder[T]) WithDo(
	do DoFunc[T],
) *builder[T] {
	b.do = do
	return b
}

func (b *builder[T]) WithPageQueryParameter(name string) *builder[T] {
	b.pageQueryParameter = name
	return b
}

func (b *builder[T]) WithTotalCountHeaderName(
	name string,
) *builder[T] {
	b.totalCountHeaderName = name
	return b
}

func (b *builder[T]) Build() *Pagination[T] {
	return &Pagination[T]{
		queryParamAppender:   b.queryParamAppender,
		do:                   b.do,
		pageQueryParameter:   b.pageQueryParameter,
		totalCountHeaderName: b.totalCountHeaderName,
	}
}
