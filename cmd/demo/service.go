package main

import (
	"cmp"
	"fmt"
	"math"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Olian04/webui/pkg/webui"
)

// The data the demo serves. It stands in for whatever a real app would call: a
// database, another service. Nothing here knows about webui.

// DeviceStatus is how a device is doing: the one type that the model, the options of the Status column and the source's filter all share.
type DeviceStatus string

const (
	StatusHealthy  DeviceStatus = "healthy"
	StatusDegraded DeviceStatus = "degraded"
	StatusQuiet    DeviceStatus = "quiet"
)

// AlertSeverity is how urgent an alert is.
type AlertSeverity string

const (
	SeverityCritical AlertSeverity = "critical"
	SeverityWarning  AlertSeverity = "warning"
	SeverityInfo     AlertSeverity = "info"
)

type Device struct {
	ID, IP, Site string
	Status       DeviceStatus
	Count        int
	Stored       int // bytes kept
	Duration     float64
	LastSeen     time.Time
	Tags         []string
	Notes        string // a few lines, by whoever looks after it
}

// epoch is "now" for the seed data, fixed so the demo and its tests read the same
// every time: the moments the data was made at count back from here.
var epoch = time.Date(2026, 10, 9, 11, 30, 0, 0, time.UTC)

// Rate is occurrences per second.
func (d Device) Rate() float64 { return float64(d.Count) / d.Duration }

// Recent is the rate over the last twelve five-minute windows, the last of which is the current one. It is made from the device's own figures, so
// that it is the same every time the demo is read: a real app would ask the store for the windows.
func (d Device) Recent() []float64 {
	rate, seed := d.Rate(), float64(d.Count)
	out := make([]float64, 12)
	for i := range out {
		x := float64(i)
		out[i] = max(0, rate*(1+0.35*math.Sin(seed+x*1.3)+0.2*math.Sin(seed*0.7+x*2.9)))
	}
	out[len(out)-1] = rate
	return out
}

// recentChange is RecentChange as a number to sort and filter by: NaN for none, which sorts first and which a bound leaves out, as a table that the
// library holds the rows of does.
func (d Device) recentChange() float64 {
	if c := d.RecentChange(); c != nil {
		return *c
	}
	return math.NaN()
}

// RecentChange is how much the rate moved over the last hour, as a percent: the current window against the first. It is nil for a device that
// was idle in the first, which has nothing to be a percent of.
func (d Device) RecentChange() *float64 {
	recent := d.Recent()
	first, last := recent[0], recent[len(recent)-1]
	if first == 0 {
		return nil
	}
	change := (last - first) / first * 100
	return &change
}

type Alert struct {
	ID, Device, Message string
	// Condition is the PromQL expression that fired the alert.
	Condition string
	Severity  AlertSeverity
	Raised    time.Time
	Acked     bool
}

// Event is something a device did; Age is how many minutes ago.
type Event struct {
	At, Kind, Detail string
	Age              int
}

type Settings struct {
	Name       string
	Port       int
	SampleRate float64    // 0 to 1: the share of events kept
	MaxLoad    float64    // percent: where ingest starts shedding
	Maintain   time.Time  // when the next maintenance window starts
	APIKey     string     // what the collector signs in with: never shown, only replaced
	Burst      *int       // events a second that are let through at once: nil is no limit, which is not the same as none
	Quota      *float64   // percent of the plan that this collector may use: nil is all of it
	Latency    *float64   // seconds that a write may take before it raises an alert: nil is that none does
	SilencedTo *time.Time // alerts of severity info are not raised until then: nil is that they are
	Paused     *bool      // yes, no, or nil to follow the maintenance window
	Compress   bool       // whether events are compressed on the wire
	Contact    string     // who is told when something breaks
	OnCall     string     // the number they are reached on
	Webhook    string     // where alerts are posted
	Label      string     // the colour its graphs are drawn in, "#rrggbb"
	CertEnds   time.Time  // midnight UTC of the day the certificate stops being valid
	Logo       *Blob      // the image in the header of the reports
	CertFile   *Blob      // the certificate itself, as a PDF
	Sinks      string     // what the sinks are given besides the events, as JSON
}

// Blob is a file that the demo keeps, in memory: the library keeps none, so what an app does with the bytes of an upload is its own.
type Blob struct {
	Name, Type string
	Data       []byte
	Thumb      []byte // a small PNG of an image, made when it was kept; nil for a file that has none
}

