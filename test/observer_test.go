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

func (r *recorder) Observe(e observe.Event) {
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
	case observe.SearchSucceeded:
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

// An app has several Observers, each told of every event and taking what it cares about: here one notes everything and the other only the actions.
type actions struct {
	mu   sync.Mutex
	rows []string
}

func (a *actions) Observe(e observe.Event) {
	if e, ok := e.(observe.ActionAnswered); ok {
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
