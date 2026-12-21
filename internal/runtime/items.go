package runtime

import (
	"context"
	"slices"

	"github.com/a-h/templ"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render"
)

// items loads the page of items of a panel that the address asks for and builds its view, which pages as a table does. A failed Load fails that panel, not the page.
func (p *Program) items(ctx context.Context, req *Request, page *ir.Page, n *ir.Items) templ.Component {
	kind := n.LoadKind()
	// A select that reads its choices has them as they are for this request: its filter offers them, and keeps only them from the address.
	resolved, err := resolve(p, ctx, page, n.ReadsOptions(), func() (*ir.Items, error) { return n.Resolved(ctx) })
	if err != nil {
		if ctx.Err() == nil {
			p.log.ErrorContext(ctx, "webui: the options of a list of items could not be read", "page", page.PathTemplate, "view", render.ViewID(n.At), "err", err)
		}
		view := render.LoadedItems{Node: n, Page: page, Failed: true}
		view.Path, view.Query = req.encode(page)
		return p.render.Items(view)
	}
	n = resolved
	view := render.LoadedItems{Node: n, Page: page, Q: queryOver(n.ID, n.PageSize, n.Cursor, n.Queryable(), req.Raw)}
	view.Path, view.Query = req.encode(page)
	window, ok, refusal := loaded(p, ctx, page, kind, kind, n.At, func() (ir.Window, error) { return n.Load(ctx, view.Q) })
	if !ok {
		view.Failed, view.Refusal = true, refusal
		return p.render.Items(view)
	}
	rows := window.Rows
	view.Rows, view.Total, view.Options = rows, window.Total, window.Options
	view.Next = p.nextCursor(ctx, page, window.Next)
	view.Hrefs = p.controlHrefs(ctx, req, page, n.Click, rows)
	if n.Key != nil && (n.Click.Posts() || slices.ContainsFunc(n.Actions, (*ir.Control).Posts)) {
		view.Keys = keysOf(n.Key, rows)
	}
	if n.Click.Posts() && n.Key != nil {
		view.ClickRefused = p.clickRefused(ctx, page, n.Click, "an item", rows)
	}
	view.Access, view.ActionHrefs = p.controlAccess(ctx, req, page, n.Actions, rows)
	return p.render.Items(view)
}