type RetentionPolicy struct{ Days int }

// Firmware is what the demo keeps of an image that was uploaded to it: not the image, which is hashed as it arrives and never held, but what it was.
type Firmware struct {
	Name    string
	Folder  string // where the visitor's file was, when they chose a folder
	Type    string // what the browser said it was, which is the visitor's word and not what it holds
	Channel string // the release channel that the visitor chose
	Size    int
	SHA256  string
	At      string
}

// SiteSummary is one site rolled up from its devices.
type SiteSummary struct {
	Name     string
	Devices  int
	Degraded int
	Rate     float64 // mean occurrences per second
}

// Health is "ok" while no device at the site is degraded.
func (s SiteSummary) Health() string {
	if s.Degraded > 0 {
		return "degraded"
	}
	return "ok"
}

// SystemInfo is what the collector reports about itself. Nobody edits it.
type SystemInfo struct {
	Version  string
	Health   string
	Uptime   string
	DiskUsed float64 // percent
	Queue    int
}

// Throughput is how much the collector is taking in and how well it is doing, over the last day: each figure, how much it moved since
// yesterday as a percent, and its hourly values, the last of which is the current hour.
type Throughput struct {
	Rate        int // events per second
	RateChange  float64
	RateHistory []float64

	Latency        float64 // the 95th percentile, in milliseconds
	LatencyChange  float64
	LatencyHistory []float64

	Errors        int // per minute
	ErrorsChange  float64
	ErrorsHistory []float64
}

// Release is a version of the collector that was published: what it is called, who made it, when, and how many have taken it. Age says when in words, and When says it
// as a moment, for a calendar.
type Release struct {
	ID, Title, Author, Age, Link, Channel string
	Downloads                             int
	When                                  time.Time
}

// Person is somebody who looks after the collector, and whether they are on call now.
type Person struct {
	Name, Role, Since string
	OnCall            bool
}

// Dashboard is a board somebody made, in the tool that shows these: its owner, how many panels it has, and when it was last changed.
type Dashboard struct {
	Name, Owner, Updated string
	Panels               int
	Query                string // the PromQL of its main panel
}

// condition is the PromQL that fires an alert on a device when ingest lags more than seconds. A long one is written over lines, as it is in a rules file.
func condition(device string, seconds int, long bool) string {
	if long {
		return fmt.Sprintf("max by (device) (\n  ingest_lag_seconds{device=%q}\n) > %d", device, seconds)
	}
	return fmt.Sprintf("max by (device) (ingest_lag_seconds{device=%q}) > %d", device, seconds)
}

// AuditEntry is something somebody did.
type AuditEntry struct{ At, Actor, Action, Target string }

// DeviceSort is an order that the list of devices can be asked for. The zero is the service's own.
type DeviceSort int

// The orders of the devices, one for each column that the list can be ordered by.
const (
	SortNone DeviceSort = iota
	SortID
	SortIP
	SortStatus
	SortSite
	SortLastSeen
	SortOccurrences
	SortStored
	SortRate
	SortLastHour
)

// Order is what the list asks of Devices besides its filters.
type Order struct {
	Offset, Limit int
	Sort          DeviceSort
	Descending    bool
}

// DeviceFilter is what a list of devices is narrowed by; the zero value keeps every device. The text fields keep the devices whose field contains it, ignoring case; the options keep
// the devices that hold any of them; a range keeps the devices inside it, either end of which may be left out.
type DeviceFilter struct {
	ID, IP, Site string
	Sites        []string // exactly these sites, where Site is a part of a name
	Status       []DeviceStatus
	Tags         []string
	LastSeen     webui.Bounds[time.Time]
	Occurrences  webui.Bounds[int]
	Stored       webui.Bounds[int]
	Rate         webui.Bounds[float64]
	LastHour     webui.Bounds[float64]
}

type Service struct {
	mu        sync.Mutex
	devices   []Device
	alerts    []Alert
	settings  Settings
	config    Config
	rule      string // the paging rule, TypeScript
	retention RetentionPolicy
	audit     []AuditEntry // newest first
	firmware  []Firmware   // every image that was uploaded, newest first
	started   time.Time

	// sync is the job that the landing page's Sync now starts: when it began, zero for none, which takes syncTime to read every device.
	sync time.Time
}

