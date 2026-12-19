package webui_test

import (
	"context"
	"math"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// A source that does the work of a table is asked about each column by the accessor that declared it, and is given the value in the type the column holds: a text, the options chosen, the
// choices of a switch, whole numbers, fractions, and moments, whichever way the address spells them.

type queried struct {
	Name, Site, Mail string
	Tags             []string
	On               bool
	Count            int
	Spare            *int
	Rate             float64
	Seen             time.Time
}

var (
	qName  = webui.String[queried]{Label: "Name", Load: func(q queried) string { return q.Name }}
	qSite  = webui.URL[queried]{Label: "Site", Load: func(q queried) string { return q.Site }}
	qMail  = webui.Email[queried]{Label: "Mail", Load: func(q queried) string { return q.Mail }}
	qTags  = webui.Select[queried, string]{Label: "Tags", Multi: true, Options: []webui.Option[string]{{Value: "a"}, {Value: "b"}, {Value: "c"}}, Load: func(q queried) []string { return q.Tags }}
	qOn    = webui.Bool[queried]{Label: "On", Load: func(q queried) bool { return q.On }}
	qCount = webui.Int[queried]{Label: "Count", Load: func(q queried) int { return q.Count }}
	qSpare = webui.OptionalInt[queried]{Label: "Spare", Load: func(q queried) *int { return q.Spare }}
	qRate  = webui.Float[queried]{Label: "Rate", Load: func(q queried) float64 { return q.Rate }}
	qSeen  = webui.Time[queried]{Label: "Seen", Load: func(q queried) time.Time { return q.Seen }}
	qAll   = []webui.Accessor[queried]{qName, qSite, qMail, qTags, qOn, qCount, qSpare, qRate, qSeen}
)

func queriedApp(sortBy, filterBy []webui.Accessor[queried]) (http.Handler, *webui.PagedQuery) {
	var (
		mu   sync.Mutex
		last webui.PagedQuery
	)
	table := webui.Table[queried]{
		Title:   "Things",
		Columns: qAll,
		Loader: webui.PagedLoader[queried]{Load: func(_ context.Context, q webui.PagedQuery) (webui.PagedWindow[queried], webui.Loaded) {
			mu.Lock()
			last = q
			mu.Unlock()
			return webui.PagedWindow[queried]{Items: []queried{{Name: "x"}}, Total: 1}, webui.Ready()
		}, SortBy: sortBy, FilterBy: filterBy},
	}
	return webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/t", View: table}}}.MustCompile("/admin"), &last
}

func TestEveryKindOfColumnIsReadFromTheQueryAsTheTypeItHolds(t *testing.T) {
	t.Parallel()

	h, last := queriedApp(qAll, qAll)
	serve(h, http.MethodGet, "/admin/t?things.filter.name=%20ab%20&things.filter.site=example&things.filter.mail=@x"+
		"&things.filter.tags=c&things.filter.tags=a&things.filter.tags=zz&things.filter.on=true&things.filter.on=false"+
		"&things.min.count=2.2&things.max.count=7.9&things.min.spare=-1&things.min.rate=0.5&things.max.rate=1.5"+
		"&things.min.seen=2026-10-09T07:30&things.max.seen=1791600000")

	text, ok := qName.Filter(*last)
	assert.True(t, ok)
	assert.Equal(t, text, "ab") // trimmed
	site, _ := qSite.Filter(*last)
	mail, _ := qMail.Filter(*last)
	assert.Equal(t, site, "example")
	assert.Equal(t, mail, "@x")
	assert.DeepEqual(t, qTags.Filter(*last), []string{"c", "a"}) // an option that the column does not have never arrives
	assert.DeepEqual(t, qOn.Filter(*last), []bool{true, false})

	i := func(v int) *int { return &v }
	fl := func(v float64) *float64 { return &v }
	assert.DeepEqual(t, qCount.Filter(*last), webui.Bounds[int]{Min: i(3), Max: i(7)}) // the whole numbers that 2.2 to 7.9 holds
	assert.DeepEqual(t, qSpare.Filter(*last), webui.Bounds[int]{Min: i(-1)})
	assert.DeepEqual(t, qRate.Filter(*last), webui.Bounds[float64]{Min: fl(0.5), Max: fl(1.5)})
	seen := qSeen.Filter(*last)
	assert.True(t, seen.Min.Equal(time.Date(2026, 10, 9, 7, 30, 0, 0, time.UTC)))
	assert.Equal(t, seen.Max.Unix(), int64(1791600000))
	assert.Equal(t, seen.Min.Location(), time.UTC)

	// Asked about a column that was not filtered by, the query has nothing.
	serve(h, http.MethodGet, "/admin/t")
	_, ok = qName.Filter(*last)
	assert.False(t, ok)
	assert.Equal(t, len(qTags.Filter(*last)), 0)
	assert.Equal(t, len(qOn.Filter(*last)), 0)
	assert.DeepEqual(t, qCount.Filter(*last), webui.Bounds[int]{})
	assert.DeepEqual(t, qSeen.Filter(*last), webui.Bounds[time.Time]{})
}

func TestABoundFromTheAddressThatNoNumberOfWholesCanHoldIsClamped(t *testing.T) {
	t.Parallel()

	h, last := queriedApp(nil, qAll)
	serve(h, http.MethodGet, "/admin/t?things.min.count=-1e300&things.max.count=1e300")
	got := qCount.Filter(*last)
	assert.Equal(t, *got.Min, math.MinInt)
	assert.Equal(t, *got.Max, math.MaxInt)
}

// A source says which columns it does the work for, and the table offers those and no others: the rest have no sort link and no filter, and an address that asks for them is not a way in.
func TestAPagedTableOffersASortAndAFilterOnlyByTheColumnsItsSourceListed(t *testing.T) {
	t.Parallel()

	h, last := queriedApp([]webui.Accessor[queried]{qName, qCount}, []webui.Accessor[queried]{qName, qTags})
	p := pageOf(t, h, "/admin/t")
	table := page.One(t, "the table", p.ByRole("table", "Things"))

	var sorts []string
	for _, l := range table.Links() {
		sorts = append(sorts, l.Name)
	}
	assert.DeepEqual(t, sorts, []string{"Name", "Count"})
	var filters []string
	for _, b := range table.ByRoleContaining("button", "Filter") {
		filters = append(filters, b.Name())
	}
	assert.DeepEqual(t, filters, []string{"Filter Name", "Filter Tags"})

	serve(h, http.MethodGet, "/admin/t?things.sort=rate&things.desc=true&things.filter.mail=a&things.min.rate=1&things.filter.tags=a")
	assert.False(t, last.SortedBy(qRate))
	assert.Equal(t, last.Descending, false)
	mail, ok := qMail.Filter(*last)
	assert.False(t, ok)
	assert.Equal(t, mail, "")
	assert.DeepEqual(t, qRate.Filter(*last), webui.Bounds[float64]{})
	assert.DeepEqual(t, qTags.Filter(*last), []string{"a"}) // the one it did list
}

// A source that lists nothing sorts and filters nothing, and its table is only paged.
func TestAPagedLoaderThatListsNothingHasNoSortAndNoFilter(t *testing.T) {
	t.Parallel()

	h, _ := queriedApp(nil, nil)
	table := page.One(t, "the table", pageOf(t, h, "/admin/t").ByRole("table", "Things"))
	assert.Equal(t, len(table.Links()), 0)
	assert.Equal(t, len(table.ByRoleContaining("button", "Filter")), 0)
}

func TestWhatAPagedLoaderListsMustBeColumnsOfItsTableThatCanBeHandled(t *testing.T) {
	t.Parallel()

	rows := func(sortBy, filterBy []webui.Accessor[queried], columns ...webui.Accessor[queried]) webui.View {
		return webui.Table[queried]{Columns: columns, Loader: webui.PagedLoader[queried]{
			Load: func(context.Context, webui.PagedQuery) (webui.PagedWindow[queried], webui.Loaded) {
				return webui.PagedWindow[queried]{}, webui.Ready()
			},
			SortBy: sortBy, FilterBy: filterBy,
		}}
	}
	one := func(a webui.Accessor[queried]) []webui.Accessor[queried] { return []webui.Accessor[queried]{a} }

	refuses(t, editorErrors(t, rows(one(qRate), nil, qName)), "Table.Loader.SortBy[0]", `"Rate"`, "not a column of the table")
	refuses(t, editorErrors(t, rows(nil, one(qRate), qName)), "Table.Loader.FilterBy[0]", `"Rate"`, "not a column of the table")
	refuses(t, editorErrors(t, rows([]webui.Accessor[queried]{qName, qName}, nil, qName)), "Table.Loader.SortBy[1]", "listed twice")
	refuses(t, editorErrors(t, rows(one(nil), nil, qName)), "Table.Loader.SortBy[0]", "is nil")

	// A Secret is never sorted or filtered, so it cannot be listed.
	quiet := webui.Secret[queried]{Label: "Quiet", Load: func(queried) bool { return true }, Store: func(*queried, string) {}}
	refuses(t, editorErrors(t, rows(one(quiet), nil, qName, quiet)), "Table.Loader.SortBy[0]", `"Quiet"`, "Secret")
	refuses(t, editorErrors(t, rows(nil, one(quiet), qName, quiet)), "Table.Loader.FilterBy[0]", `"Quiet"`, "Secret")

	// What is a column of the table, once, compiles.
	_, err := webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/ok", View: rows(one(qName), one(qName), qName)}}}.Compile("/admin")
	assert.NoError(t, err)
}

// Cards are sorted and filtered by what they show, as a table is by its columns: a PagedLoader lists the accessors it handles, which are the headline, the facts and the badge.
func TestACardsPagedLoaderListsWhatItShows(t *testing.T) {
	t.Parallel()

	cards := func(sortBy, filterBy []webui.Accessor[queried]) webui.View {
		return webui.Cards[queried]{
			Title: "Things", Headline: qName, Meta: []webui.Accessor[queried]{qCount},
			Loader: webui.PagedLoader[queried]{
				Load: func(context.Context, webui.PagedQuery) (webui.PagedWindow[queried], webui.Loaded) {
					return webui.PagedWindow[queried]{}, webui.Ready()
				},
				SortBy: sortBy, FilterBy: filterBy,
			},
		}
	}
	assert.NoError(t, compileOf(cards([]webui.Accessor[queried]{qName, qCount}, []webui.Accessor[queried]{qName})))
	refuses(t, editorErrors(t, cards([]webui.Accessor[queried]{qRate}, nil)), "Cards.Loader.SortBy[0]", `"Rate"`, "not something that Cards shows")
	refuses(t, editorErrors(t, cards(nil, []webui.Accessor[queried]{qRate})), "Cards.Loader.FilterBy[0]", `"Rate"`, "not something that Cards shows")
	refuses(t, editorErrors(t, cards([]webui.Accessor[queried]{qName, qName}, nil)), "Cards.Loader.SortBy[1]", "listed twice")
}
