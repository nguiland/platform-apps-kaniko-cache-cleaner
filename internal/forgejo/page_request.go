package forgejo

import "context"

type pageRequest struct {
	requestCtx    context.Context
	requestPath   string
	requestMethod string
	response      any
	pageNumber    int
}

var _ pageRequestContext[*pageRequest] = (*pageRequest)(nil)

func newPageContext(page int) *pageRequest {
	return &pageRequest{
		pageNumber: page,
	}
}

func (r *pageRequest) withCtx(ctx context.Context) *pageRequest {
	r.requestCtx = ctx
	return r
}

func (r *pageRequest) withPath(path string) *pageRequest {
	r.requestPath = path
	return r
}

func (r *pageRequest) withMethod(method string) *pageRequest {
	r.requestMethod = method
	return r
}

func (r *pageRequest) withResult(result any) *pageRequest {
	r.response = result
	return r
}

func (r *pageRequest) withPage(page int) *pageRequest {
	r.pageNumber = page
	return r
}

func (r *pageRequest) ctx() context.Context {
	return r.requestCtx
}

func (r *pageRequest) path() string {
	return r.requestPath
}

func (r *pageRequest) method() string {
	return r.requestMethod
}

func (r *pageRequest) result() any {
	return r.response
}

func (r *pageRequest) page() int {
	return r.pageNumber
}
