package webui_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/Olian04/webui/pkg/observe"
	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
)

// recorder is an Observer of the program's own: it notes what it is told, and counts nothing with Prometheus.
type recorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *recorder) note(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, s)
}

func (r *recorder) Observe(e observe.Event) {
	switch e := e.(type) {
	case observe.RequestStarted:
		r.note("request started")
	case observe.RequestFinished:
		r.note("request " + e.Method + " " + e.Page + " " + http.StatusText(e.Status))
	case observe.LoadFinished:
		r.note("load " + e.Kind.String() + " " + e.Page + " failed=OK")
	case observe.LoadFailed:
		r.note("load " + e.Kind.String() + " " + e.Page + " failed=" + http.StatusText(http.StatusInternalServerError))
	case observe.ActionFinished:
		r.note("action " + e.Page + " " + e.Result.String())
	case observe.ActionFailed:
		r.note("action " + e.Page + " error")
	case observe.ExportFinished:
		r.note("export " + e.Page + " " + e.Format.String())
	case observe.SearchFinished:
		r.note("search")
	case observe.SearchPageFailed:
		r.note("search failed " + e.Page)
	case observe.NavEntriesFailed:
		r.note("nav failed " + e.Page)
	}
}
func (r *recorder) told() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.calls, "\n")
}

// An app tells its Observer what it does, and any Observer will do: one that the program writes, as well as the one that the prom package makes of a registry.
func TestAnAppTellsAnObserverOfTheProgramsOwnWhatItDoes(t *testing.T) {
	t.Parallel()

	var rec recorder
	h := webui.App{Observers: []observe.Observer{&rec}, Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: webui.Form[thing]{
		Load:   func(context.Context) (thing, webui.Loaded) { return thing{Name: "x"}, webui.Ready() },
		Fields: []webui.Accessor[thing]{thingName},
		Submit: webui.Action[thing]{Run: func(context.Context, thing) (webui.Outcome, error) { return webui.Success("done"), nil }},
	}}}}.MustCompile("/admin")

	assert.Equal(t, serve(h, http.MethodGet, "/admin/p").Code, http.StatusOK)
	assert.Equal(t, post(h, "/admin/p", formValues("_view", "p", "f0", "y")).Code, http.StatusSeeOther)

	told := rec.told()
	assert.Contains(t, told, "request started")
	assert.Contains(t, told, "load form /p failed=OK")
	assert.Contains(t, told, "request GET /p OK")
	assert.Contains(t, told, "action /p success")
	assert.Contains(t, told, "request POST /p See Other")
}

// An app has several Observers, each told of every event and taking what it cares about: here one notes everything and the other only the actions.
type actions struct {
	mu   sync.Mutex
	rows []string
}

func (a *actions) Observe(e observe.Event) {
	if e, ok := e.(observe.ActionFinished); ok {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.rows = append(a.rows, e.Page+" "+e.Result.String())
	}
}

func TestSeveralObserversEachTakeWhatTheyCareAbout(t *testing.T) {
	t.Parallel()

	var rec recorder
	var only actions
	h := webui.App{Observers: []observe.Observer{&rec, &only}, Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: webui.Form[thing]{
		Load:   func(context.Context) (thing, webui.Loaded) { return thing{Name: "x"}, webui.Ready() },
		Fields: []webui.Accessor[thing]{thingName},
		Submit: webui.Action[thing]{Run: func(context.Context, thing) (webui.Outcome, error) { return webui.Success("done"), nil }},
	}}}}.MustCompile("/admin")

	assert.Equal(t, post(h, "/admin/p", formValues("_view", "p", "f0", "y")).Code, http.StatusSeeOther)
	assert.Contains(t, rec.told(), "action /p success") // the first is told of everything
	assert.Contains(t, rec.told(), "request POST /p See Other")
	assert.Equal(t, strings.Join(only.rows, "|"), "/p success") // the second keeps the actions and nothing else
}

