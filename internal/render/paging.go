package render

import (
	"maps"
	"strconv"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
	c "github.com/Olian04/webui/internal/render/templates/components"
)

// pageView is what the pager of a view with a Loader needs to know of it: where it is, which page it shows and how the source pages. A table and a list of cards page the same way, so the
// links of the pager and its footer are made here once, from this.
type pageView struct {
	ID   string
	Page *ir.Page

	// Path and Query are the address the page is at, so that a link to another page is the same address with the page changed.
	Path, Query map[string]string

	// Cursor says the source pages by a cursor, which has no offset and no total.
	Cursor bool

	// Size is how many rows a page holds, and Rows how many this one has.
	Size, Rows int

	// Total is how many rows there are in all, below zero when the source does not say. Q is the window that was loaded, and Next the cursor of the page after it, for a cursor source.
	Total int
	Q     ir.Query
	Next  string

	// Label is what the view is called, which names its pager.
	Label string
}

// hrefAt is an address of a page with some of its view state changed: the keys in drop are removed and those in set are written, and the rest, the page's arguments and every other view's
// state, stays.
func (r *Renderer) hrefAt(page *ir.Page, path, query, set map[string]string, drop ...string) string {
	q := maps.Clone(query)
	if q == nil {
		q = map[string]string{}
	}
	for _, k := range drop {
		delete(q, k)
	}
	maps.Copy(q, set)
	return r.PageHref(page, path, q)
}

// pagerLinks are the previous and next addresses; "" means there is none.
func (r *Renderer) pagerLinks(p pageView) (prev, next string) {
	offsetKey := args.ViewKey(p.ID, "offset")
	at := func(offset int) string {
		if offset > 0 {
			return r.hrefAt(p.Page, p.Path, p.Query, map[string]string{offsetKey: strconv.Itoa(offset)})
		}
		return r.hrefAt(p.Page, p.Path, p.Query, nil, offsetKey)
	}
	if p.Q.Offset > 0 {
		prev = at(max(p.Q.Offset-p.Size, 0))
	}
	more := p.Rows >= p.Size // total unknown: a full page might have a successor
	if p.Total >= 0 {
		more = p.Q.Offset+p.Rows < p.Total
	}
	if more && p.Rows > 0 {
		next = at(p.Q.Offset + p.Size)
	}
	return prev, next
}

// cursorLinks are the addresses of a cursor source's first page, of the one before this, and of the one after. The cursor is a parameter of the address, with the number of the page's first row and the
// pages before it, so the first page has none of them.
func (r *Renderer) cursorLinks(p pageView) (first, prev, next string) {
	id := p.ID
	after, row, back := args.ViewKey(id, "after"), args.RowKey(id), args.BackKey(id)
	// at is this view's address at a page, with the pages before it.
	at := func(m ir.Mark, trail []ir.Mark) string {
		set := map[string]string{}
		if m.After != "" {
			set[after] = m.After
			if m.Start > 0 {
				set[row] = strconv.Itoa(m.Start)
			}
			if len(trail) > 0 {
				set[back] = args.EncodeTrail(trail)
			}
		}
		return r.hrefAt(p.Page, p.Path, p.Query, set, after, row, back)
	}
	if p.Q.After != "" {
		first = at(ir.Mark{}, nil)
	}
	if n := len(p.Q.Back); n > 0 {
		prev = at(p.Q.Back[n-1], p.Q.Back[:n-1])
	}
	if p.Next != "" {
		start := 0
		if p.Q.Start > 0 {
			start = p.Q.Start + p.Rows
		}
		next = at(ir.Mark{Start: start, After: p.Next}, args.PushMark(id, p.Q.Back, ir.Mark{Start: p.Q.Start, After: p.Q.After}))
	}
	return first, prev, next
}

// pagerProps is the footer of a view paged by offset: the range it shows, and the links to the pages on either side.
func (r *Renderer) pagerProps(p pageView) c.PagerProps {
	prev, next := r.pagerLinks(p)
	props := c.PagerProps{Label: p.Label, Offset: p.Q.Offset, Size: p.Size, Total: p.Total, PrevHref: prev, NextHref: next}
	if p.Total < 0 {
		props.Size = p.Rows // the range ends at the last row there is
		if p.Rows == 0 {
			props.Total = 0
		}
	}
	return props
}

// cursorPagerProps is the footer of a view paged by a cursor: how many rows there are on the page and which, and the links to the first page and to those on either side.
func (r *Renderer) cursorPagerProps(p pageView) c.CursorPagerProps {
	first, prev, next := r.cursorLinks(p)
	return c.CursorPagerProps{Label: p.Label, Rows: p.Rows, Start: p.Q.Start, FirstHref: first, PrevHref: prev, NextHref: next}
}

// firstPageHref is the address of a view's first page, "" when it is at it: where to go from a page that is past the end.
func (r *Renderer) firstPageHref(p pageView) string {
	id := p.ID
	if p.Q.Offset == 0 && p.Q.After == "" {
		return ""
	}
	return r.hrefAt(p.Page, p.Path, p.Query, nil, args.ViewKey(id, "offset"), args.ViewKey(id, "after"), args.RowKey(id), args.BackKey(id))
}