// syncTime is how long the demo's sync job takes: long enough to be followed, which is what a panel that refreshes itself is for.
const syncTime = 8 * time.Second

// SyncJob is where the sync job is, for a panel to show: what it is doing, and how many devices it has read of how many.
type SyncJob struct {
	State       string
	Read, Total int
	Running     bool
}

var service = newService()

func newService() *Service {
	s := &Service{
		config: Config{Current: seedConfig, Deployed: seedConfig},
		rule:   seedRule,
		settings: Settings{Name: "eu-north-1", Port: 8125, SampleRate: 0.25, MaxLoad: 80, Maintain: epoch.Add(36 * time.Hour), Compress: true,
			Contact: "oncall@example.com", OnCall: "+46701234567", Label: "#2f9e8f", CertEnds: time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC),
			Sinks: seedSinks},
		retention: RetentionPolicy{Days: 30},
		started:   time.Now().Add(-9*24*time.Hour - 4*time.Hour),
	}
	sites := []string{"Stockholm", "Malmö", "Göteborg"}
	statuses := []DeviceStatus{StatusHealthy, StatusHealthy, StatusDegraded, StatusQuiet}
	tags := [][]string{{"edge"}, {"edge", "gpu"}, nil, {"legacy"}, {"staging", "gpu"}}
	for i := range 37 {
		d := Device{
			ID: fmt.Sprintf("dev_%06x", 0x27c38b+i*977), IP: fmt.Sprintf("10.0.%d.%d", i/8, 10+i),
			Status: statuses[i%len(statuses)], Site: sites[i%len(sites)], Tags: tags[i%len(tags)],
			Count: 40 + (i*53)%900, Stored: 1<<(10+i%21) + i*977, Duration: 60 + float64(i%7)*30,
			LastSeen: epoch.Add(-time.Duration(i*17) * time.Minute),
		}
		if d.Site == "Göteborg" && d.Status == StatusDegraded {
			d.Status = StatusHealthy // one site is fine, so the sites page has both
		}
		s.devices = append(s.devices, d)
	}
	severities := []AlertSeverity{SeverityCritical, SeverityWarning, SeverityInfo}
	for i := range 11 {
		s.alerts = append(s.alerts, Alert{
			ID: fmt.Sprintf("alt_%03d", i), Severity: severities[i%3], Device: s.devices[i*3+i%3].ID, // spread over the three sites; alt_000 is dev_27c38b
			Message:   fmt.Sprintf("Ingest lag above %ds", 5+i),
			Condition: condition(s.devices[i*3+i%3].ID, 5+i, i%2 == 1),
			Raised:    epoch.Add(-time.Duration(i*53) * time.Minute),
		})
	}
	// A history to scroll: 43 entries, one every 37 minutes.
	actors := []string{"ines", "oskar", "sam", "ines", "you"}
	actions := []string{"saved settings", "acknowledged alert", "changed IP", "dismissed alert", "saved retention"}
	for i := range 43 {
		s.audit = append(s.audit, AuditEntry{
			At:    time.Now().Add(-time.Duration(i+1) * 37 * time.Minute).Format("Jan 2 15:04"),
			Actor: actors[i%len(actors)], Action: actions[(i*3)%len(actions)],
			Target: s.devices[(i*5)%len(s.devices)].ID,
		})
	}
	return s
}

// AddDevice is what the form that creates a device saves: it gets an id of its own, and has seen nothing yet.
func (s *Service) AddDevice(d Device) Device {
	s.mu.Lock()
	d.ID = fmt.Sprintf("dev_new%02d", len(s.devices)-36)
	d.Duration, d.LastSeen = 60, epoch
	s.devices = append(s.devices, d)
	s.mu.Unlock()
	s.record("created device", d.ID)
	return d
}

// Sync is what a toolbar's button does: it asks every device for what it has, which is nothing to wait for here.
func (s *Service) Sync() int {
	s.mu.Lock()
	n := len(s.devices)
	s.mu.Unlock()
	s.record("synced devices", fmt.Sprintf("%d devices", n))
	return n
}

// StartSync starts reading every device, which takes syncTime and goes on without anyone waiting for it. One that is going is not started again.
func (s *Service) StartSync() {
	s.mu.Lock()
	running := !s.sync.IsZero() && time.Since(s.sync) < syncTime
	if !running {
		s.sync = time.Now()
	}
	s.mu.Unlock()
	if !running {
		s.record("started a sync", "every device")
	}
}

