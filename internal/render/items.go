package render

import (
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/Olian04/webui/internal/args"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/markdown"
	c "github.com/Olian04/webui/internal/render/templates/components"
)

// LoadedItems is a page of items with its items loaded. The runtime fills it.
type LoadedItems struct {
	Node *ir.Items
	Page *ir.Page

	// Path and Query are the address the page is at, so that a link to another page is the same address with the page changed.
	Path  map[string]string
	Query map[string]string

	// Rows are the items of the page, Q the window that was loaded, and Total how many there are in all (below zero when the source does not say). Next is, for a cursor source, the cursor
	// of the page after this one, "" for none.
	Rows  []any
	Q     ir.Query
	Total int
	Next  string

	// Pages is how many pages of a feed are shown, and More whether there are older ones to load; both are for a feed alone.
	Pages int
	More  bool

	// Options is, for each open-set field by Key, the values its items hold: what its filter offers.
	Options map[string][]string

	// Hrefs is where each item leads, in the app or on another site, "" for one that leads nowhere or that the visitor may not follow.
	Hrefs []string

	// Keys is each item's identity, and ClickRefused whether this viewer may not click it, for a list whose click is an Action; both are empty for any other. Keys are also there for a list that
	// has an action of its own for each item.
	Keys         []string
	ClickRefused []bool

	// Access is what each item's action is for this viewer, by item then control as they were declared, and ActionHrefs where each leads, "" for an action, which posts, and for a link that
	// leads nowhere for this viewer. Both are empty for a list that has no actions.
	Access      [][]Access
	ActionHrefs [][]string

	Failed  bool // Load failed: the panel says so, the page stands
	Refusal *ir.Refusal
}

func (v LoadedItems) queried() queried {
	return queried{ID: v.Node.ID, At: v.Node.At, Page: v.Page, Path: v.Path, Query: v.Query, Q: v.Q, Options: v.Options}
}

