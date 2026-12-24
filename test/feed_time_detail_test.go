package webui_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// leg is a step with a time and an output, and batch is the item that holds them: what a feed's Time and a step's Time and Detail are about.
type leg struct {
	Name, Output string
	At           time.Time
}

type batch struct {
	ID, Title string
	Started   time.Time
	Phases    []leg
}

var (
	at0        = time.Date(2026, 10, 9, 11, 27, 0, 0, time.UTC)
	batchTime  = webui.Time[batch]{Label: "Started", Load: func(b batch) time.Time { return b.Started }, Format: func(t time.Time) string { return t.Format("15:04") }}
	legName    = webui.String[leg]{Label: "Phase", Load: func(p leg) string { return p.Name }}
	legTime    = webui.Time[leg]{Label: "Ended", Load: func(p leg) time.Time { return p.At }}
	legLog     = webui.String[leg]{Label: "Output", Load: func(p leg) string { return p.Output }}
	batchTitle = webui.String[batch]{Label: "Batch", Load: func(b batch) string { return b.Title }}
)

// batchFeed is a feed of batches with their legs, which set says more of.
func batchFeed(rows []batch, set func(*webui.Feed[batch, leg])) webui.Feed[batch, leg] {
	f := webui.Feed[batch, leg]{
		Title: "Batches", Headline: batchTitle, Key: func(b batch) string { return b.ID },
		Steps: func(b batch) []leg { return b.Phases }, StepHeadline: legName,
		Loader: webui.RowsLoader[batch]{Load: func(context.Context) ([]batch, webui.Loaded) { return rows, webui.Ready() }},
	}
	if set != nil {
		set(&f)
	}
	return f
}

func TestAFeedDrawsTheTimeOfAnItemAndAStepHappenedAtTheRightOfTheirHeadsAndAnOutputBehindADisclosure(t *testing.T) {
	t.Parallel()

	rows := []batch{
		{ID: "b1", Title: "Import", Started: at0, Phases: []leg{{"read", "42 rows", at0.Add(time.Minute)}, {"write", "", at0.Add(2 * time.Minute)}}},
		{ID: "b2", Title: "Export"}, // no time and no steps
	}
	rec := serve(editorApp(batchFeed(rows, func(f *webui.Feed[batch, leg]) { f.Time, f.StepTime, f.StepDetail = batchTime, legTime, legLog })), http.MethodGet, "/admin/e")
	assert.Equal(t, rec.Code, http.StatusOK)
	body := rec.Body.String()
	page.Parse(t, body)

	// The item's moment is a <time> with the moment in it, in the app's words, and an item that has none is drawn without one.
	assert.Contains(t, body, `<time datetime="2026-10-09T11:27:00Z"`)
	assert.Contains(t, body, ">11:27<")
	assert.Equal(t, strings.Count(body, `class="item-time"`), 3) // the item and its two steps; the second item has none
	// A step's moment is in the head of the step, and the head has it before the status.
	assert.True(t, strings.Index(body, `class="item-time"`) > strings.Index(body, "Import") && strings.Index(body, `class="item-time"`) < strings.Index(body, ">read<"))
	// An output is behind a disclosure that is closed, headed by its label, for a step that has one, and for no other.
	assert.Equal(t, strings.Count(body, `<details class="step-detail"`), 1)
	assert.Contains(t, body, "<summary>Output</summary>")
	assert.Contains(t, body, "42 rows")
	assert.False(t, strings.Contains(body, `<details class="step-detail" open`))
	// What names the disclosure outlives the page: the panel, the item's key and the step.
	assert.Contains(t, body, `data-keep="p-b1-s0"`)
}

func TestAFeedWithoutTimeOrDetailDrawsNeither(t *testing.T) {
	t.Parallel()

	rec := serve(editorApp(batchFeed([]batch{{ID: "b1", Title: "Import", Phases: []leg{{Name: "read"}}}}, nil)), http.MethodGet, "/admin/e")
	assert.Equal(t, rec.Code, http.StatusOK)
	body := rec.Body.String()
	assert.False(t, strings.Contains(body, `class="item-time"`))
	assert.False(t, strings.Contains(body, "step-detail"))
}

func TestATimeOrADetailThatCannotBeDrawnIsACompileError(t *testing.T) {
	t.Parallel()

	rows := []batch{{ID: "b1", Title: "Import"}}
	for name, tc := range map[string]struct {
		set   func(*webui.Feed[batch, leg])
		names []string
	}{
		"a time with no load":   {func(f *webui.Feed[batch, leg]) { f.Time = webui.Time[batch]{Label: "Started"} }, []string{"Feed.Time"}},
		"a step time no load":   {func(f *webui.Feed[batch, leg]) { f.StepTime = webui.Time[leg]{Label: "Ended"} }, []string{"Feed.StepTime"}},
		"a detail with no load": {func(f *webui.Feed[batch, leg]) { f.StepDetail = webui.String[leg]{Label: "Output"} }, []string{"Feed.StepDetail"}},
		"a detail as a label of another": {func(f *webui.Feed[batch, leg]) {
			f.StepDetail = webui.String[leg]{Label: "Phase", Load: legLog.Load}
		}, []string{"Feed", "Phase"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			refuses(t, editorErrors(t, batchFeed(rows, tc.set)), tc.names...)
		})
	}
}