// SyncJob is the state of the job that StartSync started: how far it has got, by the time it has been going.
func (s *Service) SyncJob() SyncJob {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := len(s.devices)
	if s.sync.IsZero() {
		return SyncJob{State: "Idle", Total: total}
	}
	elapsed := time.Since(s.sync)
	if elapsed >= syncTime {
		return SyncJob{State: "Done", Read: total, Total: total}
	}
	return SyncJob{State: "Syncing", Read: int(float64(total) * elapsed.Seconds() / syncTime.Seconds()), Total: total, Running: true}
}

// record adds to the audit trail, newest first. The caller holds no lock.
func (s *Service) record(action, target string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit = slices.Insert(s.audit, 0, AuditEntry{At: time.Now().Format("Jan 2 15:04"), Actor: "you", Action: action, Target: target})
}

func (s *Service) Device(id string) (Device, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range s.devices {
		if d.ID == id {
			return d, true
		}
	}
	return Device{}, false
}

func (s *Service) IPTaken(ip, except string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.ContainsFunc(s.devices, func(d Device) bool { return d.IP == ip && d.ID != except })
}

// SaveDevice is what a device's form saves: its address, status, tags, site and notes.
func (s *Service) SaveDevice(d Device) {
	s.mu.Lock()
	for i := range s.devices {
		if s.devices[i].ID == d.ID {
			s.devices[i].IP, s.devices[i].Status, s.devices[i].Tags, s.devices[i].Site, s.devices[i].Notes = d.IP, d.Status, slices.Clone(d.Tags), d.Site, d.Notes
		}
	}
	s.mu.Unlock()
	s.record("changed device", d.ID)
}

// Devices returns one page of the devices passing the filter, and how many pass.
func (s *Service) Devices(f DeviceFilter, o Order) ([]Device, int) {
	s.mu.Lock()
	all := slices.Clone(s.devices)
	s.mu.Unlock()

	all = slices.DeleteFunc(all, func(d Device) bool { return !f.keeps(d) })
	all = sortedBy(all, o.Sort, o.Descending, deviceOrders)
	lo := min(o.Offset, len(all))
	hi := len(all)
	if o.Limit > 0 {
		hi = min(lo+o.Limit, len(all))
	}
	return all[lo:hi], len(all)
}

// keeps is whether the filter lets the device through.
func (f DeviceFilter) keeps(d Device) bool {
	return contains(d.ID, f.ID) && contains(d.IP, f.IP) && contains(d.Site, f.Site) &&
		(len(f.Sites) == 0 || slices.Contains(f.Sites, d.Site)) &&
		(len(f.Status) == 0 || slices.Contains(f.Status, d.Status)) &&
		(len(f.Tags) == 0 || slices.ContainsFunc(d.Tags, func(t string) bool { return slices.Contains(f.Tags, t) })) &&
		holds(f.LastSeen, d.LastSeen, time.Time.Compare) &&
		holds(f.Occurrences, d.Count, cmp.Compare[int]) &&
		holds(f.Stored, d.Stored, cmp.Compare[int]) &&
		holds(f.Rate, d.Rate(), cmp.Compare[float64]) &&
		holds(f.LastHour, d.recentChange(), cmp.Compare[float64])
}

// contains is whether text has what was typed in it, ignoring case; nothing typed is in everything.
func contains(text, typed string) bool {
	return typed == "" || strings.Contains(strings.ToLower(text), strings.ToLower(typed))
}

// holds is whether x is inside the bounds, both ends included. A number that is not one (a change that has nothing to be a percent of) is inside none that has an end.
func holds[T any](b webui.Bounds[T], x T, compare func(a, b T) int) bool {
	if b.Min == nil && b.Max == nil {
		return true
	}
	if n, ok := any(x).(float64); ok && math.IsNaN(n) {
		return false
	}
	return (b.Min == nil || compare(x, *b.Min) >= 0) && (b.Max == nil || compare(x, *b.Max) <= 0)
}

// Find is the global search: devices whose id, address or site contains query.
func (s *Service) Find(query string, limit int) []Device {
	needle := strings.ToLower(query)
	s.mu.Lock()
	defer s.mu.Unlock()
	var found []Device
	for _, d := range s.devices {
		if strings.Contains(strings.ToLower(d.ID+" "+d.IP+" "+d.Site), needle) {
			found = append(found, d)
			if len(found) == limit {
				break
			}
		}
	}
	return found
}

