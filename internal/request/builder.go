package request

import "context"

type Builder[T Builder[T]] interface {
	WithCtx(ctx context.Context) T
	WithPath(path string) T
	WithMethod(method string) T
	WithResult(result any) T
}

type PageBuilder[T PageBuilder[T]] interface {
	Context[T]
	WithPage(page int) T
}
