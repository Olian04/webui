package webui

import (
	"context"

	"github.com/Olian04/webui/internal/convert"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/tablequery"
)

// Loader is where the rows of a [Table], the items of [Cards] come from, and how much of the work of showing them the library does: the three kinds are
// [RowsLoader], which hands over every row and lets the library filter, sort and page, [PagedLoader], which pages by offset and filters and sorts itself, and
// [CursorLoader], which pages by a cursor. A source is one of them, so a table that has none, or two, cannot be written, and each kind says how it is checked and how it is
// loaded, so nothing that takes a Loader looks at which one it was given.
//
// If a Loader's Load returns [Failed] the panel says "Could not load", the cause is logged and the rest of the page stands. The error's text is not shown to
// the visitor, since it may name things they should not see. Return no rows, not a failure, for a panel that is empty. A panel that shows a job that is still going
// returns [Loaded.RefreshAfter]. Cards ask for the page on screen, as a table does, and sort and filter by what they show, under the same rules.
type Loader[M any] interface {
	// validateLoader checks the loader where it is, which at names.
	validateLoader(v *viewValidator, at string)

	// lowerLoader is the loader as the IR asks for rows, by a Query, for columns that the panel has (none, for a list).
	lowerLoader(columns []ir.Field) loading

	// handles is the columns that the loader sorts by and filters by itself, and whether it is a loader that says: a PagedLoader does the work of its source and says which of the columns it
	// does it for, and the table offers no other. The library does the work of the others, which have no list.
	handles() (sortBy, filterBy []Accessor[M], declared bool)

	// pageSize is the loader's PageSize: how many rows a page holds, or zero for the default.
	pageSize() int
}

// loading is a loader as the IR holds it: how to ask for a window of rows, and what kind of source it is.
type loading struct {
	load func(context.Context, ir.Query) (ir.Window, error)

	// cursor says the rows come from a cursor, and inMemory that the library holds all of them.
	cursor, inMemory bool

	// pageSize is how many rows a page holds, always positive: the loader's PageSize, or the default.
	pageSize int
}

// RowsLoader returns every row, and the library does the rest: it filters, sorts and pages them by the columns' own values, comparing numbers as numbers and text
// as text.
//
// Use it when the rows are all at hand or cheap to list in full, such as a slice in memory or a small query. It is all that most tables need.
//
// Load is called on every request that needs the rows: each page load, sort, filter, page change, row action, and search. The library keeps nothing
// between requests, so if listing is costly, cache it in your app (see the package documentation on a table's sources, and Example_caching), or use a [PagedLoader].
type RowsLoader[M any] struct {
	// Load returns every row.
	Load func(ctx context.Context) ([]M, Loaded)

	// PageSize is how many rows (or items) a page holds, or 25 when it is left zero, whatever view shows it. It is the source's to say, since it is
	// the source that is paged, and the view only shows what it is given.
	PageSize int
}

// PagedLoader returns one page of rows, and does the filtering, sorting and paging itself. Its Load receives the window, the sort and the filters as a [PagedQuery], and
// returns a [PagedWindow] with the rows and, if it can count them, the total.
//
// Use it when the source can do that work better than the library, or is too large to list in full, such as a database table or a remote API.
//
// It says which columns it does that for (the accessors that [Cards] show, for Cards), and the table offers a sort or a filter by those and no others: a column that the source cannot order by has no sort link, and one that it
// cannot filter by has no filter, so a control never does nothing. A loader that lists none sorts and filters nothing, and its table is paged and nothing else. It asks the query about
// each column by the accessor that declared it: see [PagedQuery].
type PagedLoader[M any] struct {
	// Load returns the rows of the window that the query asks for, in the order it asks for, with the filters applied.
	Load func(ctx context.Context, q PagedQuery) (PagedWindow[M], Loaded)

	// SortBy is the columns that Load can order by: each is one of the table's columns, as the accessor that declared it, and none is a [Secret], which is never sorted. A column that
	// is not here has no sort link, and a sort by it in the address is ignored.
	SortBy []Accessor[M]

	// FilterBy is the columns that Load can filter by, as SortBy is the ones it can order by. A column that is not here has no filter, and a filter on it in the address is ignored.
	FilterBy []Accessor[M]

	// PageSize is how many rows (or items) a page holds, or 25 when it is left zero, whatever view shows it. It is the source's to say, since it is
	// the source that is paged, and the view only shows what it is given.
	PageSize int
}

// CursorLoader is for a source that pages by a cursor, also called a continuation token, such as an object store's listing or a log of events. The rows come in the order
// the source gives them, and each page continues where the last ended. Its Load is handed the cursor of the page asked for, "" for the first, and how many rows a
// page holds, and returns them with the cursor of the page after, "" when there is none.
//
// Use it when the source pages by cursor, and a [PagedLoader] when it pages by offset and can sort and filter on request. A cursor continues one sequence, so there is
// nothing for the library to filter, and a table over it has no filters. Its columns can be sorted, but only the page on screen: the library orders the rows the loader
// returned, by the column's own value, and the loader is not told of it. The page after continues the sequence and is ordered within itself, so a sort never moves a row
// to another page, and the footer says that it is of this page. Its pager is First page, Previous and Next, with "Showing rows 10032–10054" for a count, since a
// cursor has no place in a total.
//
// The address holds the cursor, the number of the page's first row, and the pages before it, which is all that Previous and the row numbers are made from: nothing
// is kept on the server, and the source is handed only the cursor and the size. So cursors must be short enough to be in an address, and Previous goes back as
// far as the address can remember, which is further for short cursors; the oldest pages are forgotten first, and First page is always there.
type CursorLoader[M any] struct {
	// Load returns the rows of the page that starts at the cursor, at most limit of them (its PageSize, or 25), and the cursor of the page after.
	Load func(ctx context.Context, after string, limit int) (rows []M, next string, loaded Loaded)

	// PageSize is how many rows (or items) a page holds, or 25 when it is left zero, whatever view shows it. It is the source's to say, since it is
	// the source that is paged, and the view only shows what it is given.
	PageSize int
}

