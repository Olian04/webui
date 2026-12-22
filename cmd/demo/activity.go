package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Olian04/webui/pkg/lang"
	"github.com/Olian04/webui/pkg/webui"
)

// ActivityPath is the Activity page, named by a constant so that the page of a day can lead back to it.
const ActivityPath webui.PageID[webui.NoArgs] = "/activity"

// The Activity page is what is new, rather than what there is: the pages above it are the tables and forms of the things themselves, and this one says what happened, in a few
// panels that each have a shape of their own. The open alerts and the releases are tables, which a visitor can sort and filter and which page when they have more; the
// people on call are cards, with a picture of each, and the dashboards are cards in a row that scrolls sideways. Each shows a few and offers the rest in the address, so a copied
// link shows the same.
var Activity = webui.Page[webui.NoArgs]{
	Path: ActivityPath,
	View: webui.Stack{
		webui.Split{
			// The two tables share one panel's place: only the tab that is selected is read.
			webui.Tabs{
				{Label: "Alerts", View: ActivityAlerts},
				{Label: "Releases", View: ActivityReleases},
			},
			ActivityOnCall,
		},
		// A Split of unequal weight: the calendar a third of the row and the dashboards, which scroll sideways and want the room, two thirds.
		webui.Split{
			ActivityCalendar,
			webui.WithWeight(2, ActivityDashboards),
		},
		ActivityEscalation,
	},
}

// Escalation is what the notice below is decided from, and says: how many critical alerts are open.
type Escalation struct{ Critical int }

// CriticalOpen is a Bool of it: the accessor that says whether there is something to escalate. A When reads it as a form or a table would, and ignores
// what it has no use for, so it needs no Label or Store here.
var CriticalOpen = webui.Bool[Escalation]{Load: func(e Escalation) bool { return e.Critical > 0 }}

// ActivityEscalation is a When: a notice that is shown only while critical alerts are open, and leaves no gap when there are none. Its Load reads what the
// condition is decided from, its Show says whether it holds, and its View loads its own data (here the count again: the model is not handed on). Dismiss or
// acknowledge the critical alerts on the Alerts page and it is gone, with whatever was in it out of reach. A When is for what a page shows: what lets a
// visitor act on an alert is the Guard of its action.
var ActivityEscalation = webui.When[Escalation]{
	Load: func(context.Context) (Escalation, webui.Loaded) {
		return Escalation{Critical: service.CriticalOpen()}, webui.Ready()
	},
	Show: CriticalOpen,
	View: webui.Document[Escalation]{
		Title: "Escalation",
		Load: func(context.Context) (Escalation, webui.Loaded) {
			return Escalation{Critical: service.CriticalOpen()}, webui.Ready()
		},
		Content: webui.Markdown[Escalation]{Label: "Escalation", Load: func(e Escalation) string {
			return fmt.Sprintf("**%d critical alerts are open.** Page the primary on call, then acknowledge them on the Alerts page. This notice is a `When`: it is here only while there are any.", e.Critical)
		}},
	},
}

// ReleaseDayArgs is the day that a day of the calendar leads to: its date, as the calendar writes it in the address.
type ReleaseDayArgs struct{ Date string }

// ReleaseDay is what was published on one day, which is where a day of ActivityCalendar leads. Its path is under the Activity page's, so that the page lights Activity in the
// menu, and it has no Nav of its own.
var ReleaseDay = webui.Page[ReleaseDayArgs]{
	Path: "/activity/releases/{date}",
	Guard: func(ctx context.Context, a ReleaseDayArgs) error {
		if _, err := time.Parse(time.DateOnly, a.Date); err != nil {
			return webui.NotFound(fmt.Sprintf("There is no day %q.", a.Date)).WithLink("Back to the activity", webui.Open(ctx, ActivityPath, webui.NoArgs{}))
		}
		return nil
	},
	View: webui.Table[Release]{
		Title: "Published",
		Loader: webui.RowsLoader[Release]{Load: func(ctx context.Context) ([]Release, webui.Loaded) {
			day, _ := time.Parse(time.DateOnly, webui.ArgsOf[ReleaseDayArgs](ctx).Date)
			return service.ReleasesBetween(day, day.AddDate(0, 0, 1)), webui.Ready()
		}},
		RowClick: webui.Href[Release]{URL: func(r Release) string { return r.Link }},
		Columns:  []webui.Accessor[Release]{releaseTitle, releaseAuthor, releaseDownloads, releaseChannel},
	},
}

