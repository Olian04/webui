package runtime

import (
	"context"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render"
)

// queryOf is what the table's view state in the address asks of it. A sort key
// the table did not declare is dropped, so a hand-edited address cannot make a
// loader sort by something it never offered.
func queryOf(n *ir.Table, raw map[string]string) ir.Query {
	return queryOver(n.ID, n.PageSize, n.Cursor, n.Columns, raw)
}

// queryOver is what the view state in the address asks of a panel named id, whose rows or items are shown by the fields: the page, the sort and the filters. A table's fields are its
// columns, and a panel of cards' are its headline, its facts and its badge.
func queryOver(id string, size int, cursor bool, fields []ir.Field, raw map[string]string) ir.Query {
	q := pageOf(id, size, cursor, raw)
	if cursor {
		// A cursor source has no filters. It may be sorted, but only the page that the source handed
		// out: the order of the rows in a window of the sequence.
		q.Sort, q.Descending = sortOf(id, fields, raw)
		return q
	}
	q.Filters = filtersOf(id, fields, raw)
	q.Ranges = rangesOf(id, fields, raw)
	q.Sort, q.Descending = sortOf(id, fields, raw)
	return q
}

// sortOf is the column the address sorts the table by, and whether it is descending. A
// column the table does not have is no sort.
func sortOf(id string, fields []ir.Field, raw map[string]string) (key string, desc bool) {
	key = raw[args.ViewKey(id, "sort")]
	if key == "" || !slices.ContainsFunc(fields, func(col ir.Field) bool { return col.Key == key && !col.NoSort }) {
		return "", false
	}
	return key, raw[args.ViewKey(id, "desc")] == "true"
}

// maxFilterChars bounds a typed filter: it is typed by a person.
const maxFilterChars = 200

// filtersOf reads the column filters in the address. A column with a fixed set
// of options keeps only the options it offers, so a hand-edited address cannot
// make a loader filter by a value nobody could choose; any other column keeps
// the text, trimmed. Empty filters are not there at all, so a table with none
// has a nil map.
func filtersOf(id string, fields []ir.Field, raw map[string]string) map[string][]string {
	var out map[string][]string
	for _, col := range fields {
		if col.Key == "" || col.NoFilter || col.Ranged() {
			continue
		}
		value := raw[args.FilterKey(id, col.Key)]
		if value == "" {
			continue
		}
		var kept []string
		switch {
		case col.OpenSet:
			// The values are whatever the rows hold, which the library filters, so any
			// value is safe to keep: one that no row has matches none.
			for v := range strings.SplitSeq(value, ir.ListSep) {
				if v != "" && !slices.Contains(kept, v) {
					kept = append(kept, v)
				}
			}
		case col.Options != nil:
			for v := range strings.SplitSeq(value, ir.ListSep) {
				if slices.Contains(col.Options, v) && !slices.Contains(kept, v) {
					kept = append(kept, v)
				}
			}
		default:
			if text := strings.TrimSpace(value); text != "" {
				if runes := []rune(text); len(runes) > maxFilterChars {
					text = string(runes[:maxFilterChars])
				}
				kept = []string{text}
			}
		}
		if len(kept) == 0 {
			continue
		}
		if out == nil {
			out = map[string][]string{}
		}
		out[col.Key] = kept
	}
	return out
}

// rangesOf reads the bounds on the numeric columns, which a table filters by
// range, not by text: "5" is not a way to ask for more than 5. A bound that is not a
// finite number is dropped, so a loader never compares against NaN or infinity.
func rangesOf(id string, fields []ir.Field, raw map[string]string) map[string]ir.Range {
	var out map[string]ir.Range
	for _, col := range fields {
		if col.Key == "" || col.NoFilter || !col.Ranged() {
			continue
		}
		loKey, hiKey := args.RangeKeys(id, col.Key)
		read := bound
		if col.Display == ir.DisplayTime {
			read = momentBound
		}
		r := ir.Range{Min: read(raw[loKey]), Max: read(raw[hiKey])}
		if r.Min == nil && r.Max == nil {
			continue
		}
		if out == nil {
			out = map[string]ir.Range{}
		}
		out[col.Key] = r
	}
	return out
}