// ASSERT: RowsLoader, PagedLoader and CursorLoader implement Loader
var (
	_ Loader[struct{}] = RowsLoader[struct{}]{}
	_ Loader[struct{}] = PagedLoader[struct{}]{}
	_ Loader[struct{}] = CursorLoader[struct{}]{}
)

func (l RowsLoader[M]) pageSize() int   { return l.PageSize }
func (l PagedLoader[M]) pageSize() int  { return l.PageSize }
func (l CursorLoader[M]) pageSize() int { return l.PageSize }

func (RowsLoader[M]) handles() (sortBy, filterBy []Accessor[M], declared bool) {
	return nil, nil, false
}

func (l PagedLoader[M]) handles() (sortBy, filterBy []Accessor[M], declared bool) {
	return l.SortBy, l.FilterBy, true
}

func (CursorLoader[M]) handles() (sortBy, filterBy []Accessor[M], declared bool) {
	return nil, nil, false
}

func (l RowsLoader[M]) validateLoader(v *viewValidator, at string) {
	validatePageSize(v, at, l.PageSize)
	if l.Load == nil {
		v.add(ErrMissing, at+" is a RowsLoader with no Load", "Set Load to func(ctx) ([]M, Loaded), returning every row.")
	}
}

func (l PagedLoader[M]) validateLoader(v *viewValidator, at string) {
	validatePageSize(v, at, l.PageSize)
	if l.Load == nil {
		v.add(ErrMissing, at+" is a PagedLoader with no Load", "Set Load to func(ctx, PagedQuery) (PagedWindow[M], Loaded), returning the rows of the window asked for.")
	}
}

func (l CursorLoader[M]) validateLoader(v *viewValidator, at string) {
	validatePageSize(v, at, l.PageSize)
	if l.Load == nil {
		v.add(ErrMissing, at+" is a CursorLoader with no Load", "Set Load to func(ctx, after string, limit int) (rows []M, next string, loaded Loaded), returning the page that starts at the cursor.")
	}
}

// defaultPageSize is how many rows a page holds when the loader does not say: a table always pages, because one that listed every row would grow without bound.
const defaultPageSize = 25

// pageSizeOf is how many rows a page holds: what the loader asked for, or the default.
func pageSizeOf(size int) int {
	if size <= 0 {
		return defaultPageSize
	}
	return size
}

// validatePageSize refuses a negative page: zero is the view's default.
func validatePageSize(v *viewValidator, at string, size int) {
	if size < 0 {
		v.add(ErrOutOfRange, at+".PageSize is negative", "Use a number of rows or items, or leave it zero for the default of 25.")
	}
}

func (l RowsLoader[M]) lowerLoader(columns []ir.Field) loading {
	return loading{inMemory: true, pageSize: pageSizeOf(l.PageSize), load: func(ctx context.Context, q ir.Query) (ir.Window, error) {
		all, loaded := l.Load(ctx)
		if err := loaded.apply(ctx); err != nil {
			return ir.Window{}, err
		}
		items := convert.Any(all)
		window, total := tablequery.Apply(items, columns, q)
		return ir.Window{Rows: window, Total: total, Options: tablequery.Options(items, columns)}, nil
	}}
}

func (l PagedLoader[M]) lowerLoader(_ []ir.Field) loading {
	return loading{pageSize: pageSizeOf(l.PageSize), load: func(ctx context.Context, q ir.Query) (ir.Window, error) {
		rows, loaded := l.Load(ctx, queryOf(q))
		if err := loaded.apply(ctx); err != nil {
			return ir.Window{}, err
		}
		items := convert.Any(rows.Items)
		total := rows.Total
		if total < q.Offset+len(items) {
			total = -1
		}
		return ir.Window{Rows: items, Total: total}, nil
	}}
}

func (l CursorLoader[M]) lowerLoader(columns []ir.Field) loading {
	return loading{cursor: true, pageSize: pageSizeOf(l.PageSize), load: func(ctx context.Context, q ir.Query) (ir.Window, error) {
		rows, next, loaded := l.Load(ctx, q.After, q.Limit)
		if err := loaded.apply(ctx); err != nil {
			return ir.Window{}, err
		}
		items := convert.Any(rows)
		if q.Sort != "" {
			// The source's order is the sequence's, so only the page in hand is ordered: the
			// next page continues the sequence, and is ordered within itself.
			items, _ = tablequery.Apply(items, columns, ir.Query{Sort: q.Sort, Descending: q.Descending})
		}
		return ir.Window{Rows: items, Total: -1, Next: next}, nil
	}}
}

// PagedWindow is one window of a table's rows, as Load returns it. Total is the count across all pages;
// when it is smaller than Offset plus len(Items) it is taken as unknown, so a
// loader that does not count can leave it zero.
type PagedWindow[M any] struct {
	// Items are the rows of this window.
	Items []M

	// Total is how many rows match across all pages. Leave it zero when the source
	// does not count.
	Total int
}
