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

func batchFeed(rows []batch, steps webui.Steps[batch, leg], when webui.Accessor[batch]) webui.Feed[batch] {
	return webui.Feed[batch]{
		Title: "Batches", Headline: batchTitle, Key: func(b batch) string { return b.ID }, Time: when, Steps: steps,
		Loader: webui.RowsLoader[batch]{Load: func(context.Context) ([]batch, webui.Loaded) { return rows, webui.Ready() }},
	}
}

func TestAFeedDrawsTheTimeOfAnItemAndAStepHappenedAtTheRightOfTheirHeadsAndAnOutputBehindADisclosure(t *testing.T) {
	t.Parallel()

	rows := []batch{
		{ID: "b1", Title: "Import", Started: at0, Phases: []leg{{"read", "42 rows", at0.Add(time.Minute)}, {"write", "", at0.Add(2 * time.Minute)}}},
		{ID: "b2", Title: "Export"}, // no time and no steps
	}
	steps := webui.Steps[batch, leg]{Load: func(b batch) []leg { return b.Phases }, Headline: legName, Time: legTime, Detail: legLog}
	rec := serve(editorApp(batchFeed(rows, steps, batchTime)), http.MethodGet, "/admin/e")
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

	steps := webui.Steps[batch, leg]{Load: func(b batch) []leg { return b.Phases }, Headline: legName}
	rec := serve(editorApp(batchFeed([]batch{{ID: "b1", Title: "Import", Phases: []leg{{Name: "read"}}}}, steps, nil)), http.MethodGet, "/admin/e")
	assert.Equal(t, rec.Code, http.StatusOK)
	body := rec.Body.String()
	assert.False(t, strings.Contains(body, `class="item-time"`))
	assert.False(t, strings.Contains(body, "step-detail"))
}

func TestATimeOrADetailThatCannotBeDrawnIsACompileError(t *testing.T) {
	t.Parallel()

	rows := []batch{{ID: "b1", Title: "Import"}}
	load := func(b batch) []leg { return b.Phases }
	for name, tc := range map[string]struct {
		body  webui.View
		names []string
	}{
		"a time with no load":   {batchFeed(rows, webui.Steps[batch, leg]{Load: load, Headline: legName}, webui.Time[batch]{Label: "Started"}), []string{"Feed.Time"}},
		"a step time no load":   {batchFeed(rows, webui.Steps[batch, leg]{Load: load, Headline: legName, Time: webui.Time[leg]{Label: "Ended"}}, nil), []string{"Feed.Steps.Time"}},
		"a detail with no load": {batchFeed(rows, webui.Steps[batch, leg]{Load: load, Headline: legName, Detail: webui.String[leg]{Label: "Output"}}, nil), []string{"Feed.Steps.Detail"}},
		"a detail as a label of another": {batchFeed(rows, webui.Steps[batch, leg]{Load: load, Headline: legName,
			Detail: webui.String[leg]{Label: "Phase", Load: legLog.Load}}, nil), []string{"Feed.Steps", "Phase"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			refuses(t, editorErrors(t, tc.body), tc.names...)
		})
	}
}
