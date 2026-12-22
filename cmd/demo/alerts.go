package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Olian04/webui/pkg/lang"
	"github.com/Olian04/webui/pkg/webui"
)

var (
	AlertID = webui.String[Alert]{
		Label: "ID",
		Load:  func(a Alert) string { return a.ID },
	}
	// A Select that is read is its value as a badge, in the tone of its option.
	Severity = webui.Select[Alert, AlertSeverity]{
		Label: "Severity",
		Load:  func(a Alert) []AlertSeverity { return []AlertSeverity{a.Severity} },
		Options: []webui.Option[AlertSeverity]{
			{Value: SeverityCritical, Tone: webui.ToneCritical}, {Value: SeverityWarning, Tone: webui.ToneWarning}, {Value: SeverityInfo},
		},
	}
	AlertDevice = webui.String[Alert]{
		Label: "Device",
		Load:  func(a Alert) string { return a.Device },
	}
	Message = webui.String[Alert]{
		Label: "Message",
		Load:  func(a Alert) string { return a.Message },
	}
	// A Code is a value coloured as code, on the server, so the colours are in the first
	// paint and a table that sorts, filters and exports it still does so by the text.
	// PromQL is a language the code editor lacks and the server has.
	Condition = webui.Code[Alert]{
		Label:    "Condition",
		Language: lang.PromQL,
		Load:     func(a Alert) string { return a.Condition },
	}
	// A Markdown is a text set as markup where it is read, in a field: the structure the author gave it (a list, emphasis, a link to a page of the app) is drawn, and raw HTML never is. In a
	// table it would be its text, sorted, filtered and exported as written.
	Response = webui.Markdown[Alert]{
		Label: "Response",
		Load: func(a Alert) string {
			if a.Severity == SeverityCritical {
				return "**Page the on-call engineer now.**\n\n1. Check the [device](/devices) the alert names.\n2. Acknowledge the alert here once someone is on it.\n3. Write down what you did in the [activity](/activity)."
			}
			return "Look at the [device](/devices) during working hours: *nothing is down*. Acknowledge the alert here when you have."
		},
	}
	// A URL is a link, because the page says so: no other accessor makes a link of its
	// value. It opens in a new tab, and only a path, http, https or mailto address is
	// ever one.
	Runbook = webui.URL[Alert]{
		Label: "Runbook",
		Text:  "Open the runbook",
		Load:  func(a Alert) string { return "https://example.com/runbooks/" + string(a.Severity) },
	}
	// A Time is a moment, a time.Time. It is shown in UTC, and the
	// table sorts and filters it as a moment, with a start and an end. Its Format reads it as
	// how long ago, and the column still sorts and filters by the moment.
	Raised = webui.Time[Alert]{
		Label:  "Raised",
		Load:   func(a Alert) time.Time { return a.Raised },
		Format: ago,
	}
)

// AlertsPath is the list of alerts, named by a constant so that a refusal on an alert's own page can lead back to it: the list
// reaches that page through its rows, and naming the variable Alerts from there would be an initialization cycle.
const AlertsPath webui.PageID[webui.NoArgs] = "/alert"

var Alerts = webui.Page[webui.NoArgs]{
	Path: AlertsPath,
	View: webui.Table[Alert]{
		Title:       "Alerts",
		Description: "Bulk actions exist because the table declares them; the checkbox column is their consequence.",
		// Rows is all it takes: the library filters, sorts and pages them by the columns, so
		// there is no query code on this page.
		// With Rows, an export is every row the sort and filters keep, with nothing to write.
		Export: true,
		// A button in the panel's head is for the panel as a whole, where a bulk action is for the rows that were chosen. It has no subject: it says what it does to
		// the alerts that are open.
		HeadActions: []webui.ToolbarItem{SilenceInfo},
		Loader:      webui.RowsLoader[Alert]{Load: func(context.Context) ([]Alert, webui.Loaded) { return service.OpenAlerts(), webui.Ready() }},
		// A row opens that alert's own page, whose id is a path argument.
		RowClick: webui.Link[Alert, AlertArgs]{
			Page: AlertDetails,
			Args: func(_ context.Context, a Alert) AlertArgs { return AlertArgs{ID: a.ID} },
		},
		// Actions and bulk actions name rows by Key, never by position.
		Key:         func(a Alert) string { return a.ID },
		Columns:     []webui.Accessor[Alert]{AlertID, Severity, AlertDevice, Message, Condition, Raised},
		Actions:     []webui.Control[Alert]{Dismiss},
		BulkActions: []webui.Action[[]Alert]{Acknowledge, Delete},
	},
}

type AlertArgs struct {
	ID string `webui:"id"`
}

// AlertDetails is one alert: a form of read-only fields whose only action is to
// acknowledge it, beside the device it is about.
var AlertDetails = webui.Page[AlertArgs]{
	Path: "/alert/{id}",
	// The alerts are findable from the search box, by any of the fields given.
	Search: webui.SearchRows(
		func(context.Context) ([]Alert, webui.Loaded) { return service.OpenAlerts(), webui.Ready() },
		func(a Alert) webui.Hit[AlertArgs] {
			return webui.Hit[AlertArgs]{Args: AlertArgs{ID: a.ID}, Title: a.ID, Description: string(a.Severity) + " · " + a.Message}
		},
		AlertID, Severity, AlertDevice, Message,
	),
	// No Nav: it lights Alerts, the page at "/alert".
	Guard: func(ctx context.Context, a AlertArgs) error {
		if _, ok := service.Alert(a.ID); !ok {
			return webui.NotFound(fmt.Sprintf("There is no alert %q.", a.ID)).
				WithLink("Back to the alerts", webui.Open(ctx, AlertsPath, webui.NoArgs{}))
		}
		return nil
	},
	View: webui.Split{AlertForm, AlertDeviceTable},
}

