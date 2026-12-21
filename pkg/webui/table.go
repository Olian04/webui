package webui

import (
	"fmt"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
)

// Table is a panel that lists rows of a model M, one row to a line.
//
// Every column header sorts the table and has a filter beside it, as far as the Loader does it: a RowsLoader sorts and filters every column, a PagedLoader the columns it
// lists (SortBy and FilterBy), and a CursorLoader sorts the page and filters nothing. A column that is left out has no link or no menu in its header, and an address that asks for
// one is ignored, so [PagedQuery] never carries it. A [Secret] is always left out. Where the rows
// come from is Rows, Load or Cursor, one of the three. Rows suits a set small enough to
// list in full. Load and Cursor suit a set too large for that, which the source pages:
// Load when it pages by offset and can sort and filter on request, and Cursor when it
// pages by a cursor, which continues one sequence and so cannot be sorted or filtered
// by the library.
//
// A table keeps its sort, filters and page in the address, so a copied link shows
// the same view. Each of those parameters starts with the table's name, which is
// its ID, or its Title in lower case with dashes when it has no ID: a table titled "Devices" uses
// "devices.sort", "devices.desc", "devices.offset" and so on, and a table with no
// Title is called "table". When two tables on one page would have the same name, the
// later one gets a number, as in "devices-2"; a table with an ID keeps it, and the
// others give way. The panels of a [Tabs] are never shown
// together, so tables in different panels may share a name, and then share their
// state. The library owns these parameters; the page's argument struct never sees
// them.
type Table[M any] struct {
	// Title is the panel's heading.
	Title string

	// ID names the panel's view state in the address ("devices.sort"): the title in lower case with dashes when it is empty, so rewording the title moves every
	// address that has its state; set an ID to keep them where they are. It is lower-case letters, digits and single dashes, and no other panel of the page
	// has it (two panels of one Tabs may, as only one is on screen).
	ID string

	// Description is a description, shown in a popover from an information icon beside
	// the title.
	Description string

	// HeadActions are buttons and links in the panel's head, at the right of its title, for the panel as a whole: an [Action] or a [Link] of [NoArgs], as in a
	// [Toolbar], and with the same Guard, Confirm and Role. They are not a menu: each is drawn, and an app that has more than a few has a Toolbar.
	HeadActions []ToolbarItem

	// Loader is where the rows come from, and how much of the work the library does: a [RowsLoader] hands over every row and lets the library filter, sort and
	// page them, a [PagedLoader] pages by offset and filters and sorts itself, and a [CursorLoader] pages by a cursor, which continues one sequence and so cannot be sorted or filtered
	// by the library. A table has one, and exactly one.
	Loader Loader[M]

	// Export puts two links in the table's footer, CSV and JSON, that download its rows.
	// The file holds every row the table's sort and filters keep (a cursor source has no filters, and
	// its sort is of a page, so a cursor source's file is in the source's own order), not only the page on
	// screen, and the columns it shows, with their Labels as the header: no row actions
	// and no row links. A table does not export unless it says so, since it is a way to take
	// all of the rows at once.
	//
	// Rows exports every row. A Load table is asked for them a batch at a time, from
	// Offset 0, until it returns an empty window or the Total is reached, and a CursorLoader is
	// followed from its first page to its last, so a source that pages must not repeat rows
	// when it is asked for the next. An export is cut at 100,000 rows, and the footer of a table that may have more says so beside the export links
	// (when its Total is more than that, or is not known). An export also stops when the source hands out the same batch again, as one
	// that ignores Offset does when it has no Total, which is logged. It runs the page's Guard, as any
	// request for the page does.
	//
	// A CSV cell is the text the table shows, except that a number is written as a number,
	// a [Select] as the labels of its values joined by "; ", and an address as the address, and a text that a spreadsheet would run as a formula,
	// one that starts with =, +, -, @, a tab or a carriage return, is written with a quote
	// before it. JSON is a list with an object for each row, keyed by the Labels in the
	// columns' order, where a number is a number, a moment is an RFC 3339 time in UTC (or
	// null when there is none), a [Select] is the list of its values, and anything else is a
	// string.
	Export bool

	// Key identifies a row, such as by its ID. It is required when the table has an
	// [Action] among its Actions or its RowClick, or BulkActions, because a request names
	// rows by identity, never by position. A table whose controls only lead somewhere, which
	// post nothing, needs none.
	Key func(M) string

	// RowClick makes each row clickable: a [Link] to another page, an [Href] to an address, or an [Action]
	// for what neither can do.
	//
	// A Link or an Href is a real anchor, so middle-click, open-in-new-tab and the keyboard
	// work (an Href opens in a tab of its own, as any link to another site does). It suits a row
	// that always leads to the same kind of place. An Action is handed the row and may decide
	// where to go from it, with [Outcome.Then], such as to a folder page or an object page, or
	// change something. It is a POST, so it cannot be opened in a new tab, and it needs Key. A
	// row its Guard refuses does nothing, and a row whose Link leads to a page that refuses the
	// visitor is a plain row, which asks that page's Guard once for each row. The Label, Role and
	// Confirm of a click on a row are not drawn, there being no button, and a Confirm is refused.
	RowClick Control[M]

	// Actions render as a control per row, in a column of its own: an [Action] is a button that
	// posts, and a [Link] or an [Href] is a button that leads somewhere, such as an "Edit" that
	// opens the row's page. Each needs a Label. A row for whom an action's Guard returns an
	// error has no button for it, and [Disabled] draws it disabled, with its message; a row
	// whose Link leads to a page that refuses the visitor has none for it. The column of controls is
	// there when a row of the page on screen has one drawn.
	Actions []Control[M]

	// BulkActions render in a selection bar above the table, which then has a
	// checkbox column. Their subject is the selected rows. When the table is drawn the
	// action's Guard is asked of each row as a selection of one, and the button is drawn if
	// it accepts any: a bulk Guard must accept a selection of one. With no bulk action
	// drawn, there is no bar and no checkbox column.
	BulkActions []Action[[]M]

	// Columns are the table's columns, in order. A column is known by its Label,
	// which the address uses to name it, so labels must differ; a [PagedLoader] is asked about a column by its accessor.
	Columns []Accessor[M]
}