// deviceOrders are the orders the list offers.
var deviceOrders = map[DeviceSort]func(x, y Device) int{
	SortID:          func(x, y Device) int { return cmp.Compare(x.ID, y.ID) },
	SortIP:          func(x, y Device) int { return cmp.Compare(x.IP, y.IP) },
	SortStatus:      func(x, y Device) int { return cmp.Compare(string(x.Status), string(y.Status)) },
	SortSite:        func(x, y Device) int { return cmp.Compare(x.Site, y.Site) },
	SortLastSeen:    func(x, y Device) int { return x.LastSeen.Compare(y.LastSeen) },
	SortOccurrences: func(x, y Device) int { return cmp.Compare(x.Count, y.Count) },
	SortStored:      func(x, y Device) int { return cmp.Compare(x.Stored, y.Stored) }, // by the bytes, though it reads "1.5 GiB"
	SortRate:        func(x, y Device) int { return cmp.Compare(x.Rate(), y.Rate()) },
	SortLastHour:    func(x, y Device) int { return cmp.Compare(x.recentChange(), y.recentChange()) }, // by the change that the cell says
}

// sortedBy orders rows by the comparison registered for the order, and leaves them as they are for one that has none (the zero, which is the source's own).
func sortedBy[T any, K comparable](rows []T, order K, desc bool, by map[K]func(x, y T) int) []T {
	compare, ok := by[order]
	if !ok {
		return rows
	}
	rows = slices.Clone(rows)
	slices.SortStableFunc(rows, func(x, y T) int {
		if desc {
			return compare(y, x)
		}
		return compare(x, y)
	})
	return rows
}

// Events are made up on the spot: a device's last hour or so. A window, in
// minutes, keeps only the recent ones; zero keeps them all.
func (s *Service) Events(window int) []Event {
	now := time.Now()
	var events []Event
	for i, kind := range []string{"flush", "connect", "flush", "timeout", "flush", "connect", "flush", "flush"} {
		detail := "ok"
		if kind == "timeout" {
			detail = "no data for 30s"
		}
		age := i * 7
		if window > 0 && age > window {
			continue
		}
		events = append(events, Event{At: now.Add(-time.Duration(age) * time.Minute).Format("15:04"), Kind: kind, Detail: detail, Age: age})
	}
	return events
}

// Alert is one alert, acknowledged or not.
func (s *Service) Alert(id string) (Alert, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.alerts {
		if a.ID == id {
			return a, true
		}
	}
	return Alert{}, false
}

// OpenAlerts are the alerts nobody has acknowledged.
func (s *Service) OpenAlerts() []Alert {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(s.alerts), func(a Alert) bool { return a.Acked })
}

// CriticalOpen is how many of the open alerts are critical.
func (s *Service) CriticalOpen() int {
	n := 0
	for _, a := range s.OpenAlerts() {
		if a.Severity == SeverityCritical {
			n++
		}
	}
	return n
}

func (s *Service) Acknowledge(ids ...string) {
	s.mu.Lock()
	for i := range s.alerts {
		if slices.Contains(ids, s.alerts[i].ID) {
			s.alerts[i].Acked = true
		}
	}
	s.mu.Unlock()
	s.record("acknowledged alert", strings.Join(ids, ", "))
}

// DeleteAlerts removes alerts for good.
func (s *Service) DeleteAlerts(ids ...string) {
	s.mu.Lock()
	s.alerts = slices.DeleteFunc(s.alerts, func(a Alert) bool { return slices.Contains(ids, a.ID) })
	s.mu.Unlock()
	s.record("deleted alert", strings.Join(ids, ", "))
}