// A form with no writable field: every accessor lacks a Store, so it only shows
// the alert, and its Submit is what a person does about it.
var AlertForm = webui.Form[Alert]{
	Title:       "Alert",
	Description: "A Form whose fields are all read-only, with one action.",
	Load: func(ctx context.Context) (Alert, webui.Loaded) {
		args := webui.ArgsOf[AlertArgs](ctx)
		a, _ := service.Alert(args.ID)
		return a, webui.Ready()
	},
	Fields: []webui.Accessor[Alert]{
		webui.Group[Alert]{AlertID, Severity},
		AlertDevice,
		Message,
		Condition,
		Raised,
		Response,
		Runbook,
	},
	Submit: AcknowledgeAlert,
}

var AcknowledgeAlert = webui.Action[Alert]{
	Label: "Acknowledge",
	Guard: canEdit[Alert],
	Run: func(_ context.Context, a Alert) (webui.Outcome, error) {
		// Someone else got there first. A Failure would show the form again, for an alert
		// there is nothing left to do about; Back leaves for the page the user came from, with
		// the reason in a toast.
		if a.Acked {
			return webui.Failure(a.ID + " was already acknowledged").Back(), nil
		}
		service.Acknowledge(a.ID)
		return webui.Success("Acknowledged " + a.ID), nil
	},
}

// AlertDeviceTable is the device the alert is about, as a one-row table whose row
// opens it, narrowed to the last 15 minutes: the Link builds the destination's
// arguments, query ones too.
var AlertDeviceTable = webui.Table[Device]{
	Title: "Device",
	Loader: webui.RowsLoader[Device]{Load: func(ctx context.Context) ([]Device, webui.Loaded) {
		alert, _ := service.Alert(webui.ArgsOf[AlertArgs](ctx).ID)
		device, ok := service.Device(alert.Device)
		if !ok {
			return nil, webui.Ready()
		}
		return []Device{device}, webui.Ready()
	}},
	RowClick: webui.Link[Device, DeviceArgs]{
		Page: Details,
		Args: func(_ context.Context, d Device) DeviceArgs { return DeviceArgs{ID: d.ID, Minutes: 15} },
	},
	Columns: []webui.Accessor[Device]{DeviceID, IP, Status, Site},
}

// Confirm asks before it acts: the button opens a dialog with the question, and only its own button goes on. It is a native
// <dialog> opened by an invoker command, so it needs no script.
//
// What the Guard returns is also how the button is drawn. A viewer is refused with an ordinary error, so the button is not
// there for them. For an editor the row decides: a critical alert may not be dismissed, and says so with [webui.Disabled],
// which draws the button, disabled, with that sentence, since an editor who finds it missing would wonder why.
var Dismiss = webui.Action[Alert]{
	Label:   "Dismiss",
	Confirm: "Dismiss this alert? It stops counting as open for everyone.",
	Guard: func(ctx context.Context, a Alert) error {
		if err := canEdit(ctx, a); err != nil {
			return err
		}
		if a.Severity == SeverityCritical {
			return webui.Disabled("A critical alert is acknowledged, not dismissed")
		}
		return nil
	},
	Run: func(_ context.Context, a Alert) (webui.Outcome, error) {
		service.Acknowledge(a.ID)
		return webui.Success("Dismissed " + a.ID), nil
	},
}

// SilenceInfo is a button in the head of the alerts panel, which acts on the open alerts that only inform, with no selection to make.
var SilenceInfo = webui.Action[webui.NoArgs]{
	Label:   "Silence info",
	Role:    webui.RoleSecondary,
	Confirm: "Silence every open alert that is only information?",
	Guard:   canEdit[webui.NoArgs],
	Run: func(context.Context, webui.NoArgs) (webui.Outcome, error) {
		var ids []string
		for _, a := range service.OpenAlerts() {
			if a.Severity == SeverityInfo {
				ids = append(ids, a.ID)
			}
		}
		service.Acknowledge(ids...)
		return webui.Success(fmt.Sprintf("Silenced %d", len(ids))), nil
	},
}

// A bulk action's Guard receives the selection, so it runs when the action does. It also runs when the table is drawn, to
// decide whether the button is, with each row as a selection of one: the button is drawn if it accepts any of them.
var Acknowledge = webui.Action[[]Alert]{
	Label: "Acknowledge",
	Role:  webui.RolePrimary,
	Guard: canEdit[[]Alert],
	Run: func(_ context.Context, alerts []Alert) (webui.Outcome, error) {
		critical := 0
		for _, a := range alerts {
			service.Acknowledge(a.ID)
			if a.Severity == SeverityCritical {
				critical++
			}
		}
		if critical > 0 {
			return webui.Warning(fmt.Sprintf("Acknowledged %d, including %d critical", len(alerts), critical)), nil
		}
		return webui.Success(fmt.Sprintf("Acknowledged %d", len(alerts))), nil
	},
}

// A destructive action is drawn in the critical colour. Like every action it is
// decided by its Guard: a viewer is not offered it.
var Delete = webui.Action[[]Alert]{
	Label:   "Delete",
	Role:    webui.RoleDestructive,
	Confirm: "Delete the selected alerts? This cannot be undone.",
	Guard:   canEdit[[]Alert],
	Run: func(_ context.Context, alerts []Alert) (webui.Outcome, error) {
		ids := make([]string, len(alerts))
		for i, a := range alerts {
			ids[i] = a.ID
		}
		service.DeleteAlerts(ids...)
		return webui.Success(fmt.Sprintf("Deleted %d", len(alerts))), nil
	},
}
