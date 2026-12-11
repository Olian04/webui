// Package observe is what an app tells the program about what it does, so that the program can count it, time it or keep a record of it: an [Observer], which is given to an app as
// its App.Observers, and the [Event]s that it is told. It is its own package so that the events, which are what an app only needs to write an Observer of its own, are not names
// in the package that every app imports: most programs count with the [github.com/Olian04/webui/pkg/prom] package, or do not count, and never write one.
//
//	reg := prometheus.NewRegistry()
//	counter, err := prom.New(reg)
//	handler := webui.App{Observers: []observe.Observer{counter, activityLog}, Pages: pages}.MustCompile("/admin")
package observe

import (
	"context"
	"fmt"
	"time"

	"github.com/Olian04/webui/internal/correlation"
)

// Observer is told what an app does, so that the program can count and time it, or keep a record of it: with Prometheus, by the [github.com/Olian04/webui/pkg/prom] package, or with
// whatever else it uses, by an Observer of its own. It is told, and it only observes: nothing it does changes an answer, and the app serves none of what it collects. Set them as
// [webui.App.Observers], as many as the program has, each told of every event; left empty, an app counts nothing. Observe is called from many requests at once, so an Observer must be safe for
// concurrent use, and it is called as the app works, so it should not block. One that panics is recovered and logged, and the others are told all the same.
//
// What it is told is an [Event], one of a few small types that are listed below, and it tells them apart with a type switch:
//
//	func (o *counter) Observe(e observe.Event) {
//		switch e := e.(type) {
//		case observe.RequestFinished:
//			o.requests.Add(e.Page, e.Status)
//		case observe.ActionFinished:
//			o.actions.Add(e.Page, e.Result.String())
//		}
//	}
//
// An Observer that does not care about an event ignores it, and that is what lets the library tell it more: a later version that has a new kind of event, or a new field in
// one, changes nothing for an Observer that was written before it, which does not see the new event, and still builds. The release notes list what is new. That is also what lets
// one program have several, each for what it cares about: a counter for the requests, a log for the actions.
//
// What an Observer is told is what each event says and nothing more: the library hands it no request, no context and nothing of the visitor, since an Observer is often written by
// someone other than the program that runs it, and what is not in an event is not exposed to it.
//
// Every page is named by its path template, "/device/{id}", and never by the address that was asked for, so that what an Observer keys by does not grow with the data.
type Observer interface {
	Observe(e Event)
}

// CorrelationID is the identifier of the request that ctx belongs to: a UUID that the library makes when it receives the request, which every context that the application's own code is handed
// carries (a Load, a Run, a Guard, a Format), that the request's events carry in their CorrelationID, and that the lines of the log that are about it carry as "correlation_id". Use it as the
// trace identifier of the calls that the request makes to other services, so that what they log can be joined to what this app logged. It is "" for a context that is not a request's.
//
// It is the library's own: the app does not take one from a header of the request, since a visitor who chose it could make two requests one.
func CorrelationID(ctx context.Context) string { return correlation.From(ctx) }

// Event is something that the app did and tells its [Observer]: a [RequestStarted], a [RequestFinished], a [LoadFinished], an [ActionFinished], an [ExportFinished], a [SearchFinished], a [SearchFailed] or a
// [NavEntriesFailed]. Only the library makes them, so an Observer is only ever handed one of these.
//
// Every event is named <Subject><Outcome>, and nothing else. The Subject is one of the app's operations: Request, Load, Action, Export, Search or NavEntries. The Outcome is one of three words:
//
//   - Started: it began. Only a Request has one, since it is what counts the requests that are in flight.
//   - Finished: it ran to its end, whatever it came to. What it came to is a field of the event (Status, Err, Result, Format), and never a different name.
//   - Failed: a page's part of a whole that was left out of it (its Search, its NavEntries), told once for each page, in the request whose answer is without it. It has the Page.
//
// So an event that is added is one of these words after one of these subjects, which a test of this package enforces.
type Event interface {
	event()
}

// RequestStarted is a request to a page that was received, before it is answered, which is what counts the requests that are in flight. It is told for every request to a page, and
// not for the assets.
type RequestStarted struct {
	// CorrelationID is the identifier of the request that this happened in, a UUID that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string
}

// RequestFinished is a request to a page that has been answered.
type RequestFinished struct {
	// CorrelationID is the identifier of the request that this happened in, a UUID that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// Page is the page that answered, by its path template.
	Page string

	// Method is the request's HTTP method.
	Method string

	// Status is what the handler wrote, 200 for a handler that wrote none.
	Status int

	// Started is when the request was received.
	Started time.Time
}

// LoadFinished is one of the application's own Load functions that has run to its end, whether it returned an error or not (Err).
type LoadFinished struct {
	// CorrelationID is the identifier of the request that this happened in, a UUID that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// Page is the page it is on, by its path template.
	Page string

	// Kind is what it loaded.
	Kind LoadKind

	// Started is when the Load was started.
	Started time.Time

	// Err is the error that it ended with, nil for none. A visitor who left makes a Load fail with [context.Canceled], which is not the application's fault.
	Err error
}

// ActionFinished is an action that has been answered, with what it came to (Result).
type ActionFinished struct {
	// CorrelationID is the identifier of the request that this happened in, a UUID that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// Page is the page it is on, by its path template.
	Page string

	// Result is what it came to.
	Result ActionResult
}

// ExportFinished is a table that has been exported, as the Format says.
type ExportFinished struct {
	// CorrelationID is the identifier of the request that this happened in, a UUID that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// Page is the page it is on, by its path template.
	Page string

	// Format is what it was exported as.
	Format ExportFormat
}

// SearchFinished is a search that has been answered, across every page that is searched. A page whose part of it failed is a [SearchFailed], and the search is finished all the same.
type SearchFinished struct {
	// CorrelationID is the identifier of the request that this happened in, a UUID that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// Started is when it was started.
	Started time.Time
}

// SearchFailed is a page whose Search failed or timed out, and is left out of the results.
type SearchFailed struct {
	// CorrelationID is the identifier of the request that this happened in, a UUID that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// Page is the page, by its path template.
	Page string
}

// NavEntriesFailed is a page whose NavEntries failed or timed out, and is left out of the sidebar.
type NavEntriesFailed struct {
	// CorrelationID is the identifier of the request that this happened in, a UUID that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// Page is the page, by its path template.
	Page string
}

func (RequestStarted) event()   {}
func (RequestFinished) event()  {}
func (LoadFinished) event()     {}
func (ActionFinished) event()   {}
func (ExportFinished) event()   {}
func (SearchFinished) event()   {}
func (SearchFailed) event()     {}
func (NavEntriesFailed) event() {}

// LoadKind is what a [LoadFinished] event is a Load of: a closed set, with a name for each that String says.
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
