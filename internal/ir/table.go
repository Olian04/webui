package ir

import (
	"context"
)

// Query is what the page's arguments ask of a table: a window and an order.
type Query struct {
	Offset int
	Limit  int
	After  string // a cursor source's cursor: where the page starts, "" for the first

	// Start is, for a cursor source, the number of the first row of the page, counting from 1,
	// or 0 when the address does not say. Back is the pages the visitor came through,
	// oldest first, as far as the address remembers. The source is handed neither;
	// they are what lets the table say which rows it shows and go back.
	Start      int
	Back       []Mark
	Sort       string // a column's Key; empty means the loader's order
	Descending bool

	// Filters are the column filters in force, by the column's Key. A
	// column with fixed options holds the chosen options; any other holds the
	// one text typed. Empty and unknown ones are already gone.
	Filters map[string][]string

	// Ranges are the bounds on the numeric columns, by Key. A column is in
	// Filters or in Ranges, never both.
	Ranges map[string]Range
}

// Mark is a page of a cursor source the visitor has been through: where it started, and the
// cursor that opens it ("" for the first page).
type Mark struct {
	Start int
	After string
}

// Range bounds a number, both ends inclusive. A nil end is unbounded.
type Range struct {
	Min, Max *float64
}

// Window is what a table's Load returns: the rows asked for, how many there are in
// all, and the values of its open-set columns.
type Window struct {
	Rows  []any
	Total int // -1 when unknown

	// Next is, for a cursor source, the cursor of the page after this one, "" when this is the
	// last.
	Next string

	// Options is, for each OpenSet column by Key, the values the rows hold, sorted.
	// It is over every row, not only this window or what the filters keep, so a
	// filter never offers fewer choices for having been used.
	Options map[string][]string
}

// Table is a panel listing rows.
type Table struct {
	At Pos
	Headed

	Title       string
	Description string

	// Load returns one window of the rows. Total is -1 when the loader does not
	// know it, which disables "of N" and last-page detection.
	Load func(ctx context.Context, q Query) (Window, error)

	// Key identifies a row for selection and row actions; nil when the table
	// declares neither.
	Key func(row any) string

	// ID names this table's view state in the address: "<ID>.offset",
	// "<ID>.sort", "<ID>.desc". Set whenever the table pages or sorts.
	ID       string
	PageSize int // rows per page, always positive: the declaration defaults it

	// Cursor says the rows come from a source that hands them out a page at a time by a
	// cursor, with no way to filter them: the table has no filters, and its sort orders
	// only the page in hand. Its pager is Next and First page.
	Cursor bool

	// Export says the table offers its rows as a CSV or JSON file. InMemory says the rows come
	// from a Rows source, which holds all of them: a Query with no Limit is every row, where for
	// any other source it is whatever the source makes of it.
	Export   bool
	InMemory bool

	Columns []Field
	// Click is what a click on a row does: lead to a page or an address, or run an Action, which is a POST to the page naming the row by Key.
	// nil means rows do not lead anywhere.
	Click   *Control
	Actions []*Control // per row: a button in a trailing cell, or a link drawn as one
	Bulk    []*Action  // over the selection: the checkbox column and action bar
}

// Pos reports the node's position in the view tree.
func (t *Table) Pos() Pos { return t.At }

func (t *Table) Children() []Node { return nil }

// ReadsOptions is whether a select of it reads its options from the application, so that [Table.Resolved] calls it.
func (t *Table) ReadsOptions() bool { return ReadsChoices(t.Columns) }

// Resolved is the table with the choices of its columns read, for the request being answered: a copy when a column reads
// them, and the table itself when none does.
func (t *Table) Resolved(ctx context.Context) (*Table, error) {
	columns, err := ResolveChoices(ctx, t.Columns)
	if err != nil {
		return nil, err
	}
	if len(columns) == 0 || len(t.Columns) == 0 || &columns[0] == &t.Columns[0] {
		return t, nil
	}
	out := *t
	out.Columns = columns
	return &out, nil
}
