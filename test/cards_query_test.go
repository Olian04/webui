package webui_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// titlesOf are the titles of the items that a page shows, in order.
func titlesOf(p *page.Page) []string {
	var out []string
	for _, text := range items(p) {
		for _, s := range stories {
			if strings.HasPrefix(text, s.Title) {
				out = append(out, s.Title)
			}
		}
	}
	return out
}

func storyRows() webui.RowsLoader[story] {
	return webui.RowsLoader[story]{PageSize: 2, Load: func(context.Context) ([]story, webui.Loaded) { return stories, webui.Ready() }}
}

func queriedCards(loader webui.Loader[story]) webui.Cards[story] {
	return webui.Cards[story]{Title: "Latest", Loader: loader, Headline: pTitle, Meta: []webui.Accessor[story]{pPoints, pSource}, Badge: pKind}
}

// A panel of cards over a RowsLoader is sorted and filtered by everything it shows, as a table of rows is by its columns: one popover in its head, with a way to sort by each and the inputs of each filter.
func TestCardsOverRowsAreSortedAndFilteredByWhatTheyShow(t *testing.T) {
	t.Parallel()

	h := editorApp(queriedCards(storyRows()))
	p := pageOf(t, h, "/admin/e")

	assert.Equal(t, len(p.ByRoleContaining("button", "Sort and filter")), 1) // the popover's <summary>
	var sorts []string
	for _, l := range p.Links() {
		if strings.Contains(l.Href, "latest.sort=") {
			sorts = append(sorts, l.Name+" "+l.Href)
		}
	}
	assert.DeepEqual(t, sorts, []string{
		"Title /admin/e?latest.sort=title", "Points /admin/e?latest.sort=points", "Source /admin/e?latest.sort=source", "Kind /admin/e?latest.sort=kind",
	})
	var filters []string
	for _, f := range p.Fields() {
		if f.Type != "hidden" && f.Name != "" {
			filters = append(filters, f.Name)
		}
	}
	assert.DeepEqual(t, filters, []string{
		"latest.filter.title", "latest.min.points", "latest.max.points", "latest.filter.source", "latest.filter.kind", "latest.filter.kind",
	})

	// It sorts the whole set, and pages what is left.
	assert.DeepEqual(t, titlesOf(pageOf(t, h, "/admin/e")), []string{"Show HN: Wealthfolio", "Nginx has moved to GitHub"})
	assert.DeepEqual(t, titlesOf(pageOf(t, h, "/admin/e?latest.sort=points&latest.desc=true")), []string{"A thermonuclear secondary", "Show HN: Wealthfolio"})
	assert.DeepEqual(t, titlesOf(pageOf(t, h, "/admin/e?latest.sort=points&latest.desc=true&latest.offset=2")), []string{"2M users but no money", "Nginx has moved to GitHub"})
	// ... and filters it: by text, by a range, by the options of a select.
	assert.DeepEqual(t, titlesOf(pageOf(t, h, "/admin/e?latest.filter.title=nginx")), []string{"Nginx has moved to GitHub"})
	assert.DeepEqual(t, titlesOf(pageOf(t, h, "/admin/e?latest.min.points=200&latest.max.points=400")), []string{"Show HN: Wealthfolio", "2M users but no money"})
	assert.DeepEqual(t, titlesOf(pageOf(t, h, "/admin/e?latest.filter.kind=live")), []string{"Infinity, realistic AI characters"})
}

// The popover says how many filters are on, by a number beside its label and in its name, and which way each sort goes; a clear link takes every filter off and keeps the sort.
func TestTheCardsPopoverCountsTheFiltersThatAreOn(t *testing.T) {
	t.Parallel()

	h := editorApp(queriedCards(storyRows()))
	off := pageOf(t, h, "/admin/e")
	assert.Equal(t, len(off.ByAttr("aria-label", "Sort and filter")), 1)
	assert.Equal(t, len(off.ByAttr("aria-label", "Sort and filter (1 filter on)")), 0)

	two := pageOf(t, h, "/admin/e?latest.filter.kind=news&latest.min.points=100&latest.sort=title")
	assert.Equal(t, len(two.ByAttr("aria-label", "Sort and filter (2 filters on)")), 1)
	assert.True(t, hasLink(two, "Clear", "/admin/e?latest.sort=title"))
	// The sort that is on says which way it goes, and a link on it turns it round.
	assert.True(t, hasLink(two, "Title (ascending)", "/admin/e?latest.desc=true&latest.filter.kind=news&latest.min.points=100&latest.sort=title"))

	// Applying keeps the sort and drops the page, which may no longer exist.
	kept := carried(t, pageOf(t, h, "/admin/e?latest.sort=title&latest.offset=2"), "latest.filter.title")
	assert.DeepEqual(t, kept, map[string][]string{"latest.sort": {"title"}})
}

