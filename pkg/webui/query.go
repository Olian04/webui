package webui

import (
	"math"
	"slices"
	"time"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
)

// PagedQuery is what the address asks of a table: a window, a direction, and, through the columns, an order and filters. A source does not look up a column by its name: it asks the
// query about the accessors that it declared the columns with, so a column that is renamed, or misspelt, is a compile error and not a control that silently does nothing.
//
//	if q.SortedBy(LastSeen) { /* order by it; q.Descending says which way */ }
//	if from := LastSeen.Filter(q).Min; from != nil { /* only the rows seen since *from */ }
//	if status := Status.Filter(q); len(status) > 0 { /* only the options chosen */ }
//
// A [PagedLoader] is asked about the columns that it lists in SortBy and FilterBy and no others: the table offers no sort or filter by any other column, so there is nothing else
// to be asked.
type PagedQuery struct {
	// Offset is how many rows to skip: the start of the page.
	Offset int

	// Limit is how many rows the page shows: the loader's PageSize, or the view's default.
	Limit int

	// Descending sorts descending: it says which way to order by the column that [PagedQuery.SortedBy] names.
	Descending bool

	// sort is the key the address names the sorted column by, or empty for the source's own order; filters and ranges are the column filters in force, by the same key.
	sort    string
	filters map[string][]string
	ranges  map[string]ir.Range
}

// ColumnRef is a column of a table, as every accessor is one: it is what a query is asked about. It has no methods of its own that a program can call or write.
type ColumnRef interface {
	label() string
	meta() accessorMeta
}

// SortedBy is whether the table is sorted by the column, which is the accessor the column was declared with. The direction is [PagedQuery.Descending]. A table that is not sorted is sorted
// by no column, and the source then uses its own order.
func (q PagedQuery) SortedBy(c ColumnRef) bool {
	k := keyOf(c)
	return k != "" && q.sort == k
}

// Bounds is a minimum and a maximum, both inclusive, either of which may be left out: a range that a column is filtered by. A nil end is unbounded.
type Bounds[T any] struct {
	// Min is the lower bound, or nil for none.
	Min *T
	// Max is the upper bound, or nil for none.
	Max *T
}

// keyOf is the name the address gives the column: its ID when it has one, else its label as the address spells it. A table refuses two columns of the same key, so it names one.
func keyOf(c ColumnRef) string {
	if c == nil {
		return ""
	}
	if k := c.meta().ID; k != "" {
		return k
	}
	return args.Slug(c.label())
}

// queryOf is the IR's query as the source of a table is asked it.
func queryOf(q ir.Query) PagedQuery {
	return PagedQuery{Offset: q.Offset, Limit: q.Limit, Descending: q.Descending, sort: q.Sort, filters: q.Filters, ranges: q.Ranges}
}

// text is the one text typed into the column's filter, trimmed and never empty.
func (q PagedQuery) text(c ColumnRef) (string, bool) {
	v := q.filters[keyOf(c)]
	if len(v) == 0 {
		return "", false
	}
	return v[0], true
}

// options are the options chosen in the column's filter, none twice.
func (q PagedQuery) options(c ColumnRef) []string { return slices.Clone(q.filters[keyOf(c)]) }

// bounds are the bounds on the column, in the unit that the IR holds them in: a number, or Unix seconds for a moment.
func (q PagedQuery) bounds(c ColumnRef) ir.Range { return q.ranges[keyOf(c)] }

// wholeBounds are the bounds of a column of whole numbers: a minimum of 5.5 is 6, and a maximum of 9.5 is 9, so that the bounds hold the same whole numbers as the range does.
func (q PagedQuery) wholeBounds(c ColumnRef) Bounds[int] {
	r := q.bounds(c)
	return Bounds[int]{Min: mapped(r.Min, func(f float64) int { return wholeOf(math.Ceil(f)) }), Max: mapped(r.Max, func(f float64) int { return wholeOf(math.Floor(f)) })}
}

// floatBounds are the bounds of a column of numbers.
func (q PagedQuery) floatBounds(c ColumnRef) Bounds[float64] {
	r := q.bounds(c)
	return Bounds[float64]{Min: mapped(r.Min, func(f float64) float64 { return f }), Max: mapped(r.Max, func(f float64) float64 { return f })}
}

// momentBounds are the bounds of a column of moments, which the address holds as Unix seconds: a source is given the moments, in UTC.
func (q PagedQuery) momentBounds(c ColumnRef) Bounds[time.Time] {
	r := q.bounds(c)
	at := func(f float64) time.Time { return time.Unix(int64(f), 0).UTC() }
	return Bounds[time.Time]{Min: mapped(r.Min, at), Max: mapped(r.Max, at)}
}

