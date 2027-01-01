package request

import "context"

type Context[T Context[T]] interface {
	Builder[T]
	Ctx() context.Context
	Path() string
	Method() string
	Result() any
}

type PageContext[T PageContext[T]] interface {
	PageBuilder[T]
	Page() int
}