// A filter that nothing satisfies says so, and leads back.
func TestCardsThatAFilterEmptiesOfferToClearIt(t *testing.T) {
	t.Parallel()

	p := pageOf(t, editorApp(queriedCards(storyRows())), "/admin/e?latest.filter.title=zzz")
	assert.Equal(t, len(p.ByText("Nothing matches")), 1)
	assert.True(t, hasLink(p, "Clear the filters", "/admin/e"))
}

// A PagedLoader is asked about what it lists and nothing else, and the address cannot ask for the rest.
func TestAPagedCardsLoaderIsOnlyAskedForWhatItListed(t *testing.T) {
	t.Parallel()

	var (
		mu   sync.Mutex
		last webui.PagedQuery
	)
	loader := webui.PagedLoader[story]{
		PageSize: 2,
		Load: func(_ context.Context, q webui.PagedQuery) (webui.PagedWindow[story], webui.Loaded) {
			mu.Lock()
			last = q
			mu.Unlock()
			return webui.PagedWindow[story]{Items: stories[:2], Total: len(stories)}, webui.Ready()
		},
		SortBy:   []webui.Accessor[story]{pTitle},
		FilterBy: []webui.Accessor[story]{pKind},
	}
	h := editorApp(queriedCards(loader))
	p := pageOf(t, h, "/admin/e")
	var sorts, filters []string
	for _, l := range p.Links() {
		if strings.Contains(l.Href, "latest.sort=") {
			sorts = append(sorts, l.Name)
		}
	}
	for _, f := range p.Fields() {
		if f.Type != "hidden" && f.Name != "" {
			filters = append(filters, f.Name)
		}
	}
	assert.DeepEqual(t, sorts, []string{"Title"})
	assert.DeepEqual(t, filters, []string{"latest.filter.kind", "latest.filter.kind"})

	serve(h, http.MethodGet, "/admin/e?latest.sort=points&latest.filter.source=x&latest.min.points=3")
	assert.False(t, last.SortedBy(pPoints))
	text, _ := pSource.Filter(last)
	assert.Equal(t, text, "")
	assert.DeepEqual(t, pPoints.Filter(last), webui.Bounds[int]{})
	serve(h, http.MethodGet, "/admin/e?latest.sort=title&latest.desc=true&latest.filter.kind=live")
	assert.True(t, last.SortedBy(pTitle))
	assert.True(t, last.Descending)
	assert.DeepEqual(t, pKind.Filter(last), []string{"live"})
}

// A feed is one sequence: its cards can be sorted, as the page in hand, and have nothing to filter.
func TestACardsFeedSortsThePageAndHasNoFilters(t *testing.T) {
	t.Parallel()

	feed := webui.CursorLoader[story]{PageSize: 3, Load: func(_ context.Context, _ string, limit int) ([]story, string, webui.Loaded) {
		return stories[:min(limit, len(stories))], "", webui.Ready()
	}}
	h := editorApp(queriedCards(feed))
	p := pageOf(t, h, "/admin/e?latest.sort=points")
	var filters []string
	for _, f := range p.Fields() {
		if f.Type != "hidden" && f.Name != "" {
			filters = append(filters, f.Name)
		}
	}
	assert.Equal(t, len(filters), 0)
	assert.True(t, hasLink(p, "Points (ascending)", "/admin/e?latest.desc=true&latest.sort=points"))
	assert.DeepEqual(t, titlesOf(p), []string{"Infinity, realistic AI characters", "Nginx has moved to GitHub", "Show HN: Wealthfolio"})
	// A filter in the address is no filter at all.
	assert.Equal(t, len(titlesOf(pageOf(t, h, "/admin/e?latest.filter.kind=live"))), 3)
}

// Two things a card shows cannot be called the same, since the address names each by its ID or its label.
func TestCardsCannotShowTwoThingsOfOneName(t *testing.T) {
	t.Parallel()

	cards := webui.Cards[story]{Title: "Latest", Loader: storyRows(), Headline: pTitle, Meta: []webui.Accessor[story]{pAge, webui.String[story]{Label: "age", Load: pAge.Load}}}
	refuses(t, editorErrors(t, cards), "Cards", `"Age"`, `"age"`, "same name")
}