// ASSERT: Table implements View
var _ View = Table[struct{}]{}

func (t Table[M]) validateView(v *viewValidator) {
	validateHeadActions(v, "Table", t.HeadActions)
	v.claimViewID("Table", t.ID)
	if t.Loader == nil {
		v.add(ErrMissing, "a Table has no Loader", "Set Loader to a RowsLoader, which lists every row and lets the library filter, sort and page; a PagedLoader, which does that itself; or a CursorLoader, for a source paged by a cursor.")
	} else {
		t.Loader.validateLoader(v, "Table.Loader")
		if sortBy, filterBy, declared := t.Loader.handles(); declared {
			validateHandled(v, "Table.Loader.SortBy", "a column of the table", sortBy, t.Columns)
			validateHandled(v, "Table.Loader.FilterBy", "a column of the table", filterBy, t.Columns)
		}
	}
	validateAccessors(v, t.Columns, accessorSite{where: "Table.Columns", rowClick: t.RowClick != nil})

	// Every column is sortable and filterable, and is named for that in the address by its ID, or by its label when it has none, so the names must
	// tell the columns apart.
	names := map[string]string{}
	for _, c := range t.Columns {
		label := labelOf[M](c)
		if label == "" {
			continue // Compile said so already, or it is a Group
		}
		if k := c.meta().ID; k != "" {
			if err := args.ValidID(k); err != nil {
				v.addCause(ErrInvalid, err, fmt.Sprintf("Table.Columns: the ID %q of the column %q is not valid: %v", k, label, err),
					"An ID is lower-case letters, digits and single dashes, such as \"last-seen\".")
				continue
			}
		}
		name := keyOf(c)
		switch other, taken := names[name]; {
		case name == "":
			v.add(ErrInvalid, fmt.Sprintf("Table.Columns: the label %q has no letters or digits to name the column by", label),
				"Set ID on the column, such as ID: \"size\", or use a label with a letter or digit in it.")
		case taken:
			v.add(ErrDuplicate, fmt.Sprintf("Table.Columns: the columns %q and %q have the same name, %q", other, label, name),
				"Set ID on one of them (or reword a label): a column is named by its ID, or by its label in lower case.")
		default:
			names[name] = label
		}
	}

	posts := len(t.BulkActions) > 0 || (t.RowClick != nil && t.RowClick.posts())
	posts = validateRowActions(v, "Table", t.Actions) || posts
	if posts && t.Key == nil {
		v.add(ErrConflict, "a Table declares actions but no Key", "Set Key to return a stable identity for a row, such as its ID.")
	}
	for i, a := range t.BulkActions {
		validateAction(v, fmt.Sprintf("Table.BulkActions[%d]", i), a, true)
	}
	if t.RowClick != nil {
		t.RowClick.validateControl(v, "Table.RowClick", slotClick)
	}
}

