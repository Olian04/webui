package webui_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// call is one thing that a run did, and run is what a feed shows: a sequence of them, each with its stages.
type stage struct {
	Name    string
	Outcome string
	Took    string
}

type run struct {
	ID     string
	Title  string
	Status string
	Calls  []stage
}

var (
	runTitle  = webui.String[run]{Label: "Job", Load: func(j run) string { return j.Title }}
	runStatus = webui.Select[run, string]{Label: "Status", Load: func(j run) []string { return []string{j.Status} }, Options: []webui.Option[string]{
		{Value: "running", Label: "Running"}, {Value: "done", Label: "Done"}, {Value: "waiting", Label: "Waiting for approval", Tone: webui.ToneWarning},
	}}
	stageName    = webui.String[stage]{Label: "Call", Load: func(c stage) string { return c.Name }}
	stageTook    = webui.String[stage]{Label: "Took", Load: func(c stage) string { return c.Took }}
	stageOutcome = webui.Select[stage, string]{Label: "Outcome", Load: func(c stage) []string { return []string{c.Outcome} }, Options: []webui.Option[string]{
		{Value: "ok", Label: "OK"}, {Value: "failed", Label: "Failed", Tone: webui.ToneCritical},
	}}
	runCalls = func(j run) []stage { return j.Calls }
)

var runs = []run{
	{ID: "j1", Title: "Deploy the api", Status: "done", Calls: []stage{{"build", "ok", "41s"}, {"push", "ok", "9s"}}},
	{ID: "j2", Title: "Migrate the schema", Status: "waiting"},
	{ID: "j3", Title: "Three checks in parallel", Status: "running", Calls: []stage{{"lint", "ok", ""}, {"test", "failed", "2m"}, {"scan", "ok", "30s"}}},
}

func runRows(rows []run) webui.Loader[run] {
	return webui.RowsLoader[run]{Load: func(context.Context) ([]run, webui.Loaded) { return rows, webui.Ready() }}
}

func runFeed(rows []run) webui.Feed[run, stage] {
	return webui.Feed[run, stage]{
		Title: "Job log", NewestAtTop: true, Loader: runRows(rows), Headline: runTitle, Badge: runStatus, Key: func(j run) string { return j.ID },
		Steps: runCalls, StepHeadline: stageName, StepBadge: stageOutcome, StepMeta: []webui.Accessor[stage]{stageTook},
	}
}

func TestAFeedIsItemsInOrderEachWithItsStepsUnderIt(t *testing.T) {
	t.Parallel()

	rec := serve(editorApp(runFeed(runs)), http.MethodGet, "/admin/e")
	assert.Equal(t, rec.Code, http.StatusOK)
	body := rec.Body.String()
	p := page.Parse(t, body)

	assert.Equal(t, len(p.ByRole("heading", "Job log")), 1)
	// The items, in the order the loader gave them, and the steps of each under it, in order: a stage is read with its outcome and its facts as an item is.
	for _, want := range []string{
		"Deploy the api", "Done", "build", "OK", "41s", "push", "9s",
		"Migrate the schema", "Waiting for approval",
		"Three checks in parallel", "Running", "lint", "test", "Failed", "2m", "scan", "30s",
	} {
		assert.Contains(t, body, want)
	}
	assert.True(t, strings.Index(body, "Deploy the api") < strings.Index(body, "Migrate the schema"))
	assert.True(t, strings.Index(body, "Migrate the schema") < strings.Index(body, "Three checks in parallel"))
	assert.True(t, strings.Index(body, ">build<") < strings.Index(body, ">push<") && strings.Index(body, ">push<") < strings.Index(body, "Migrate the schema"))
	assert.Equal(t, strings.Count(body, `class="steps"`), 2) // an item with no steps has no list of them
	assert.Contains(t, body, "data-feed")                    // what script keeps the end of in view
	assert.False(t, strings.Contains(body, `class="cards"`)) // and it is not a grid
}

func TestAFeedIsNamedInTheAddressByItsTitleAndAnActionNamesAnItemByItsKey(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var ran []string
	approve := webui.Action[run]{
		Label: "Approve",
		Guard: func(_ context.Context, j run) error {
			if j.Status != "waiting" {
				return webui.Disabled("nothing to approve") // drawn, disabled, for the others
			}
			return nil
		},
		Run: func(_ context.Context, j run) (webui.Outcome, error) {
			mu.Lock()
			defer mu.Unlock()
			ran = append(ran, j.ID)
			return webui.Success("Approved " + j.ID), nil
		},
	}
	f := runFeed(runs)
	f.Actions = []webui.Control[run]{approve}
	h := editorApp(f)
	p := pageOf(t, h, "/admin/e")

	view, _ := p.Field("_view")
	assert.Equal(t, view.Value, "p")
	assert.Equal(t, len(p.ByRoleContaining("button", "Approve")), 3) // one for each item, named for it
	assert.Equal(t, post(h, "/admin/e", formValues("_view", "p", "_act", "row:0:j2")).Code, http.StatusSeeOther)
	assert.DeepEqual(t, ran, []string{"j2"})

	// Disabled is a button that cannot be pressed, and the request made by hand is refused by the Guard.
	post(h, "/admin/e", formValues("_view", "p", "_act", "row:0:j1"))
	assert.DeepEqual(t, ran, []string{"j2"})
	// An item that is not there is not acted on.
	post(h, "/admin/e", formValues("_view", "p", "_act", "row:0:nobody"))
	assert.DeepEqual(t, ran, []string{"j2"})
}

