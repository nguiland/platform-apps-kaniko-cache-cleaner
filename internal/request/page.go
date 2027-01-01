package request

import "context"

type Page struct {
	ctx    context.Context
	path   string
	method string
	result any
	page   int
}

var _ PageContext[*Page] = (*Page)(nil)

func NewPage(page int) *Page {
	return &Page{
		page: page,
	}
}

func (p *Page) WithCtx(ctx context.Context) *Page {
	p.ctx = ctx
	return p
}

func (p *Page) WithPath(path string) *Page {
	p.path = path
	return p
}

func (p *Page) WithMethod(method string) *Page {
	p.method = method
	return p
}

func (p *Page) WithResult(result any) *Page {
	p.result = result
	return p
}

func (p *Page) WithPage(page int) *Page {
	p.page = page
	return p
}

func (p *Page) Ctx() context.Context {
	return p.ctx
}

func (p *Page) Path() string {
	return p.path
}

func (p *Page) Method() string {
	return p.method
}

func (p *Page) Result() any {
	return p.result
}

func (p *Page) Page() int {
	return p.page
}
