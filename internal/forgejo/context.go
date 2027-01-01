package forgejo

import "context"

type requestContext[T requestContext[T]] interface {
	requestBuilder[T]
	ctx() context.Context
	path() string
	method() string
	result() any
}

type pageRequestContext[T pageRequestContext[T]] interface {
	pageRequestBuilder[T]
	page() int
}