func TestAFeedThatIsNotFinalIsAskedForAgain(t *testing.T) {
	t.Parallel()

	f := runFeed(runs)
	f.Loader = webui.RowsLoader[run]{Load: func(context.Context) ([]run, webui.Loaded) { return runs, webui.Ready().RefreshAfter(2 * time.Second) }}
	rec := serve(editorApp(f), http.MethodGet, "/admin/e")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Contains(t, rec.Body.String(), `data-refresh-after="2"`)
	assert.Contains(t, rec.Body.String(), "data-refresh-pause") // with the button that pauses and resumes it
}

func TestAFeedTakesAnyKindOfLoaderAndGrowsByAPageAtATime(t *testing.T) {
	t.Parallel()

	f := runFeed(runs)
	f.Loader = webui.CursorLoader[run]{PageSize: 2, Load: func(_ context.Context, after string, limit int) ([]run, string, webui.Loaded) {
		from := 0
		for i, j := range runs {
			if j.ID == after {
				from = i + 1
			}
		}
		page := runs[from:min(from+limit, len(runs))]
		next := ""
		if from+limit < len(runs) {
			next = page[len(page)-1].ID
		}
		return page, next, webui.Ready()
	}}
	h := editorApp(f)
	first := serve(h, http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, first, "Deploy the api")
	assert.Contains(t, first, "Migrate the schema")
	assert.False(t, strings.Contains(first, "Three checks"))
	assert.Contains(t, first, "job-log.pages=2") // "Load earlier" asks for the panel again with one page more

	second := serve(h, http.MethodGet, "/admin/e?job-log.pages=2").Body.String()
	assert.Contains(t, second, "Three checks in parallel")
	assert.Contains(t, second, "Deploy the api")              // the pages so far, and one more
	assert.False(t, strings.Contains(second, "Load earlier")) // and nothing is left to load
}

func TestAFeedThatCannotBeDrawnIsACompileError(t *testing.T) {
	t.Parallel()

	// A feed that is drawn, which each case spoils in one way.
	with := func(spoil func(*webui.Feed[run, stage])) webui.View {
		f := runFeed(runs)
		spoil(&f)
		return f
	}
	for name, tc := range map[string]struct {
		body  webui.View
		names []string
	}{
		"no loader":                 {with(func(f *webui.Feed[run, stage]) { f.Loader = nil }), []string{"Feed", "Loader"}},
		"no headline":               {with(func(f *webui.Feed[run, stage]) { f.Headline = nil }), []string{"Feed.Headline"}},
		"no key":                    {with(func(f *webui.Feed[run, stage]) { f.Key = nil }), []string{"Feed", "Key"}},
		"step fields with no steps": {with(func(f *webui.Feed[run, stage]) { f.Steps = nil }), []string{"Feed.StepHeadline", "no Steps"}},
		"steps no headline":         {with(func(f *webui.Feed[run, stage]) { f.StepHeadline = nil }), []string{"Feed.StepHeadline"}},
		"a stage badge no load":     {with(func(f *webui.Feed[run, stage]) { f.StepBadge = webui.Select[stage, string]{Label: "O"} }), []string{"Feed.StepBadge", "Load"}},
		"a stage badge with a store": {with(func(f *webui.Feed[run, stage]) {
			f.StepBadge = webui.Select[stage, string]{Label: "O", Load: stageOutcome.Load, Store: func(*stage, []string) {}, Options: stageOutcome.Options}
		}), []string{"Feed.StepBadge", "Store"}},
		"a stage shown twice": {with(func(f *webui.Feed[run, stage]) { f.StepMeta = []webui.Accessor[stage]{stageName} }), []string{"Feed", "Call"}},
		"an action with no key": {with(func(f *webui.Feed[run, stage]) {
			f.Key = nil
			f.Actions = []webui.Control[run]{webui.Action[run]{Label: "Go", Run: func(context.Context, run) (webui.Outcome, error) { return webui.Success("x"), nil }}}
		}), []string{"Feed"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			refuses(t, editorErrors(t, tc.body), tc.names...)
		})
	}
}

func TestAnActionOfAFeedIsLeftOutOfTheItemsThatItsGuardRefusesAndDrawnGreyedForThoseItDisables(t *testing.T) {
	t.Parallel()

	only := func(label string, no error) webui.Action[run] {
		return webui.Action[run]{
			Label: label,
			Guard: func(_ context.Context, j run) error {
				if j.Status != "waiting" {
					return no
				}
				return nil
			},
			Run: func(context.Context, run) (webui.Outcome, error) { return webui.Success("x"), nil },
		}
	}
	f := runFeed(runs)
	f.Actions = []webui.Control[run]{only("Approve", errors.New("not waiting")), only("Hold", webui.Disabled("not waiting"))}
	p := pageOf(t, editorApp(f), "/admin/e")
	assert.Equal(t, len(p.ByRoleContaining("button", "Approve")), 1) // only the item that waits has it
	assert.Equal(t, len(p.ByRoleContaining("button", "Hold")), 3)    // the others have it greyed
}

func TestTheStepsOfAFeedAreBehindADisclosureThatIsClosedUnlessStepsOpenSaysOtherwise(t *testing.T) {
	t.Parallel()

	f := runFeed(runs)
	closed := serve(editorApp(f), http.MethodGet, "/admin/e").Body.String()
	assert.Equal(t, strings.Count(closed, `<details class="steps-box"`), 2) // an item with no steps has none
	assert.False(t, strings.Contains(closed, `<details class="steps-box" data-keep="p-j1-steps" open`))
	assert.Contains(t, closed, "2 steps")
	assert.Contains(t, closed, "3 steps")

	f.StepsOpen = true
	open := serve(editorApp(f), http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, open, `data-keep="p-j1-steps" open`)
}