// momentBound reads a bound on a moment, as the filter's date and time inputs write
// it, in UTC: "2026-10-09T11:27", with or without seconds, or a date alone. Unix
// seconds are taken as they are, so an address built by hand can carry them.
func momentBound(s string) *float64 {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			x := float64(t.Unix())
			return &x
		}
	}
	return bound(s)
}

func bound(s string) *float64 {
	x, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
		return nil
	}
	return &x
}

// table loads a table panel. A failed Load fails that panel, not the page: the
// rest of the screen is still current, and says so.
func (p *Program) table(ctx context.Context, req *Request, page *ir.Page, n *ir.Table) templ.Component {
	// A select column that reads its options has them as they are for this request: its filter offers them, and
	// keeps only them from the address. A source that fails fails the panel.
	resolved, err := resolve(p, ctx, page, n.ReadsOptions(), func() (*ir.Table, error) { return n.Resolved(ctx) })
	if err != nil {
		if ctx.Err() == nil {
			p.log.ErrorContext(ctx, "webui: the options of a table could not be read", "page", page.PathTemplate, "view", render.ViewID(n.At), "err", err)
		}
		view := render.LoadedTable{Node: n, Page: page, Failed: true}
		view.Path, view.Query = req.encode(page)
		return p.render.Table(view)
	}
	n = resolved
	view := render.LoadedTable{Node: n, Page: page, Q: queryOf(n, req.Raw)}
	view.Path, view.Query = req.encode(page)

	window, ok, refusal := loaded(p, ctx, page, ir.LoadTable, "table", n.At, func() (ir.Window, error) { return n.Load(ctx, view.Q) })
	if !ok {
		view.Failed, view.Refusal = true, refusal
		return p.render.Table(view)
	}
	rows := window.Rows
	view.Rows, view.Total, view.Options = rows, window.Total, window.Options
	view.Next = p.nextCursor(ctx, page, window.Next)
	view.Hrefs = p.rowHrefs(ctx, req, page, n, rows)
	view.Keys, view.Access, view.ActionHrefs = p.rowControls(ctx, req, page, n, rows)
	view.ClickRefused = p.clickRefused(ctx, page, n.Click, "a table", rows)
	view.BulkAccess = p.bulkGates(ctx, page, n, rows)
	return p.render.Table(view)
}

// rowHrefs resolves each row's destination through Open, so it is a real href
// with the mount prefix. A row whose link cannot be built has none, and is
// logged: it renders as an ordinary row rather than a dead link. So does a row
// whose destination page refuses the visitor, since a link they cannot follow is
// not offered, and that is asked of the page's Guard once for each row.
func (p *Program) rowHrefs(ctx context.Context, req *Request, page *ir.Page, n *ir.Table, rows []any) []string {
	return p.controlHrefs(ctx, req, page, n.Click, rows)
}

// controlHrefs is where a control leads for each row: through its Link, with the rules of linkHrefs, or at the address its External builds, which has been checked, and
// "" for a row that has none. An Action leads nowhere, and so has none.
func (p *Program) controlHrefs(ctx context.Context, req *Request, page *ir.Page, c *ir.Control, rows []any) []string {
	switch {
	case c != nil && c.Link != nil:
		return p.linkHrefs(ctx, req, page, c.Link, rows)
	case c != nil && c.External != nil:
		hrefs := make([]string, len(rows))
		for i, row := range rows {
			hrefs[i] = c.External(row)
		}
		return hrefs
	}
	return make([]string, len(rows))
}

// linkHrefs is each item's destination through link, for a table's rows and a list's items alike: the same rules, so that an item leads where a row does.
func (p *Program) linkHrefs(ctx context.Context, req *Request, page *ir.Page, link *ir.Link, rows []any) []string {
	hrefs := make([]string, len(rows))
	if link == nil {
		return hrefs
	}
	for i, row := range rows {
		href, err := p.open(link.Dest, link.Args(ctx, row), req.Address)
		if err != nil {
			p.log.ErrorContext(ctx, "webui: row link failed", "page", page.PathTemplate, "dest", link.Dest, "err", err)
			continue
		}
		if p.mayFollow(ctx, page, link, href) {
			hrefs[i] = href
		}
	}
	return hrefs
}

