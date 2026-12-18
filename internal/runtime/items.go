package runtime

import (
	"context"

	"github.com/a-h/templ"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render"
)

// items loads the page of items of a panel that the address asks for and builds its view, which pages as a table does. A failed Load fails that panel, not the page.
func (p *Program) items(ctx context.Context, req *Request, page *ir.Page, n *ir.Items) templ.Component {
	kind := ir.LoadCards
	view := render.LoadedItems{Node: n, Page: page, Q: pageOf(n.ID, n.PageSize, n.Feed, req.Raw)}
	view.Path, view.Query = req.encode(page)
	window, ok, refusal := loaded(p, ctx, page, kind, kind, n.At, func() (ir.Window, error) { return n.Load(ctx, view.Q) })
	if !ok {
		view.Failed, view.Refusal = true, refusal
		return p.render.Items(view)
	}
	rows := window.Rows
	view.Rows, view.Total = rows, window.Total
	view.Next = p.nextCursor(ctx, page, window.Next)
	view.Hrefs = p.controlHrefs(ctx, req, page, n.Click, rows)
	if n.Click.Posts() && n.Key != nil {
		view.Keys = make([]string, len(rows))
		for i, row := range rows {
			view.Keys[i] = n.Key(row)
		}
		view.ClickRefused = p.clickRefused(ctx, page, n.Click, "an item", rows)
	}
	return p.render.Items(view)
}