// AlertsAt are the open alerts of the devices at one site.
func (s *Service) AlertsAt(site string) []Alert {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := map[string]bool{}
	for _, d := range s.devices {
		if d.Site == site {
			at[d.ID] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(s.alerts), func(a Alert) bool { return a.Acked || !at[a.Device] })
}

// Sites rolls the devices up by site.
func (s *Service) Sites() []SiteSummary {
	s.mu.Lock()
	defer s.mu.Unlock()
	by := map[string]*SiteSummary{}
	var order []string
	for _, d := range s.devices {
		if d.Site == "" {
			continue // a device that has no site is in none, and is not a site of its own, which a select of sites could not offer
		}
		site, ok := by[d.Site]
		if !ok {
			site = &SiteSummary{Name: d.Site}
			by[d.Site], order = site, append(order, d.Site)
		}
		site.Devices++
		site.Rate += d.Rate()
		if d.Status == StatusDegraded {
			site.Degraded++
		}
	}
	out := make([]SiteSummary, 0, len(order))
	for _, name := range order {
		site := *by[name]
		site.Rate /= float64(site.Devices)
		out = append(out, site)
	}
	return out
}

func (s *Service) Site(name string) (SiteSummary, bool) {
	for _, site := range s.Sites() {
		if site.Name == name {
			return site, true
		}
	}
	return SiteSummary{}, false
}

// System is made up too, but it changes: the uptime is real.
// Throughput is how the collector has done over the last day. The figures are fixed, so that the demo and its tests read the same every time.
func (s *Service) Throughput() Throughput {
	return Throughput{
		Rate: 1240, RateChange: 3.2,
		RateHistory: []float64{820, 790, 760, 740, 750, 800, 900, 1020, 1100, 1160, 1190, 1210, 1230, 1220, 1235, 1250, 1270, 1260, 1240, 1180, 1100, 1010, 940, 1240},
		Latency:     184, LatencyChange: -6.1,
		LatencyHistory: []float64{140, 138, 135, 134, 136, 142, 150, 160, 172, 181, 188, 190, 195, 198, 201, 199, 205, 210, 207, 196, 188, 180, 172, 184},
		Errors:         7, ErrorsChange: 40,
		ErrorsHistory: []float64{2, 1, 1, 2, 3, 2, 4, 3, 5, 4, 3, 5, 6, 4, 5, 7, 6, 8, 5, 6, 4, 5, 6, 7},
	}
}

// Releases are what has been published, newest first, as many as are asked for. They are fixed, so that the demo and its tests read the same every time.
func (s *Service) Releases(limit int) []Release {
	all := []Release{
		{"r9", "2.4.1: fixes a stall in the ingest queue", "Ada", "3h", "https://example.com/releases/2.4.1", "stable", 1204, epoch.Add(-3 * time.Hour)},
		{"r8", "2.5.0-beta.2: per-site retention", "Linus", "1d", "https://example.com/releases/2.5.0-beta.2", "beta", 311, epoch.AddDate(0, 0, -1)},
		{"r7", "2.4.0: a search that finds devices by tag", "Grace", "6d", "https://example.com/releases/2.4.0", "stable", 5420, epoch.AddDate(0, 0, -6)},
		{"r6", "2.3.3: a gentler back-off when a site is down", "Ada", "2w", "https://example.com/releases/2.3.3", "stable", 8112, epoch.AddDate(0, 0, -14)},
		{"r5", "2.5.0-beta.1: the first of per-site retention", "Linus", "3w", "https://example.com/releases/2.5.0-beta.1", "beta", 640, epoch.AddDate(0, 0, -21)},
		{"r4", "2.3.2: security update for the sink library", "Grace", "1mo", "https://example.com/releases/2.3.2", "stable", 9051, epoch.AddDate(0, 0, -30)},
		{"r3", "2.3.1: a fix for clocks that jump back", "Ada", "2mo", "https://example.com/releases/2.3.1", "stable", 7220, epoch.AddDate(0, 0, -60)},
	}
	return all[:min(limit, len(all))]
}

// ReleasesBetween are the releases published in [from, to), whatever the day: what a calendar of them shows.
func (s *Service) ReleasesBetween(from, to time.Time) []Release {
	var out []Release
	for _, r := range s.Releases(1 << 10) {
		if !r.When.Before(from) && r.When.Before(to) {
			out = append(out, r)
		}
	}
	return out
}

// OnCall is who looks after the collector. The people are fixed.
func (s *Service) OnCall() []Person {
	return []Person{
		{"Ada Lovelace", "Primary", "since 08:00", true},
		{"Grace Hopper", "Secondary", "since 08:00", true},
		{"Linus Torvalds", "Platform", "off, back Monday", false},
		{"Margaret Hamilton", "Platform", "off, back Tuesday", false},
		{"Alan Turing", "Data", "off", false},
	}
}

// Dashboards are the boards that exist.
func (s *Service) Dashboards() []Dashboard {
	return []Dashboard{
		{"Ingest overview", "Ada", "2h", 12, `sum(rate(ingest_bytes_total[5m]))`},
		{"Sites", "Grace", "1d", 8, `count by (site) (up)`},
		{"Queue depth", "Linus", "3d", 5, `max(queue_depth)`},
		{"Disk and retention", "Margaret", "1w", 9, `1 - node_filesystem_avail_bytes / node_filesystem_size_bytes`},
		{"Alert history", "Alan", "2w", 6, `sum by (severity) (ALERTS)`},
		{"Release health", "Ada", "1mo", 7, `rate(http_requests_total{code=~"5.."}[5m])`},
	}
}

func (s *Service) System() SystemInfo {
	up := time.Since(s.started).Round(time.Minute)
	return SystemInfo{
		Version: "2.4.1", Health: "healthy", DiskUsed: 71,
		Uptime: fmt.Sprintf("%dd %dh", int(up.Hours())/24, int(up.Hours())%24), Queue: 128,
	}
}

// Audit returns one window of the audit trail, newest first. It does not count
// the entries it skips, so the table that shows it does not know the total.
func (s *Service) Audit(offset, limit int) []AuditEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	lo := min(offset, len(s.audit))
	hi := len(s.audit)
	if limit > 0 {
		hi = min(lo+limit, len(s.audit))
	}
	return slices.Clone(s.audit[lo:hi])
}