// clickRefused is, for a click that is an Action, whether this viewer may not click each row, item or day: the Action's Guard, run on it, as it will be on the POST. One it
// refuses is shown but does nothing, whichever error says so: it has no button to hide or to disable. what names the thing that is clicked, for the log.
func (p *Program) clickRefused(ctx context.Context, page *ir.Page, click *ir.Control, what string, subjects []any) []bool {
	if !click.Posts() || click.Action.Guard == nil {
		return nil
	}
	refused := make([]bool, len(subjects))
	for i, subject := range subjects {
		refused[i] = !p.accessOf(ctx, page, "the click on "+what, func() error { return click.Action.Guard(ctx, subject) }).Open()
	}
	return refused
}

// rowControls names each row, and says what each of its controls is for this viewer, and where each one that leads somewhere leads. The same Guard that
// decides an action's button authorises the POST, so there is no second authorisation rule to keep in sync. A link is drawn when the visitor may open its page,
// as for a click on a row; an address has no Guard. The access are by the position that a control was declared at, whether it is drawn or not, since that is
// what its button posts. A row has a key when the table has a Key, which a table that posts must.
func (p *Program) rowControls(ctx context.Context, req *Request, page *ir.Page, n *ir.Table, rows []any) ([]string, [][]render.Access, [][]string) {
	keys := keysOf(n.Key, rows)
	access, hrefs := p.controlAccess(ctx, req, page, n.Actions, rows)
	return keys, access, hrefs
}

// keysOf is the identity of each row, nil when there is no Key.
func keysOf(key func(any) string, rows []any) []string {
	if key == nil {
		return nil
	}
	keys := make([]string, len(rows))
	for i, row := range rows {
		keys[i] = key(row)
	}
	return keys
}

// controlAccess is what each of the controls of a table's rows or a panel's items is for each row, and where each that leads somewhere leads: by row, then by the control as it was declared.
func (p *Program) controlAccess(ctx context.Context, req *Request, page *ir.Page, controls []*ir.Control, rows []any) ([][]render.Access, [][]string) {
	if len(controls) == 0 {
		return nil, nil
	}
	access := make([][]render.Access, len(rows))
	hrefs := make([][]string, len(rows))
	for i := range rows {
		access[i] = make([]render.Access, len(controls))
		hrefs[i] = make([]string, len(controls))
	}
	for a, control := range controls {
		if act := control.Action; act != nil {
			for i, row := range rows {
				if act.Guard != nil {
					access[i][a] = p.accessOf(ctx, page, "the action "+strconv.Quote(act.Label), func() error { return act.Guard(ctx, row) })
				}
			}
			continue
		}
		for i, href := range p.controlHrefs(ctx, req, page, control, rows) {
			hrefs[i][a] = href
			access[i][a] = render.Access{Hidden: href == ""} // a link that cannot be followed, or an address that is none, is not drawn
		}
	}
	return access, hrefs
}

// bulkGates says what each bulk action is for this viewer. Its Guard takes a selection, which does not exist
// until the visitor has made one, so it is asked of each row of the window as a selection of that one row, and
// the action is drawn if any of them is accepted. If every one is refused it is disabled, with the message of the
// first that said so, when one did, and is otherwise not drawn. A table with no rows has nothing to select, and none is drawn.
func (p *Program) bulkGates(ctx context.Context, page *ir.Page, n *ir.Table, rows []any) []render.Access {
	if len(n.Bulk) == 0 {
		return nil
	}
	access := make([]render.Access, len(n.Bulk))
	for b, act := range n.Bulk {
		access[b] = render.Access{Hidden: true}
		for _, row := range rows {
			var g render.Access
			if act.Guard != nil {
				g = p.accessOf(ctx, page, "the bulk action "+strconv.Quote(act.Label), func() error { return act.Guard(ctx, []any{row}) })
			}
			if g.Open() {
				access[b] = g
				break
			}
			if access[b].Hidden && g.Drawn() {
				access[b] = g // the first that is disabled, if no row is accepted
			}
		}
	}
	return access
}
