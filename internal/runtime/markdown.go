package runtime

import (
	"context"

	"github.com/a-h/templ"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render"
)

// markdown loads a markdown panel and builds its view. A failed Load fails that panel,
// not the page. A fenced code block is coloured as it is rendered, so the page needs nothing for it.
func (p *Program) markdown(ctx context.Context, req *Request, page *ir.Page, n *ir.Markdown) templ.Component {
	model, ok, refusal := loaded(p, ctx, page, ir.LoadMarkdown, "markdown", n.At, func() (any, error) { return n.Load(ctx) })
	if !ok {
		path, query := req.encode(page)
		return p.render.Markdown(render.LoadedMarkdown{Node: n, Failed: true, Refusal: refusal, Retry: p.render.PageHref(page, path, query)})
	}
	view := p.render.LoadedMarkdown(n, n.Content.Get(model))
	return p.render.Markdown(view)
}