// paged is the items as their pager sees them.
func (v LoadedItems) paged() pageView {
	return pageView{ID: v.Node.ID, Page: v.Page, Path: v.Path, Query: v.Query, Cursor: v.Node.Cursor, Size: v.Node.PageSize, Rows: len(v.Rows), Total: v.Total, Q: v.Q, Next: v.Next, Label: v.label()}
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
func (v LoadedItems) posts() bool {
	if len(v.Keys) != len(v.Rows) {
		return false
	}
	return v.Node.Click.Posts() || slices.ContainsFunc(v.Node.Actions, (*ir.Control).Posts)
}

// access is what item i's action is for this viewer: not drawn, disabled, or as it is.
func (v LoadedItems) access(i, action int) Access {
	if i < len(v.Access) && action < len(v.Access[i]) {
		return v.Access[i][action]
	}
	return Access{}
}

// actionHref is where item i's control leads, "" for one that posts.
func (v LoadedItems) actionHref(i, action int) string {
	if i < len(v.ActionHrefs) && action < len(v.ActionHrefs[i]) {
		return v.ActionHrefs[i][action]
	}
	return ""
}

// hasActions is whether item i has a button drawn at its foot.
func (v LoadedItems) hasActions(i int) bool {
	for a := range v.Node.Actions {
		if v.access(i, a).Drawn() {
			return true
		}
	}
	return false
}

// clicks is whether item i runs the list's action when its headline is clicked.
func (v LoadedItems) clicks(i int) bool {
	return v.Node.Click.Posts() && v.posts() && (i >= len(v.ClickRefused) || !v.ClickRefused[i])
}

// href is where item i leads, "" for none.
func (v LoadedItems) href(i int) string {
	if i < len(v.Hrefs) {
		return v.Hrefs[i]
	}
	return ""
}

// label is what the panel is called when it has no title, for the pager's words.
func (v LoadedItems) label() string {
	if v.Node.Title != "" {
		return v.Node.Title
	}
	if v.Node.Sequence {
		return "Feed"
	}
	return "Cards"
}

// queryView is the control that sorts and filters a panel of cards: one popover in its head, with a link for each field that it can be sorted by and the inputs of each filter, which
// are one form. The fields are the ones that a table has for columns, by the same rules.
type queryView struct {
	Sorts   []sortOption
	Filters []filterView

	// FormID is the id of the form that the filters' inputs belong to, which is drawn beside the popover and not in it (see filterForm), and Action and Carry are what it submits to and keeps.
	FormID string
	Action string
	Carry  []carried

	// Clear is the address without any of the filters, "" when none is set, and On how many are.
	Clear string
	On    int
}

// sortOption is one way to sort: the link that sorts by a field, and which way it is sorted by now.
type sortOption struct {
	Label string
	Href  string
	Dir   c.SortDir
}

// summary is what the popover's button is called: that it sorts and filters, and how many filters are on, which the number beside it says to the eye.
func (q *queryView) summary() string {
	switch q.On {
	case 0:
		return "Sort and filter"
	case 1:
		return "Sort and filter (1 filter on)"
	}
	return "Sort and filter (" + strconv.Itoa(q.On) + " filters on)"
}

// query is the panel's control for sorting and filtering, nil when there is nothing to offer: the panel failed, or none of what it shows can be sorted or filtered by.
func (r *Renderer) query(v LoadedItems) *queryView {
	if v.Failed {
		return nil
	}
	at := v.queried()
	q := &queryView{FormID: fieldID(v.Node.At, "query")}
	var gone []string // the address parameters that the filters own
	for _, f := range v.Node.Queryable() {
		if f.Key == "" {
			continue
		}
		if !f.NoSort {
			href, dir := r.sortLink(at, f.Key)
			q.Sorts = append(q.Sorts, sortOption{Label: f.Label, Href: href, Dir: dir})
		}
		if f.NoFilter || v.Node.Cursor { // a cursor source is one sequence, which there is nothing to filter
			continue
		}
		fv := r.filter(at, f)
		fv.FormID = q.FormID
		if fv.Numeric {
			gone = append(gone, fv.MinKey, fv.MaxKey)
		} else {
			gone = append(gone, fv.Key)
		}
		if fv.On {
			q.On++
		}
		q.Filters = append(q.Filters, fv)
	}
	if len(q.Sorts)+len(q.Filters) == 0 {
		return nil
	}
	q.Action = r.PageHref(v.Page, v.Path, nil)
	q.Carry = carry(v.Query, gone...)
	if q.On > 0 {
		q.Clear = r.PageHref(v.Page, v.Path, without(v.Query, gone...))
	}
	return q
}

// feedEntry is what a feed draws next: an item, by its place among the loaded rows, or the rule of a day, which has the day as it is read and as a machine reads it.
type feedEntry struct {
	Index int
	Day   string
	Date  string
}

// feedEntries is what a feed draws, in the order it draws it. A Load gives the latest first; a feed whose newest is on top shows them as they are, and any other shows them reversed, so
// that the newest is last. A day's rule is drawn before the first item of the day in that order, so that it heads its day either way; an item with no time has none, and does not end a day.
func (r *Renderer) feedEntries(v LoadedItems) []feedEntry {
	n := len(v.Rows)
	out := make([]feedEntry, 0, n)
	last := ""
	for k := 0; k < n; k++ {
		i := k
		if !v.Node.NewestAtTop {
			i = n - 1 - k
		}
		if v.Node.DaySeparators && v.Node.Time != nil && v.Node.Time.Num != nil {
			if sec := v.Node.Time.Num(v.Rows[i]); !math.IsInf(sec, 0) && !math.IsNaN(sec) {
				day := time.Unix(int64(sec), 0).UTC()
				if key := day.Format("2006-01-02"); key != last {
					last = key
					out = append(out, feedEntry{Day: key, Date: day.Format("Monday, 2 January 2006")})
				}
			}
		}
		out = append(out, feedEntry{Index: i})
	}
	return out
}

// feedList is the box of a feed: the end that is live, the name that a reader of it hears, and the link to older items when there are some.
func (r *Renderer) feedList(v LoadedItems) c.FeedListProps {
	p := c.FeedListProps{Label: v.label(), Live: "bottom", EarlierAtTop: !v.Node.NewestAtTop}
	if v.Node.NewestAtTop {
		p.Live = "top"
	}
	if v.More {
		p.Earlier = r.feedEarlier(r.hrefAt(v.Page, v.Path, v.Query, map[string]string{args.ViewKey(v.Node.ID, "pages"): strconv.Itoa(v.Pages + 1)}))
	}
	return p
}