// Key is what names an image: its folder and its name, as it was uploaded.
func (f Firmware) Key() string { return path.Join(f.Folder, f.Name) }

// HasFirmware is whether an image of that key was uploaded.
func (s *Service) HasFirmware(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.ContainsFunc(s.firmware, func(f Firmware) bool { return f.Key() == key })
}

// FirmwareHistory is every image that was uploaded, newest first.
func (s *Service) FirmwareHistory() []Firmware {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.firmware)
}

// SetFirmware records an upload at the top of the history. An image of the same key that was uploaded already is refused, unless replace says to
// take its place, which removes the old entry. It is false for a refusal, which is decided under the lock, so that two uploads of one name at once
// cannot both be recorded.
func (s *Service) SetFirmware(f Firmware, replace bool) bool {
	s.mu.Lock()
	taken := slices.ContainsFunc(s.firmware, func(old Firmware) bool { return old.Key() == f.Key() })
	if taken && !replace {
		s.mu.Unlock()
		return false
	}
	s.firmware = slices.DeleteFunc(s.firmware, func(old Firmware) bool { return old.Key() == f.Key() })
	s.firmware = slices.Insert(s.firmware, 0, f)
	s.mu.Unlock()
	s.record("uploaded firmware", f.Key())
	return true
}

func (s *Service) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

func (s *Service) SetSettings(v Settings) {
	s.mu.Lock()
	s.settings = v
	s.mu.Unlock()
	s.record("saved settings", v.Name)
}

// Config is the collector's configuration as text, and what it was when it was last
// deployed: the diff of the two is what a deploy would change.
type Config struct{ Current, Deployed string }

const seedConfig = `{
  "collector": "eu-north-1",
  "listen": ":8125",
  "sample": 0.25,
  "sinks": [
    { "kind": "stdout" },
    { "kind": "file", "path": "/var/log/collector.log" }
  ]
}
`

func (s *Service) Config() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.config
}

func (s *Service) SetConfig(text string) {
	s.mu.Lock()
	s.config.Current = text
	s.mu.Unlock()
	s.record("saved config", fmt.Sprintf("%d bytes", len(text)))
}

func (s *Service) Rule() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rule
}

func (s *Service) SetRule(text string) {
	s.mu.Lock()
	s.rule = text
	s.mu.Unlock()
	s.record("saved paging rule", fmt.Sprintf("%d bytes", len(text)))
}

func (s *Service) Retention() RetentionPolicy {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.retention
}

func (s *Service) SetRetention(v RetentionPolicy) {
	s.mu.Lock()
	s.retention = v
	s.mu.Unlock()
	s.record("saved retention", fmt.Sprintf("%d days", v.Days))
}

// seedSinks is longer than the editor that shows it is high, so that it scrolls inside it.
const seedSinks = `{
  "stdout": { "format": "json" },
  "file": {
    "path": "/var/log/collector/events.log",
    "rotate": { "size": "64MB", "keep": 7 }
  },
  "http": {
    "url": "https://sink.example.com/events",
    "batch": 500,
    "retry": { "attempts": 5, "backoff": "2s" }
  }
}
`
