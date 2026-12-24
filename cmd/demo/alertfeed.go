package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Olian04/webui/pkg/webui"
)

// The alert feed is what the collector has raised, newest first, as a social feed or an inbox is: each alert a head with its severity, a text under it, the device's picture beside it, and the
// buttons that act on it. It is a Feed, since it is read in order and acted on. The source hands it out a page at a time, newest first, which is what a Feed's Loader gives; the feed grows by a page
// each time its "Load earlier" is followed, and a new alert arrives on its own while it is open.

// AlertEvent is an alert as the feed shows it.
type AlertEvent struct {
	ID, Device, Title, Detail string
	Severity                  AlertSeverity
	At                        time.Time
	Acked, Silenced           bool
}

// alertStream is the alerts, newest first. Nothing in it knows about webui.
type alertStream struct {
	mu     sync.Mutex
	events []AlertEvent
	n      int
	last   time.Time
}

var alertDevices = []string{"edge-berlin-01", "edge-lisbon-02", "core-oslo-01", "edge-tokyo-03", "core-austin-01", "edge-lima-02"}

var alertTitles = []struct {
	severity AlertSeverity
	title    string
	detail   string
}{
	{SeverityCritical, "Ingest has stopped", "**Nothing has arrived for five minutes.**\n\n1. Check the [device](/devices) that stopped.\n2. Look at the sink in the [runbook](/handbook/runbook).\n3. Acknowledge it here once someone is on it."},
	{SeverityWarning, "Disk is 85% full", "The disk fills at about *2 GB an hour*. At that rate it is full in a day.\n\n- Prune events older than 90 days\n- or add a volume"},
	{SeverityInfo, "Firmware update available", "Version `4.2.1` is out. It is not urgent: read the notes and schedule it for a quiet hour."},
	{SeverityWarning, "Heartbeat is late", "The device has missed three heartbeats in a row. Most often it is the network between us, and it comes back by itself."},
	{SeverityInfo, "Certificate renews soon", "The certificate expires in 21 days. The renewal is automatic; nothing to do unless it fails."},
	{SeverityCritical, "Temperature above the limit", "**The device reports 84 °C.**\n\nIt throttles itself above 85 °C and shuts down above 90 °C. Check the fan and the room."},
}

// newAlertStream is a stream of a few days of alerts, the newest just now, about one in an hour and a half.
func newAlertStream(now time.Time, count int) *alertStream {
	s := &alertStream{last: now}
	for i := 0; i < count; i++ {
		s.events = append(s.events, s.make(now.Add(-time.Duration(i)*97*time.Minute-time.Duration(i%7)*time.Minute)))
	}
	return s
}

// make is the next alert, as of at.
func (s *alertStream) make(at time.Time) AlertEvent {
	s.n++
	t := alertTitles[(s.n*5)%len(alertTitles)]
	return AlertEvent{
		ID: fmt.Sprintf("evt-%04d", s.n), Device: alertDevices[(s.n*3)%len(alertDevices)], Title: t.title, Detail: t.detail, Severity: t.severity, At: at,
	}
}

// Page is the alerts after the one with the ID after, newest first, "" for the first page; next is the ID to ask for the page after it, "" at the end. A new alert arrives when it has
// been a while since the last one, so that an open feed has something to show.
func (s *alertStream) Page(after string, limit int) (page []AlertEvent, next string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now := time.Now(); after == "" && now.Sub(s.last) >= 30*time.Second {
		s.events = append([]AlertEvent{s.make(now)}, s.events...)
		s.last = now
	}
	from := 0
	for i, e := range s.events {
		if e.ID == after {
			from = i + 1
		}
	}
	to := min(from+limit, len(s.events))
	page = append(page, s.events[from:to]...)
	if to < len(s.events) {
		next = page[len(page)-1].ID
	}
	return page, next
}

// Mark sets what an editor decided about an alert.
func (s *alertStream) Mark(id string, set func(*AlertEvent)) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.events {
		if s.events[i].ID == id {
			set(&s.events[i])
			return true
		}
	}
	return false
}

var alertStreamOfTheDemo = newAlertStream(time.Now(), 66)

