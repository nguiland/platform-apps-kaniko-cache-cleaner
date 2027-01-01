package forgejo

import "context"

type requestBuilder[T requestBuilder[T]] interface {
	withCtx(ctx context.Context) T
	withPath(path string) T
	withMethod(method string) T
	withResult(result any) T
}

type pageRequestBuilder[T pageRequestBuilder[T]] interface {
	requestContext[T]
	withPage(page int) T
}
