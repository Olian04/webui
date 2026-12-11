package webui_test

import (
	"context"
	"net/http"
	"os/exec"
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

func (r *recorder) Observe(_ context.Context, e observe.Event) {
	switch e := e.(type) {
	case observe.RequestStarted:
		r.note("request started")
	case observe.RequestFinished:
		r.note("request " + e.Method + " " + e.Page + " " + http.StatusText(e.Status))
	case observe.PanelLoaded:
		r.note("load " + e.Kind.String() + " " + e.Page + " failed=" + http.StatusText(map[bool]int{true: 500, false: 200}[e.Err != nil]))
	case observe.ActionAnswered:
		r.note("action " + e.Page + " " + e.Result.String())
	case observe.Exported:
		r.note("export " + e.Page + " " + e.Format.String())
	case observe.Searched:
		r.note("search")
	case observe.SearchFailed:
		r.note("search failed " + e.Page)
	case observe.NavFailed:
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

// The context that an Observer is handed is the request's, with what the program's own middleware put in it: that is how an Observer that keeps an audit log learns who did what,
// which the events do not say.
type visitorKey struct{}

type audit struct {
	mu   sync.Mutex
	rows []string
}

func (a *audit) Observe(ctx context.Context, e observe.Event) {
	if e, ok := e.(observe.ActionAnswered); ok {
		a.mu.Lock()
		defer a.mu.Unlock()
		who, _ := ctx.Value(visitorKey{}).(string)
		a.rows = append(a.rows, who+" "+e.Page+" "+e.Result.String())
	}
}

func TestSeveralObserversEachTakeWhatTheyCareAboutAndAnAuditOneKnowsTheVisitorFromTheRequestsContext(t *testing.T) {
	t.Parallel()

	var rec recorder
	var trail audit
	app := webui.App{Observers: []observe.Observer{&rec, &trail}, Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: webui.Form[thing]{
		Load:   func(context.Context) (thing, webui.Loaded) { return thing{Name: "x"}, webui.Ready() },
		Fields: []webui.Accessor[thing]{thingName},
		Submit: webui.Action[thing]{Run: func(context.Context, thing) (webui.Outcome, error) { return webui.Success("done"), nil }},
	}}}}.MustCompile("/admin")
	// The program's middleware says who the visitor is, as the request's context.
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), visitorKey{}, "alice")))
	})

	assert.Equal(t, post(h, "/admin/p", formValues("_view", "p", "f0", "y")).Code, http.StatusSeeOther)
	assert.Contains(t, rec.told(), "action /p success")                // the first is told of everything
	assert.Equal(t, strings.Join(trail.rows, "|"), "alice /p success") // the second keeps only the actions, and who did them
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