var (
	eventTitle    = webui.String[AlertEvent]{Label: "Alert", Load: func(e AlertEvent) string { return e.Title }}
	eventDevice   = webui.String[AlertEvent]{Label: "Device", Load: func(e AlertEvent) string { return e.Device }}
	eventSeverity = webui.Select[AlertEvent, AlertSeverity]{
		Label: "Severity",
		Load:  func(e AlertEvent) []AlertSeverity { return []AlertSeverity{e.Severity} },
		Options: []webui.Option[AlertSeverity]{
			{Value: SeverityCritical, Tone: webui.ToneCritical}, {Value: SeverityWarning, Tone: webui.ToneWarning}, {Value: SeverityInfo},
		},
	}
	// A Markdown is a text set as markup where it is read: here it is the body of an item, under its head.
	eventDetail = webui.Markdown[AlertEvent]{Label: "What to do", Load: func(e AlertEvent) string { return e.Detail }}
	eventAt     = webui.Time[AlertEvent]{Label: "Raised", Load: func(e AlertEvent) time.Time { return e.At }, Format: sinceNow}
	eventState  = webui.String[AlertEvent]{Label: "State", Load: func(e AlertEvent) string {
		switch {
		case e.Silenced:
			return "Silenced"
		case e.Acked:
			return "Acknowledged"
		}
		return ""
	}}
)

// sinceNow is how long ago a moment was, now: this feed is live, and the demo's fixed "now" is for the pages whose data is fixed.
func sinceNow(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d h ago", int(d.Hours()))
	}
	return fmt.Sprintf("%d d ago", int(d.Hours()/24))
}

func eventDecision(label string, role webui.Role, set func(*AlertEvent)) webui.Action[AlertEvent] {
	return webui.Action[AlertEvent]{
		Label: label, Role: role,
		Guard: func(ctx context.Context, e AlertEvent) error {
			if err := canEdit(ctx, e); err != nil {
				return err
			}
			if e.Acked || e.Silenced {
				return errors.New("dealt with") // an error that is not Disabled leaves the button out of this item; Disabled would draw it, greyed
			}
			return nil
		},
		Run: func(_ context.Context, e AlertEvent) (webui.Outcome, error) {
			alertStreamOfTheDemo.Mark(e.ID, set)
			return webui.Success(label + ": " + e.ID), nil
		},
	}
}

// AlertFeed is the alert feed. Its Loader is a CursorLoader that gives the newest alerts first; NewestAtTop draws them so, with "Load earlier" at the foot; the Image is the device's
// picture, from this site; DaySeparators draw a rule where the day changes; and the panel asks for itself again every few seconds, so that a new alert shows on top.
var AlertFeed = webui.Page[webui.None]{
	Path: "/alert-feed",
	View: webui.Feed[AlertEvent, webui.None]{
		Title:       "Alert feed",
		Description: "A Feed that is read as a social feed is: the newest alert on top, a picture, a text with markup, buttons on each, a rule at each change of day, and \"Load earlier\" for the ones before.",
		Loader: webui.CursorLoader[AlertEvent]{PageSize: 10, Load: func(_ context.Context, after string, limit int) ([]AlertEvent, string, webui.Loaded) {
			page, next := alertStreamOfTheDemo.Page(after, limit)
			return page, next, webui.Ready().RefreshAfter(5 * time.Second)
		}},
		Headline:      eventTitle,
		Badge:         eventSeverity,
		Time:          eventAt,
		Meta:          []webui.Accessor[AlertEvent]{eventDevice, eventState},
		Body:          eventDetail,
		Image:         webui.Image[AlertEvent]{Load: func(e AlertEvent) string { return "/art/" + slug(e.Device) + ".png" }},
		NewestAtTop:   true,
		DaySeparators: true,
		Key:           func(e AlertEvent) string { return e.ID },
		Actions: []webui.Control[AlertEvent]{
			eventDecision("Acknowledge", webui.RolePrimary, func(e *AlertEvent) { e.Acked = true }),
			eventDecision("Silence", webui.RoleSecondary, func(e *AlertEvent) { e.Silenced = true }),
		},
	},
}
