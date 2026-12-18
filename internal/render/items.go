package render

import (
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/markdown"
)

// LoadedItems is a page of items with its items loaded. The runtime fills it.
type LoadedItems struct {
	Node *ir.Items
	Page *ir.Page

	// Path and Query are the address the page is at, so that a link to another page is the same address with the page changed.
	Path  map[string]string
	Query map[string]string

	// Rows are the items of the page, Q the window that was loaded, and Total how many there are in all (below zero when the source does not say). Next is, for a feed, the cursor
	// of the page after this one, "" for none.
	Rows  []any
	Q     ir.Query
	Total int
	Next  string

	// Hrefs is where each item leads, in the app or on another site, "" for one that leads nowhere or that the visitor may not follow.
	Hrefs []string

	// Keys is each item's identity, and ClickRefused whether this viewer may not click it, for a list whose click is an Action; both are empty for any other.
	Keys         []string
	ClickRefused []bool

	Failed  bool // Load failed: the panel says so, the page stands
	Refusal *ir.Refusal
}

// paged is the items as their pager sees them.
func (v LoadedItems) paged() pageView {
	return pageView{ID: v.Node.ID, Page: v.Page, Path: v.Path, Query: v.Query, Feed: v.Node.Feed, Size: v.Node.PageSize, Rows: len(v.Rows), Total: v.Total, Q: v.Q, Next: v.Next, Label: v.label()}
}

// picture is the address an item's picture is drawn from, "" for none: the one the source gave, if the page may fetch it. A picture from anywhere else, or one that a
// browser would read differently from a parser, is not drawn, and the item has none, as an item with none has not.
func picture(n *ir.Items, row any) string {
	if n.Image == nil || n.Image.Get == nil {
		return ""
	}
	src, ok := markdown.Picture(n.Image.Get(row), n.TrustedOrigins)
	if !ok {
		return ""
	}
	return src
}

// isExternal is whether an item leads to another site, which opens in a tab of its own.
func (v LoadedItems) isExternal() bool { return v.Node.Click != nil && v.Node.Click.External != nil }

// posts is whether a click on an item is an action, and so the list is a form.
func (v LoadedItems) posts() bool { return v.Node.Click.Posts() && len(v.Keys) == len(v.Rows) }

// clicks is whether item i runs the list's action when its headline is clicked.
func (v LoadedItems) clicks(i int) bool {
	return v.posts() && (i >= len(v.ClickRefused) || !v.ClickRefused[i])
}

// href is where item i leads, "" for none.
func (v LoadedItems) href(i int) string {
	if i < len(v.Hrefs) {
		return v.Hrefs[i]
	}
	return ""
}

// label is what the list is called, for a reader who is told that a row of cards scrolls.
func (v LoadedItems) label() string {
	if v.Node.Title != "" {
		return v.Node.Title
	}
	return "Cards"
}