// ActivityCalendar is the releases of a month, a day of it marked when something was published and a link when there is a page that says what. The source is asked for the days
// that the grid shows, and the month is in the address, as "calendar.month", with real links to the months either side. A day is a day in UTC, and what the calendar takes for today is
// the demo's own, since its data is of one day.
var ActivityCalendar = webui.Calendar[Release]{
	Title:       "Release calendar",
	Description: "The same releases, by the day they were published. A day with a dot has one or more, and leads to a page that lists them. The arrows change the month, in the address.",
	Load: func(_ context.Context, span webui.Span) ([]Release, webui.Loaded) {
		return service.ReleasesBetween(span.From, span.To), webui.Ready()
	},
	Date: func(r Release) time.Time { return r.When },
	Open: webui.Link[webui.Day, ReleaseDayArgs]{
		Page: ReleaseDay,
		Args: func(_ context.Context, d webui.Day) ReleaseDayArgs {
			return ReleaseDayArgs{Date: d.Date.Format(time.DateOnly)}
		},
	},
	WeekNumbers: true,
	Today:       func() time.Time { return epoch },
}

var (
	releaseTitle     = webui.String[Release]{Label: "Title", Load: func(r Release) string { return r.Title }}
	releaseAuthor    = webui.String[Release]{Label: "Author", Load: func(r Release) string { return r.Author }}
	releaseAge       = webui.String[Release]{Label: "Age", Load: func(r Release) string { return r.Age + " ago" }}
	releaseDownloads = webui.Int[Release]{
		Label: "Downloads", Load: func(r Release) int { return r.Downloads },
		Format: func(n int) string { return fmt.Sprintf("%d downloads", n) },
	}
	releaseChannel = webui.Select[Release, string]{
		Label: "Channel", Load: func(r Release) []string { return []string{r.Channel} },
		Options: []webui.Option[string]{{Value: "stable", Tone: webui.ToneOK}, {Value: "beta", Tone: webui.ToneWarning}},
	}

	personName  = webui.String[Person]{Label: "Name", Load: func(p Person) string { return p.Name }}
	personRole  = webui.String[Person]{Label: "Role", Load: func(p Person) string { return p.Role }}
	personSince = webui.String[Person]{Label: "Since", Load: func(p Person) string { return p.Since }}
	personState = webui.Select[Person, string]{
		Label: "State",
		Load: func(p Person) []string {
			if p.OnCall {
				return []string{"on call"}
			}
			return []string{"off"}
		},
		Options: []webui.Option[string]{{Value: "on call", Tone: webui.ToneOK}, {Value: "off"}},
	}

	dashboardName    = webui.String[Dashboard]{Label: "Name", Load: func(d Dashboard) string { return d.Name }}
	dashboardOwner   = webui.String[Dashboard]{Label: "Owner", Load: func(d Dashboard) string { return "by " + d.Owner }}
	dashboardPanels  = webui.Int[Dashboard]{Label: "Panels", Load: func(d Dashboard) int { return d.Panels }, Format: func(n int) string { return fmt.Sprintf("%d panels", n) }}
	dashboardQuery   = webui.Code[Dashboard]{Label: "Query", Language: lang.PromQL, Load: func(d Dashboard) string { return d.Query }}
	dashboardUpdated = webui.String[Dashboard]{Label: "Updated", Load: func(d Dashboard) string { return "changed " + d.Updated + " ago" }}
)

