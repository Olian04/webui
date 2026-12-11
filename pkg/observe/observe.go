// Package observe is what an app tells the program about what it does, so that the program can count it, time it or keep a record of it: an [Observer], which is given to an app as
// its App.Observers, and the [Event]s that it is told. It is its own package so that the events, which are what an app only needs to write an Observer of its own, are not names
// in the package that every app imports: most programs count with the [github.com/Olian04/webui/pkg/prom] package, or do not count, and never write one.
//
//	reg := prometheus.NewRegistry()
//	counter, err := prom.New(reg)
//	handler := webui.App{Observers: []observe.Observer{counter, auditLog}, Pages: pages}.MustCompile("/admin")
package observe

import (
	"context"
	"fmt"
	"time"
)

// Observer is told what an app does, so that the program can count and time it, or keep a record of it: with Prometheus, by the [github.com/Olian04/webui/pkg/prom] package, or with
// whatever else it uses, by an Observer of its own. It is told, and it only observes: nothing it does changes an answer, and the app serves none of what it collects. Set them as
// [webui.App.Observers], as many as the program has, each told of every event; left empty, an app counts nothing. Observe is called from many requests at once, so an Observer must be safe for
// concurrent use, and it is called as the app works, so it should not block. One that panics is recovered and logged, and the others are told all the same.
//
// What it is told is an [Event], one of a few small types that are listed below, and it tells them apart with a type switch:
//
//	func (o *counter) Observe(_ context.Context, e observe.Event) {
//		switch e := e.(type) {
//		case observe.RequestFinished:
//			o.requests.Add(e.Page, e.Status)
//		case observe.ActionAnswered:
//			o.actions.Add(e.Page, e.Result.String())
//		}
//	}
//
// An Observer that does not care about an event ignores it, and that is what lets the library tell it more: a later version that has a new kind of event, or a new field in
// one, changes nothing for an Observer that was written before it, which does not see the new event, and still builds. The release notes list what is new. That is also what lets
// one program have several, each for what it cares about: a counter for the requests, a log for the actions.
//
// The context is the request's, which the program's own middleware has put what it knows of the request in: who the visitor is, say, for an Observer that keeps an audit log of
// the actions. The events say what was done and where, and nothing of who did it, since the library does not know. The context is the request's, so it is cancelled when the visitor
// leaves, and an Observer that keeps what it is told after Observe returns does not keep the context.
//
// Every page is named by its path template, "/device/{id}", and never by the address that was asked for, so that what an Observer keys by does not grow with the data.
type Observer interface {
	Observe(ctx context.Context, e Event)
}

// Event is something that the app did and tells its [Observer]: a [RequestStarted], a [RequestFinished], a [PanelLoaded], an [ActionAnswered], an [Exported], a [Searched], a [SearchFailed] or a
// [NavFailed]. Only the library makes them, so an Observer is only ever handed one of these.
type Event interface {
	event()
}

// RequestStarted is a request to a page that was received, before it is answered, which is what counts the requests that are in flight. It is told for every request to a page, and
// not for the assets.
type RequestStarted struct{}

// RequestFinished is a request to a page that has been answered.
type RequestFinished struct {
	// Page is the page that answered, by its path template.
	Page string

	// Method is the request's HTTP method.
	Method string

	// Status is what the handler wrote, 200 for a handler that wrote none.
	Status int

	// Started is when the request was received.
	Started time.Time
}

// PanelLoaded is one of the application's own Load functions that has run.
type PanelLoaded struct {
	// Page is the page it is on, by its path template.
	Page string

	// Kind is what it loaded.
	Kind LoadKind

	// Started is when the Load was started.
	Started time.Time

	// Err is the error that it ended with, nil for none. A visitor who left makes a Load fail with [context.Canceled], which is not the application's fault.
	Err error
}

// ActionAnswered is an action that has been answered.
type ActionAnswered struct {
	// Page is the page it is on, by its path template.
	Page string

	// Result is what it came to.
	Result ActionResult
}

// Exported is a table that has been exported.
type Exported struct {
	// Page is the page it is on, by its path template.
	Page string

	// Format is what it was exported as.
	Format ExportFormat
}

// Searched is a search that has been answered, across every page that is searched.
type Searched struct {
	// Started is when it was started.
	Started time.Time
}

// SearchFailed is a page whose Search failed or timed out, and is left out of the results.
type SearchFailed struct {
	// Page is the page, by its path template.
	Page string
}

// NavFailed is a page whose NavEntries failed or timed out, and is left out of the sidebar.
type NavFailed struct {
	// Page is the page, by its path template.
	Page string
}

func (RequestStarted) event()  {}
func (RequestFinished) event() {}
func (PanelLoaded) event()     {}
func (ActionAnswered) event()  {}
func (Exported) event()        {}
func (Searched) event()        {}
func (SearchFailed) event()    {}
func (NavFailed) event()       {}

// LoadKind is what a [PanelLoaded] event is a Load of: a closed set, with a name for each that String says.
type LoadKind uint8

// The kinds.
const (
	LoadForm LoadKind = iota
	LoadEditor
	LoadTable
	LoadList
	LoadCards
	LoadCalendar
	LoadDiff
	LoadMarkdown
	LoadUpload
	LoadToolbar

	// LoadWhen is the condition of a [When].
	LoadWhen

	// LoadOptions is the options of a select that reads them.
	LoadOptions

	// LoadExport is the rows of a table that is exported.
	LoadExport
)

var loadKindNames = [...]string{"form", "editor", "table", "list", "cards", "calendar", "diff", "markdown", "upload", "toolbar", "when", "options", "export"}

// String is the kind's name, as a metric labels it: "form", "table", "when".
func (k LoadKind) String() string {
	if int(k) < len(loadKindNames) {
		return loadKindNames[k]
	}
	return fmt.Sprintf("LoadKind(%d)", uint8(k))
}

// ActionResult is what an action came to: a closed set, with a name for each that String says.
type ActionResult uint8

// The results.
const (
	ActionSuccess ActionResult = iota
	ActionWarning
	ActionFailure

	// ActionReject is a field that was refused by the action's own checks.
	ActionReject

	// ActionInvalid is an action that the rules of its fields refused before it ran.
	ActionInvalid

	// ActionDenied is an action that its Guard refused the visitor.
	ActionDenied

	// ActionError is an action whose Run failed.
	ActionError
)

var actionResultNames = [...]string{"success", "warning", "failure", "reject", "invalid", "denied", "error"}

// String is the result's name, as a metric labels it: "success", "denied".
func (r ActionResult) String() string {
	if int(r) < len(actionResultNames) {
		return actionResultNames[r]
	}
	return fmt.Sprintf("ActionResult(%d)", uint8(r))
}

// ExportFormat is what a table was exported as.
type ExportFormat uint8

// The formats.
const (
	ExportCSV ExportFormat = iota
	ExportJSON
)

// String is the format's name, as a metric labels it: "csv", "json".
func (f ExportFormat) String() string {
	switch f {
	case ExportCSV:
		return "csv"
	case ExportJSON:
		return "json"
	}
	return fmt.Sprintf("ExportFormat(%d)", uint8(f))
}