// flags are the choices of a column that is a switch, as the values they are.
func (q PagedQuery) flags(c ColumnRef) []bool {
	var out []bool
	for _, v := range q.filters[keyOf(c)] {
		switch v {
		case boolYes:
			out = append(out, true)
		case boolNo:
			out = append(out, false)
		}
	}
	return out
}

func mapped[T any](f *float64, to func(float64) T) *T {
	if f == nil {
		return nil
	}
	v := to(*f)
	return &v
}

// wholeOf is a whole number as an int, clamped: a bound from an address can be as large as a float can be.
func wholeOf(f float64) int {
	switch {
	case f >= math.MaxInt:
		return math.MaxInt
	case f <= math.MinInt:
		return math.MinInt
	}
	return int(f)
}

// Filter is the text that was typed into the column's filter, trimmed and never empty, and whether there is one. The rows to keep are those that contain it, ignoring case.
func (a String[M]) Filter(q PagedQuery) (text string, ok bool) { return q.text(a) }

// Filter is the text typed into the column's filter, and whether there is one: see [String.Filter].
func (a Code[M]) Filter(q PagedQuery) (text string, ok bool) { return q.text(a) }

// Filter is the text typed into the column's filter, and whether there is one: see [String.Filter].
func (a URL[M]) Filter(q PagedQuery) (text string, ok bool) { return q.text(a) }

// Filter is the text typed into the column's filter, and whether there is one: see [String.Filter].
func (a Email[M]) Filter(q PagedQuery) (text string, ok bool) { return q.text(a) }

// Filter is the text typed into the column's filter, and whether there is one: see [String.Filter].
func (a Phone[M]) Filter(q PagedQuery) (text string, ok bool) { return q.text(a) }

// Filter is the text typed into the column's filter, and whether there is one: see [String.Filter].
func (a Website[M]) Filter(q PagedQuery) (text string, ok bool) { return q.text(a) }

// Filter is the text typed into the column's filter, and whether there is one: see [String.Filter].
func (a ColorPicker[M]) Filter(q PagedQuery) (text string, ok bool) { return q.text(a) }

// Filter is the text typed into the column's filter, and whether there is one: see [String.Filter].
func (a File[M]) Filter(q PagedQuery) (text string, ok bool) { return q.text(a) }

// Filter is the options that were chosen in the column's filter, always among the options it has; none means no filter. The rows to keep are those that hold any of them.
func (a Select[M, V]) Filter(q PagedQuery) []V {
	chosen := q.options(a)
	if chosen == nil {
		return nil
	}
	out := make([]V, len(chosen))
	for i, c := range chosen {
		out[i] = V(c)
	}
	return out
}

// Filter is the choices of the column's filter, Yes as true and No as false, none twice; none means no filter, and both is as good as none.
func (a Bool[M]) Filter(q PagedQuery) []bool { return q.flags(a) }

// Filter is the choices of the column's filter: see [Bool.Filter]. A row that has no value is neither.
func (a OptionalBool[M]) Filter(q PagedQuery) []bool { return q.flags(a) }

// Filter is the range that the column's filter holds, as whole numbers: a bound that is not whole is rounded in, so that a minimum of 5.5 is 6. An end that was left out is nil.
func (a Int[M]) Filter(q PagedQuery) Bounds[int] { return q.wholeBounds(a) }

// Filter is the range that the column's filter holds: see [Int.Filter]. A row that has no value is in no range.
func (a OptionalInt[M]) Filter(q PagedQuery) Bounds[int] { return q.wholeBounds(a) }

// Filter is the range that the column's filter holds. An end that was left out is nil.
func (a Float[M]) Filter(q PagedQuery) Bounds[float64] { return q.floatBounds(a) }

// Filter is the range that the column's filter holds: see [Float.Filter]. A row that has no value is in no range.
func (a OptionalFloat[M]) Filter(q PagedQuery) Bounds[float64] { return q.floatBounds(a) }

// Filter is the range that the column's filter holds: see [Float.Filter].
func (a Slider[M]) Filter(q PagedQuery) Bounds[float64] { return q.floatBounds(a) }

// Filter is the range that the column's filter holds: see [Float.Filter]. A row that has no value is in no range.
func (a OptionalSlider[M]) Filter(q PagedQuery) Bounds[float64] { return q.floatBounds(a) }

// Filter is the range that the column's filter holds, of the change that the column shows, as a percent: see [Float.Filter].
func (a Trend[M]) Filter(q PagedQuery) Bounds[float64] { return q.floatBounds(a) }

// Filter is the range of moments that the column's filter holds, in UTC, both ends included: the address holds them as Unix seconds, and a source is given moments. An end that was left
// out is nil.
func (a Time[M]) Filter(q PagedQuery) Bounds[time.Time] { return q.momentBounds(a) }

// Filter is the range of moments that the column's filter holds: see [Time.Filter]. A row that has no moment is in no range.
func (a OptionalTime[M]) Filter(q PagedQuery) Bounds[time.Time] { return q.momentBounds(a) }