// The library does not link the Prometheus client for a program that does not count with it: it is in the prom package, which a program imports to use it.
func TestThePrometheusClientIsLinkedOnlyByTheProgramsThatImportTheProm(t *testing.T) {
	t.Parallel()

	out, err := exec.Command("go", "list", "-deps", "../pkg/webui").Output()
	if err != nil {
		t.Skipf("go list is not available: %v", err)
	}
	assert.False(t, strings.Contains(string(out), "prometheus"))
}

// correlations notes the correlation id of each event, in order, with the kind of event it was.
type correlations struct {
	mu   sync.Mutex
	rows []string
}

func (a *correlations) Observe(e observe.Event) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch e := e.(type) {
	case observe.RequestStarted:
		a.rows = append(a.rows, "started "+e.CorrelationID)
	case observe.LoadFinished:
		a.rows = append(a.rows, "loaded "+e.CorrelationID)
	case observe.ActionFinished:
		a.rows = append(a.rows, "answered "+e.CorrelationID)
	case observe.RequestFinished:
		a.rows = append(a.rows, "finished "+e.CorrelationID)
	}
}

// Every event of a request has the identifier that the request was given, which the app's own code reads from its context; another request has another.
func TestEveryEventOfARequestCarriesItsCorrelationIDAndTheAppReadsItFromTheContext(t *testing.T) {
	t.Parallel()

	var rec correlations
	var seen []string
	var mu sync.Mutex
	h := webui.App{Observers: []observe.Observer{&rec}, Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: webui.Form[thing]{
		Load: func(ctx context.Context) (thing, webui.Loaded) {
			mu.Lock()
			defer mu.Unlock()
			seen = append(seen, observe.CorrelationID(ctx))
			return thing{Name: "x"}, webui.Ready()
		},
		Fields: []webui.Accessor[thing]{thingName},
		Submit: webui.Action[thing]{Run: func(ctx context.Context, _ thing) (webui.Outcome, error) {
			mu.Lock()
			defer mu.Unlock()
			seen = append(seen, observe.CorrelationID(ctx))
			return webui.Success("done"), nil
		}},
	}}}}.MustCompile("/admin")

	assert.Equal(t, serve(h, http.MethodGet, "/admin/p").Code, http.StatusOK)
	assert.Equal(t, post(h, "/admin/p", formValues("_view", "p", "f0", "y")).Code, http.StatusSeeOther)

	id := func(row string) string { return row[strings.IndexByte(row, ' ')+1:] }
	get, post := id(rec.rows[0]), ""
	for _, r := range rec.rows {
		if strings.HasPrefix(r, "answered ") {
			post = id(r)
		}
	}
	assert.True(t, len(get) == 32 && post != "" && get != post)
	var gets, posts int
	for _, r := range rec.rows {
		switch id(r) {
		case get:
			gets++
		case post:
			posts++
		default:
			t.Fatalf("an event of neither request: %q", r)
		}
	}
	assert.True(t, gets >= 3 && posts >= 3) // started, a load and finished for each, and the action for the second
	assert.True(t, len(seen) >= 2 && seen[0] == get && seen[len(seen)-1] == post)
}

// The identifier is the application's whether or not it has an Observer: each callback of the application's own code is handed a context that carries it, to use as the trace identifier
// toward the services that it calls, and a line of the log that is about the request carries it.
func TestEveryCallbackIsHandedTheCorrelationIDAndTheLogCarriesIt(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	seen := map[string]string{}
	note := func(where string, ctx context.Context) {
		mu.Lock()
		defer mu.Unlock()
		seen[where] = observe.CorrelationID(ctx)
	}
	var logged bytes.Buffer
	h := webui.App{Logger: slog.New(slog.NewTextHandler(&logged, nil)), Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p",
		Guard: func(ctx context.Context, _ webui.NoArgs) error { note("page guard", ctx); return nil },
		View: webui.Form[thing]{
			Load: func(ctx context.Context) (thing, webui.Loaded) {
				note("load", ctx)
				return thing{Name: "x"}, webui.Ready()
			},
			Fields: []webui.Accessor[thing]{thingName},
			Submit: webui.Action[thing]{
				Guard: func(ctx context.Context, _ thing) error { note("action guard", ctx); return nil },
				Run: func(ctx context.Context, _ thing) (webui.Outcome, error) {
					note("run", ctx)
					return webui.Outcome{}, errors.New("db down")
				},
			},
		}}}}.MustCompile("/admin")

	assert.Equal(t, serve(h, http.MethodGet, "/admin/p").Code, http.StatusOK)
	post(h, "/admin/p", formValues("_view", "p", "f0", "y"))

	mu.Lock()
	defer mu.Unlock()
	for _, where := range []string{"page guard", "load", "action guard", "run"} {
		assert.True(t, len(seen[where]) == 32)
	}
	assert.Contains(t, logged.String(), "correlation_id="+seen["run"]) // the failed action is logged with the id that its Run was handed
}

