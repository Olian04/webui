package webui

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"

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
		o.Load(ctx, "/p", name)(nil)
	}
	for _, name := range ir.Results {
		o.Action(ctx, "/p")(name, nil)
	}
	for _, name := range ir.Formats {
		o.Export(ctx, "/p", name)(nil)
	}
	told := 2 * (len(ir.LoadKinds) + len(ir.Results) + len(ir.Formats)) // each is a Started and a Finished
	assert.Equal(t, len(got.got), told)                                 // none was dropped

	// What a name is not one of is not told, and is not made into a kind it is not.
	o.Load(ctx, "/p", "nothing")(nil)
	assert.Equal(t, len(got.got), told)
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
	o.Action(ctx, "/p")(ir.ResultDenied, nil)
	o.NavEntries(ctx, "/q")(errors.New("down"))
	for _, got := range []*events{&first, &last} {
		assert.Equal(t, len(got.got), 4)
		assert.Equal(t, got.got[1].(observe.ActionFinished).Result, observe.ActionDenied)
		assert.Equal(t, got.got[3].(observe.NavEntriesFailed).Page, "/q")
	}
	assert.Equal(t, strings.Count(log.String(), "an Observer panicked"), 4) // twice for each of the two operations: its Started and its end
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

// Every event of a request carries the identifier that the request's context carries, and a Started and the Finished or Failed that ends it carry one OperationID, which no other operation has.
func TestEveryEventCarriesTheCorrelationIDOfItsContextAndAPairTheSameOperationID(t *testing.T) {
	t.Parallel()

	ctx := correlation.With(context.Background(), "an-id")
	var got events
	o := observerOf([]observe.Observer{&got}, nil)
	o.Begin(ctx, "/p", "GET")(200)
	o.Load(ctx, "/p", ir.LoadForm)(nil)
	o.Load(ctx, "/p", ir.LoadTable)(errors.New("down"))
	o.Action(ctx, "/p")(ir.ResultSuccess, nil)
	o.Action(ctx, "/p")("", errors.New("down"))
	o.Export(ctx, "/p", ir.FormatCSV)(nil)
	o.Export(ctx, "/p", ir.FormatJSON)(errors.New("down"))
	o.Search(ctx)()
	o.SearchPage(ctx, "/p")(nil)
	o.SearchPage(ctx, "/p")(errors.New("down"))
	o.NavEntries(ctx, "/p")(nil)
	o.NavEntries(ctx, "/p")(errors.New("down"))
	assert.Equal(t, len(got.got), 24) // 12 operations, each a Started and an end
	spans := map[string]int{}
	for i, e := range got.got {
		v := reflect.ValueOf(e)
		assert.Equal(t, v.FieldByName("CorrelationID").String(), "an-id")
		span := v.FieldByName("OperationID").String()
		assert.True(t, len(span) == 16)
		spans[span]++
		if i%2 == 1 { // the end of the operation that the event before it started
			assert.Equal(t, span, reflect.ValueOf(got.got[i-1]).FieldByName("OperationID").String())
		}
	}
	assert.Equal(t, len(spans), 12) // each operation has a span of its own
	for _, n := range spans {
		assert.Equal(t, n, 2)
	}
}