// ActivityAlerts is the open alerts, newest first, each row leading to the alert's own page: a RowClick is a Link, a real anchor, which is left out for a row whose page
// refuses the visitor. The severity is a badge, which says it in words as well as in colour. It shows four and pages.
var ActivityAlerts = webui.Table[Alert]{
	Title:       "Open alerts",
	Description: "The same alerts as the Alerts page's table, a few at a time: the device, how long ago, and how bad.",
	Loader: webui.RowsLoader[Alert]{PageSize: 4, Load: func(context.Context) ([]Alert, webui.Loaded) {
		return service.OpenAlerts(), webui.Ready()
	}},
	RowClick: webui.Link[Alert, AlertArgs]{
		Page: AlertDetails,
		Args: func(_ context.Context, a Alert) AlertArgs { return AlertArgs{ID: a.ID} },
	},
	Columns: []webui.Accessor[Alert]{Severity, Message, AlertDevice, Raised},
}

// ActivityReleases is what has been published. Each is on another site, so a row is an Href: it opens a tab of its own, as a link to another site does everywhere else.
var ActivityReleases = webui.Table[Release]{
	Title: "Releases",
	Loader: webui.RowsLoader[Release]{PageSize: 4, Load: func(context.Context) ([]Release, webui.Loaded) {
		return service.Releases(1 << 10), webui.Ready()
	}},
	RowClick: webui.Href[Release]{URL: func(r Release) string { return r.Link }},
	Columns:  []webui.Accessor[Release]{releaseTitle, releaseAuthor, releaseAge, releaseDownloads, releaseChannel},
}

// ActivityOnCall is who looks after the collector: cards with a picture of each (an avatar, which is decoration, since the name is beside it) and a badge for whether they are on call.
// The pictures are on this site (/art), so no origin is trusted; a picture from another origin needs the Image's TrustedOrigins, and is otherwise left out. It shows two to a page, with the pager of a table.
var ActivityOnCall = webui.Cards[Person]{
	Title: "People",
	Loader: webui.RowsLoader[Person]{PageSize: 2, Load: func(context.Context) ([]Person, webui.Loaded) {
		return service.OnCall(), webui.Ready()
	}},
	Headline: personName,
	Meta:     []webui.Accessor[Person]{personRole, personSince},
	Badge:    personState,
	Image:    webui.Image[Person]{Load: func(p Person) string { return "/art/" + slug(p.Name) + ".png" }},
}

// ActivityDashboards is cards in a grid that wraps: each is a picture over a headline and its facts. The headline and the picture lead to the board, on another site, and the buttons at the foot of
// a card are what a table's row actions are: one that leads somewhere, and one that posts, which asks first and is for editors.
var ActivityDashboards = webui.Cards[Dashboard]{
	Title: "Dashboards",
	Loader: webui.RowsLoader[Dashboard]{PageSize: 4, Load: func(context.Context) ([]Dashboard, webui.Loaded) {
		return service.Dashboards(), webui.Ready()
	}},
	Headline: dashboardName,
	Meta:     []webui.Accessor[Dashboard]{dashboardOwner, dashboardPanels, dashboardQuery, dashboardUpdated},
	Image:    webui.Image[Dashboard]{Load: func(d Dashboard) string { return "/art/" + slug(d.Name) + ".png" }},
	Key:      func(d Dashboard) string { return slug(d.Name) },
	Open:     webui.Href[Dashboard]{URL: dashboardURL},
	Actions: []webui.Control[Dashboard]{
		webui.Href[Dashboard]{Label: "Explore", URL: func(d Dashboard) string { return dashboardURL(d) + "/explore" }},
		DuplicateDashboard,
	},
}

// dashboardURL is where a board is, in the tool that shows them.
func dashboardURL(d Dashboard) string { return "https://dashboards.example.com/d/" + slug(d.Name) }

// DuplicateDashboard makes a copy of a board. The demo keeps no boards, so it only says so.
var DuplicateDashboard = webui.Action[Dashboard]{
	Label:   "Duplicate",
	Confirm: "Make a copy of this dashboard?",
	Guard:   canEdit[Dashboard],
	Run: func(_ context.Context, d Dashboard) (webui.Outcome, error) {
		return webui.Success("Copied " + d.Name), nil
	},
}

// slug is a name as a path has it: lower case, with dashes for spaces, since a picture's address may not hold a space.
func slug(name string) string { return strings.ReplaceAll(strings.ToLower(name), " ", "-") }