// An app with no Observer has the identifier all the same.
func TestAnAppWithNoObserverHasACorrelationIDToo(t *testing.T) {
	t.Parallel()

	var got string
	h := webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: webui.Form[thing]{
		Load: func(ctx context.Context) (thing, webui.Loaded) {
			got = observe.CorrelationID(ctx)
			return thing{}, webui.Ready()
		},
		Fields: []webui.Accessor[thing]{thingName},
	}}}}.MustCompile("/admin")
	assert.Equal(t, serve(h, http.MethodGet, "/admin/p").Code, http.StatusOK)
	assert.Equal(t, len(got), 32)
}

// all keeps every event, to see how they pair.
type all struct {
	mu sync.Mutex
	es []observe.Event
}

func (a *all) Observe(e observe.Event) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.es = append(a.es, e)
}

// Every Started that the runtime tells is ended by one Finished or Failed with the same OperationID and no other, whatever the request came to: nothing is left started.
func TestEveryStartedTheRuntimeTellsIsEndedByOneFinishedOrFailedOfItsSpan(t *testing.T) {
	t.Parallel()

	var rec all
	broken := webui.Page[webui.NoArgs]{Path: "/broken", View: webui.Form[thing]{
		Load:   func(context.Context) (thing, webui.Loaded) { return thing{}, webui.Ready() },
		Fields: []webui.Accessor[thing]{thingName},
		Submit: webui.Action[thing]{Run: func(context.Context, thing) (webui.Outcome, error) { return webui.Outcome{}, errors.New("db down") }},
	}}
	ok := webui.Page[webui.NoArgs]{Path: "/ok", View: webui.Form[thing]{
		Load:   func(context.Context) (thing, webui.Loaded) { return thing{Name: "x"}, webui.Ready() },
		Fields: []webui.Accessor[thing]{thingName},
		Submit: webui.Action[thing]{
			Guard: func(context.Context, thing) error { return errors.New("no") },
			Run:   func(context.Context, thing) (webui.Outcome, error) { return webui.Success("done"), nil },
		},
	}}
	h := webui.App{Observers: []observe.Observer{&rec}, Pages: webui.Pages{broken, ok}}.MustCompile("/admin")

	serve(h, http.MethodGet, "/admin/ok")
	post(h, "/admin/ok", formValues("_view", "ok", "f0", "y"))         // refused by its Guard
	post(h, "/admin/broken", formValues("_view", "broken", "f0", "y")) // its Run fails
	post(h, "/admin/ok", formValues("_view", "ok", "f0", ""))
	serve(h, http.MethodGet, "/admin/missing")

	rec.mu.Lock()
	defer rec.mu.Unlock()
	started, ended := map[string]string{}, map[string]int{}
	for _, e := range rec.es {
		v := reflect.ValueOf(e)
		name, span := v.Type().Name(), v.FieldByName("OperationID").String()
		switch {
		case strings.HasSuffix(name, "Started"):
			assert.True(t, started[span] == "")
			started[span] = strings.TrimSuffix(name, "Started")
		default:
			ended[span]++
			subject := strings.TrimSuffix(strings.TrimSuffix(name, "Finished"), "Failed")
			assert.Equal(t, started[span], subject) // the span's Started is of the same subject, and was told before
		}
	}
	assert.True(t, len(started) > 6)
	for span := range started {
		assert.Equal(t, ended[span], 1)
	}
}
