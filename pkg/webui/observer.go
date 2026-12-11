package webui

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/pkg/observe"
)

// loadKinds is the kind that the runtime's name stands for.
var loadKinds = map[string]observe.LoadKind{
	ir.LoadForm: observe.LoadForm, ir.LoadEditor: observe.LoadEditor, ir.LoadTable: observe.LoadTable, ir.LoadList: observe.LoadList, ir.LoadCards: observe.LoadCards,
	ir.LoadCalendar: observe.LoadCalendar, ir.LoadDiff: observe.LoadDiff, ir.LoadMarkdown: observe.LoadMarkdown, ir.LoadUpload: observe.LoadUpload,
	ir.LoadToolbar: observe.LoadToolbar, ir.LoadWhen: observe.LoadWhen, ir.LoadOptions: observe.LoadOptions, ir.LoadExport: observe.LoadExport,
}

// actionResults is the result that the runtime's name stands for.
var actionResults = map[string]observe.ActionResult{
	ir.ResultSuccess: observe.ActionSuccess, ir.ResultWarning: observe.ActionWarning, ir.ResultFailure: observe.ActionFailure, ir.ResultReject: observe.ActionReject,
	ir.ResultInvalid: observe.ActionInvalid, ir.ResultDenied: observe.ActionDenied, ir.ResultError: observe.ActionError,
}

// observing is the [observe.Observer]s as the runtime is told: the runtime says what happened in plain values, and this makes of each the [observe.Event] that every Observer is handed. The names that
// the runtime gives are the ones that the String methods of the observe package say.
type observing struct {
	os  []observe.Observer
	log *slog.Logger
}

func observerOf(os []observe.Observer, log *slog.Logger) ir.Observer {
	if len(os) == 0 {
		return nil
	}
	return observing{os, log}
}

// tell hands an event to each Observer, in order. One that panics is logged and the rest are told all the same: what counts is not a reason for a request to fail.
func (v observing) tell(e observe.Event) {
	for _, o := range v.os {
		func() {
			defer func() {
				if r := recover(); r != nil && v.log != nil {
					v.log.Error("webui: an Observer panicked", "event", fmt.Sprintf("%T", e), "panic", r)
				}
			}()
			o.Observe(e)
		}()
	}
}

func (v observing) Begin() func(page, method string, status int, started time.Time) {
	v.tell(observe.RequestStarted{})
	return func(page, method string, status int, started time.Time) {
		v.tell(observe.RequestFinished{Page: page, Method: method, Status: status, Started: started})
	}
}

func (v observing) Load(page, kind string, started time.Time, err error) {
	if k, ok := loadKinds[kind]; ok {
		v.tell(observe.PanelLoaded{Page: page, Kind: k, Started: started, Err: err})
	}
}

func (v observing) Action(page, result string) {
	if r, ok := actionResults[result]; ok {
		v.tell(observe.ActionAnswered{Page: page, Result: r})
	}
}

func (v observing) Export(page, format string) {
	switch format {
	case "csv":
		v.tell(observe.Exported{Page: page, Format: observe.ExportCSV})
	case "json":
		v.tell(observe.Exported{Page: page, Format: observe.ExportJSON})
	}
}

func (v observing) Search(started time.Time) {
	v.tell(observe.SearchSucceeded{Started: started})
}
func (v observing) SearchFailed(page string) {
	v.tell(observe.SearchFailed{Page: page})
}
func (v observing) NavFailed(page string) {
	v.tell(observe.NavFailed{Page: page})
}
