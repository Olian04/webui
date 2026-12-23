package runtime

import (
	"context"
	"slices"
	"strconv"

	"github.com/a-h/templ"

	"github.com/Olian04/webui/internal/args"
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
	load := func() (ir.Window, error) { return n.Load(ctx, view.Q) }
	if n.Sequence {
		// A feed is not paged but grown: it shows the first page and, for each time "Load earlier" was followed, the one after it, so what the address holds is how many pages it shows.
		view.Pages = pagesOf(n.ID, req.Raw)
		view.Q.Offset, view.Q.After, view.Q.Start, view.Q.Back = 0, "", 1, nil
		load = func() (ir.Window, error) { return loadPages(ctx, n, view.Q, view.Pages) }
	}
	window, ok, refusal := loaded(p, ctx, page, kind, kind, n.At, load)
	if !ok {
		view.Failed, view.Refusal = true, refusal
		return p.render.Items(view)
	}
	rows := window.Rows
	view.Rows, view.Total, view.Options = rows, window.Total, window.Options
	view.Next = p.nextCursor(ctx, page, window.Next)
	if n.Sequence {
		view.More = view.Pages < maxFeedPages && view.Next != "" ||
			view.Pages < maxFeedPages && (!n.Cursor && (window.Total >= 0 && len(rows) < window.Total || window.Total < 0 && len(rows) >= view.Pages*n.PageSize))
	}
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

// maxFeedPages is how many pages a feed shows at most: each is a call of its Loader on every request that draws the panel, which a poll makes again and again.
const maxFeedPages = 20

// pagesOf is how many pages of a feed the address asks to see: one when it does not say, and no more than maxFeedPages.
func pagesOf(id string, raw map[string]string) int {
	n, err := strconv.Atoi(raw[args.ViewKey(id, "pages")])
	if err != nil || n < 1 {
		return 1
	}
	return min(n, maxFeedPages)
}

// loadPages is the first pages of a feed as one window: a source that pages by offset is asked for all of them at once, and a cursor source for one page after the other, from the first,
// following the cursor each page gave. It stops at the end of the sequence.
func loadPages(ctx context.Context, n *ir.Items, q ir.Query, pages int) (ir.Window, error) {
	if !n.Cursor {
		q.Limit = pages * n.PageSize
		return n.Load(ctx, q)
	}
	var all ir.Window
	for i := 0; i < pages; i++ {
		w, err := n.Load(ctx, q)
		if err != nil {
			return ir.Window{}, err
		}
		all.Rows = append(all.Rows, w.Rows...)
		if i == 0 {
			all.Options = w.Options
		}
		all.Next = w.Next
		if w.Next == "" || len(w.Next) > maxCursor {
			break
		}
		q.After = w.Next
	}
	all.Total = -1
	return all, nil
}
