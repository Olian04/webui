package webui

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Olian04/webui/internal/correlation"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/pkg/observe"
	"github.com/Olian04/webui/test/util/assert"
)

// events is an Observer that keeps what it is told.
type events struct{ got []observe.Event }

func (e *events) Observe(ev observe.Event) { e.got = append(e.got, ev) }

// Every name that the runtime tells an Observer is one that a public type has, and says as String: a kind, a result or a format that was
// added to the runtime and not here would be left unobserved without a word.
func TestEveryNameTheRuntimeTellsAnObserverIsOneThatTheEventsHave(t *testing.T) {
	t.Parallel()

	for _, name := range ir.LoadKinds {
		assert.Equal(t, loadKinds[name].String(), name) // the type that stands for it says the same name
	}
	assert.Equal(t, len(loadKinds), len(ir.LoadKinds))
	for _, name := range ir.Results {
		assert.Equal(t, actionResults[name].String(), name)
	}
	assert.Equal(t, len(actionResults), len(ir.Results))
	assert.Equal(t, observe.ExportCSV.String(), ir.FormatCSV)
	assert.Equal(t, observe.ExportJSON.String(), ir.FormatJSON)
	assert.Equal(t, len(ir.Formats), 2)

	ctx := context.Background()
	var got events
	o := observerOf([]observe.Observer{&got}, nil)
	for _, name := range ir.LoadKinds {
		o.Load(ctx, "/p", name, time.Time{}, nil)
	}
	for _, name := range ir.Results {
		o.Action(ctx, "/p", name)
	}
	for _, name := range ir.Formats {
		o.Export(ctx, "/p", name)
	}
	assert.Equal(t, len(got.got), len(ir.LoadKinds)+len(ir.Results)+len(ir.Formats)) // none was dropped

	// What a name is not one of is not told, and is not made into a kind it is not.
	o.Load(ctx, "/p", "nothing", time.Time{}, nil)
	assert.Equal(t, len(got.got), len(ir.LoadKinds)+len(ir.Results)+len(ir.Formats))
}

func TestAnAppWithNoObserverHasNoneTold(t *testing.T) {
	t.Parallel()

	assert.True(t, observerOf(nil, nil) == nil)
}

// Each Observer is told every event, in the order they are given, and one that panics is logged and does not keep the others from being told.
func TestEveryObserverIsToldAndOneThatPanicsDoesNotStopTheRest(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var first, last events
	var log bytes.Buffer
	o := observerOf([]observe.Observer{&first, panicking{}, &last}, slog.New(slog.NewTextHandler(&log, nil)))
	o.Action(ctx, "/p", ir.ResultDenied)
	o.NavEntriesFailed(ctx, "/q")
	for _, got := range []*events{&first, &last} {
		assert.Equal(t, len(got.got), 2)
		assert.Equal(t, got.got[0].(observe.ActionFinished).Result, observe.ActionDenied)
		assert.Equal(t, got.got[1].(observe.NavEntriesFailed).Page, "/q")
	}
	assert.Equal(t, strings.Count(log.String(), "an Observer panicked"), 2)
}

type panicking struct{}

func (panicking) Observe(observe.Event) { panic("boom") }

// A nil Observer is a declaration's mistake, found when the app is compiled.
func TestANilObserverIsRefusedAtCompile(t *testing.T) {
	t.Parallel()

	_, err := App{Observers: []observe.Observer{nil}, Pages: Pages{Page[NoArgs]{Path: "/", View: Stack{}}}}.Compile("/admin")
	assert.True(t, errors.Is(err, ErrNil))
	assert.Contains(t, err.Error(), "App.Observers[0]")
}

// Every event of a request carries the identifier that the request's context carries.
func TestEveryEventCarriesTheCorrelationIDOfItsContext(t *testing.T) {
	t.Parallel()

	ctx := correlation.With(context.Background(), "an-id")
	var got events
	o := observerOf([]observe.Observer{&got}, nil)
	o.Begin(ctx)(" /p", "GET", 200, time.Time{})
	o.Load(ctx, "/p", ir.LoadForm, time.Time{}, nil)
	o.Action(ctx, "/p", ir.ResultSuccess)
	o.Export(ctx, "/p", ir.FormatCSV)
	o.Search(ctx, time.Time{})
	o.SearchFailed(ctx, "/p")
	o.NavEntriesFailed(ctx, "/p")
	assert.Equal(t, len(got.got), 8)
	for _, e := range got.got {
		assert.Equal(t, reflect.ValueOf(e).FieldByName("CorrelationID").String(), "an-id")
	}
}