// validateRowActions checks the controls that a view offers for each of its rows or items, a table's Actions and a card's: each is declared, and a button or a link with a label.
// It says whether one of them posts, and so needs a Key.
func validateRowActions[M any](v *viewValidator, what string, actions []Control[M]) (posts bool) {
	for i, a := range actions {
		at := fmt.Sprintf("%s.Actions[%d]", what, i)
		if a == nil {
			v.add(ErrNil, at+" is nil", "Remove it or declare a control.")
			continue
		}
		posts = posts || a.posts()
		a.validateControl(v, at, slotButton)
	}
	return posts
}

// lowerRowActions is the controls of validateRowActions, in the order they were declared, which is the position that a button posts.
func lowerRowActions[M any](actions []Control[M]) []*ir.Control {
	var out []*ir.Control
	for _, a := range actions {
		if a != nil {
			out = append(out, a.lowerControl())
		}
	}
	return out
}

// validateHandled checks the columns that a loader says it sorts or filters by: each is a column of the table, once, and not one that is never sorted or filtered, which is a Secret. Columns
// are matched as the address names them, by their ID or their label.
func validateHandled[M any](v *viewValidator, at, noun string, listed, columns []Accessor[M]) {
	byKey := map[string]Accessor[M]{}
	for _, c := range columns {
		if c != nil {
			if l := c.label(); l != "" {
				byKey[keyOf(c)] = c
			}
		}
	}
	seen := map[string]bool{}
	for i, a := range listed {
		here := fmt.Sprintf("%s[%d]", at, i)
		if a == nil {
			v.add(ErrNil, here+" is nil", "Remove it, or list a column of the table.")
			continue
		}
		key := keyOf(a)
		col, ok := byKey[key]
		switch {
		case a.label() == "" || !ok:
			v.add(ErrUnknown, fmt.Sprintf("%s, %q, is not %s", here, a.label(), noun), "List the accessors that the panel shows; a loader can only handle what is shown.")
		case seen[key]:
			v.add(ErrDuplicate, fmt.Sprintf("%s, %q, is listed twice", here, a.label()), "Remove one: a column is handled once.")
		case col.meta().NoSort && col.meta().NoFilter:
			v.add(ErrConflict, fmt.Sprintf("%s, %q, is a Secret, which is never sorted or filtered", here, a.label()), "Remove it from the list: a Secret is shown as a mask, and has nothing to order or search by.")
		}
		seen[key] = true
	}
}

// restrictToLoader turns off the sort and the filter of the fields that a loader which does the work itself did not say it handles: such a source offers a sort and a filter by the
// columns that it listed, and by no other. A loader that leaves the work to the library, which sorts and filters by every field, turns nothing off.
func restrictToLoader[M any](fields []ir.Field, loader Loader[M]) {
	sortBy, filterBy, declared := loader.handles()
	if !declared {
		return
	}
	sorts, filters := keysOf(sortBy), keysOf(filterBy)
	for i := range fields {
		if fields[i].Key != "" {
			fields[i].NoSort = fields[i].NoSort || !sorts[fields[i].Key]
			fields[i].NoFilter = fields[i].NoFilter || !filters[fields[i].Key]
		}
	}
}

// keysOf is the set of names that the address gives the columns that are listed.
func keysOf[M any](listed []Accessor[M]) map[string]bool {
	out := make(map[string]bool, len(listed))
	for _, a := range listed {
		if a != nil {
			out[keyOf(a)] = true
		}
	}
	return out
}

func (t Table[M]) slot() placed { return placed{view: t} }

func (t Table[M]) lowerView(at ir.Pos) ir.Node {
	columns := lowerAccessors(t.Columns, "c")
	restrictToLoader(columns, t.Loader)
	loading := t.Loader.lowerLoader(columns)
	if loading.inMemory {
		// The library holds every row, so a select's choices are the values the rows
		// have, whether or not its Kinds name them.
		for i := range columns {
			columns[i].OpenSet = columns[i].Display == ir.DisplaySelect
		}
	}
	out := &ir.Table{
		At: at, ID: t.ID, Title: t.Title, Description: t.Description, PageSize: loading.pageSize, Cursor: loading.cursor,
		Export: t.Export, InMemory: loading.inMemory,
		Columns: columns,
		Load:    loading.load,
	}
	out.HeadActions = lowerHeadActions(at, t.HeadActions)
	if t.Key != nil {
		out.Key = func(row any) string { return t.Key(row.(M)) }
	}
	if t.RowClick != nil {
		out.Click = t.RowClick.lowerControl()
	}
	out.Actions = lowerRowActions(t.Actions)
	for _, a := range t.BulkActions {
		out.Bulk = append(out.Bulk, lowerBulk(a))
	}
	return out
}
