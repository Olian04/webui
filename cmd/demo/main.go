// Command demo serves a small admin panel built with webui, over in-memory
// data. It exists to look at the library working; it is not part of its API.
//
// The app is a static config: every page, accessor and action is a top-level
// var, read top to bottom. devices.go is the place to start, and each file shows
// its own corner of the library:
//
//	devices.go   a table (paging, sorting, filters, search, row links), a form
//	             with tabs, a path and a query argument, a rejection
//	sites.go     a nested path, two stateful tables on one page, more search
//	alerts.go    row and bulk actions, a destructive role, links with arguments,
//	             every kind of outcome (success, warning, failure, then)
//	settings.go  forms: rules, Float, Slider, a placeholder, Secret, Email, Phone, Optional*
//	uploads.go   File: a logo and a certificate, kept by the app and served as downloads
//	system.go    a read-only form; a page guarded for editors; an unknown total
//	overview.go  the landing page, which shows the library all at once
//	activity.go  what is new: Tables of alerts and releases, Cards (a headline, small facts, a badge, a picture, a pager), a Calendar of releases, a When that shows a notice only while critical alerts are open
//	art.go       the pictures that page draws, made from a name and served from this site
//	auth.go      the surrounding authentication: sign in as a viewer or an editor at
//	             /login, and the Guards read the role from the request's context
//
//	go run ./cmd/demo                        # http://localhost:7689/admin/
//	go run ./cmd/demo -accent '#1f7a6d'      # override the theme's accent colour
//	go run ./cmd/demo -palette forest        # a theme with its own colours for each mode, and the status colours
//	go run ./cmd/demo -no-favicon -no-console-message -secret "at least sixteen bytes"
//	go run ./cmd/demo -broken                # the failed-to-compile page: three pages, broken in three ways
package main

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"slices"
	"time"

	// The code editor that the Editor and the Diff are drawn with: a program that has either imports it, and one that has
	// neither does not link it. The language services below import it too, so it is written here for the reader.
	_ "github.com/Olian04/webui/pkg/codeeditor"

	// The JSON language service for the editor: an optional import, since it is a worker of
	// its own. The program is smaller without it, and the editor still highlights.
	_ "github.com/Olian04/webui/pkg/codeeditor/json"

	// And TypeScript's, which is large (about 7 MB of worker), so it is the one to leave out when
	// the program should be small: the editor then highlights TypeScript and checks nothing.
	_ "github.com/Olian04/webui/pkg/codeeditor/typescript"
	"github.com/Olian04/webui/pkg/icon/fontawesome"
	"github.com/Olian04/webui/pkg/observe"
	"github.com/Olian04/webui/pkg/prom"
	"github.com/Olian04/webui/pkg/webui"
)

var app = webui.App{
	// The logo is any image.Image. The theme is left at its default here; the
	// -accent flag overrides the accent colour (see themeFor).
	Brand: webui.Brand{Name: "Collector", Logo: logo()},
	// What the app is, for the pages' meta description: what a search engine shows under the title.
	Description: "Collector: devices, alerts, rules and settings of a telemetry collector, in a small admin panel built with webui.",
	// Where the app says what went wrong that it could not tell the visitor. Left out, it logs nothing.
	Logger: slog.Default(),
	// The links behind their own button in the top bar, made of the same entries as the sidebar's: a NavURL on its own, a NavGroup of them under a caption, and a NavPage that opens a page
	// of the app, which is left out for a visitor whose Guard refuses it. A NavURL is used as written: a web address opens in a tab of its own, a path such as /login in this one.
	Menu: []webui.NavItem{
		webui.NavURL{Label: "Status page", Icon: fontawesome.HeartPulse, URL: "https://example.com/status"},
		webui.NavGroup{Label: "Help", Items: []webui.NavItem{
			webui.NavURL{Label: "Documentation", Icon: fontawesome.Book, URL: "https://pkg.go.dev/github.com/Olian04/webui/pkg/webui"},
			webui.NavURL{Label: "Report a problem", Icon: fontawesome.Bug, URL: "https://github.com/Olian04/webui/issues"},
		}},
		webui.NavGroup{Label: "Account", Items: []webui.NavItem{
			webui.NavPage{Page: Audit, Label: "My audit log", Icon: fontawesome.ClockRotateLeft},
			webui.NavURL{Label: "Log out", Icon: fontawesome.RightFromBracket, URL: "/login"},
		}},
	},
	// The sidebar, in the order written, and made of all four kinds of entry. A NavPage on its own is an entry with no category (the first here); a NavGroup is a category that opens and
	// closes, with an icon, open when it holds the page on screen; a NavPages is one entry for each address of a page that has arguments (the sites); a NavURL opens an address, in a tab of
	// its own when it is on the web (the last of the handbook). A page that is in no entry (a detail page, a form for a new device) lights the entry of its nearest ancestor.
	Navigation: []webui.NavItem{
		webui.NavPage{Page: Overview, Label: "Overview", Icon: fontawesome.House},
		webui.NavGroup{Label: "Platform", Icon: fontawesome.Server, Items: []webui.NavItem{
			webui.NavPage{Page: Devices, Label: "Devices", Icon: fontawesome.Display},
			webui.NavPage{Page: Compare, Label: "Compare devices", Icon: fontawesome.CodeCompare},
			webui.NavPage{Page: Sites, Label: "Sites", Icon: fontawesome.LocationDot},
			webui.NavPage{Page: Alerts, Label: "Alerts", Icon: fontawesome.Bell},
			webui.NavPage{Page: Activity, Label: "Activity", Icon: fontawesome.Bolt},
		}},
		webui.NavGroup{Label: "Sites", Icon: fontawesome.LocationDot, Items: []webui.NavItem{
			// A page with arguments has one entry for each address it lists: each site, which the page loads when a page is drawn. The page of a site lights its entry, and so does
			// any page below it that borrows its place.
			webui.NavPages[SiteArgs]{Page: SiteDetail, Load: siteAddresses, Label: siteLabel, Icon: fontawesome.LocationDot},
		}},
		webui.NavGroup{Label: "Configuration", Icon: fontawesome.Sliders, Items: []webui.NavItem{
			webui.NavPage{Page: Ingest, Label: "Ingest", Icon: fontawesome.Database},
			webui.NavPage{Page: Retention, Label: "Retention and archival policy for every kind of collected event"}, // no Icon: the place of one stays empty, and the label is cut short when it is wider than the sidebar
			webui.NavPage{Page: Configuration, Label: "Config", Icon: fontawesome.FileCode},
			webui.NavPage{Page: PagingRule, Label: "Paging rule", Icon: fontawesome.Code},
			webui.NavPage{Page: Languages, Label: "Languages", Icon: fontawesome.Code},
		}},
		webui.NavGroup{Label: "Operations", Icon: fontawesome.Gears, Items: []webui.NavItem{
			webui.NavPage{Page: System, Label: "System", Icon: fontawesome.WaveSquare},
			webui.NavPage{Page: HealthChecks, Label: "Health checks", Icon: fontawesome.HeartPulse},
			webui.NavPage{Page: Audit, Label: "Audit log", Icon: fontawesome.List},
			webui.NavPage{Page: JobLog, Label: "Job log", Icon: fontawesome.ListCheck},
			webui.NavPage{Page: AlertFeed, Label: "Alert feed", Icon: fontawesome.Bell},
			webui.NavPage{Page: FeedExamples, Label: "Feed examples", Icon: fontawesome.Comments},
			webui.NavPage{Page: FirmwarePage, Label: "Firmware", Icon: fontawesome.Database},
			webui.NavPage{Page: FilesRoot, Label: "Files", Icon: fontawesome.FolderOpen},
		}},
		webui.NavGroup{Label: "Handbook", Icon: fontawesome.Book, Items: []webui.NavItem{
			webui.NavPage{Page: HandbookRunbook, Label: "Runbook", Icon: fontawesome.BookOpen},
			webui.NavPage{Page: HandbookIncidents, Label: "Incidents", Icon: fontawesome.TriangleExclamation},
			webui.NavPage{Page: HandbookSinks, Label: "Sinks", Icon: fontawesome.Plug},
			webui.NavPage{Page: HandbookGlossary, Label: "Glossary", Icon: fontawesome.SpellCheck},
			webui.NavURL{Label: "The library's reference", Icon: fontawesome.ArrowUpRightFromSquare, URL: "https://pkg.go.dev/github.com/Olian04/webui/pkg/webui"},
		}},
	},
	Pages: webui.Pages{Overview, Devices, NewDevicePage, Details, Compare, Sites, SiteDetail, Alerts, AlertDetails, Activity, ReleaseDay, Ingest, Retention, Configuration, PagingRule, Languages, System, Audit, JobLog, AlertFeed, FeedExamples, FirmwarePage, FilesRoot, FilesAt, HandbookRunbook, HandbookIncidents, HandbookSinks, HandbookGlossary, HealthChecks},
}

var (
	broken           = flag.Bool("broken", false, "declare three invalid pages, each broken in its own way, to see the compile error page")
	accent           = flag.String("accent", "", "override the theme's accent colour, such as '#1f7a6d'")
	palette          = flag.String("palette", "", "use a prepared theme, with colours of its own for each mode: 'forest'")
	noFavicon        = flag.Bool("no-favicon", false, "do not make and serve the browser tab's icon from the logo (Brand.NoFavicon)")
	noConsoleMessage = flag.Bool("no-console-message", false, "leave out the generator tag and the line in the browser's console that say what built the pages (App.NoConsoleMessage)")
	sessionSecret    = flag.String("secret", "", "the secret that keys the addresses of an editor's context files, of at least 16 bytes; the same on every instance behind a balancer (App.Secret)")
)

// Arguments must be string, bool, int, int64 or float64, or a slice of one of them for a
// query parameter that repeats, so a map is a mistake that Compile reports, with the page
// and a fix, rather than a panic. The one field is also the one in the path, so the page
// has the one problem.
type brokenArgs struct{ When map[string]int }

var Broken = webui.Page[brokenArgs]{Path: "/event/{when}", View: webui.Stack{}}

// A Table is given one source of its rows, a Loader, and a Table that is given two cannot be written. This one is given a loader that has nothing to load with: Compile says so, with what to
// set.
var BrokenTable = webui.Page[webui.None]{
	Path: "/broken/source",
	View: webui.Table[Device]{
		Title:   "Events",
		Loader:  webui.RowsLoader[Device]{},
		Columns: []webui.Accessor[Device]{DeviceID},
	},
}

// Note is the model of the one field of the broken pages: a text.
type Note struct{ Text string }

// A pattern is RE2, which has no lookahead, and this one has: Compile says so, and what to write instead.
var BrokenPattern = webui.Page[webui.None]{
	Path: "/broken/pattern",
	View: webui.Form[Note]{
		Title: "A code",
		Load:  func(context.Context) (Note, webui.Loaded) { return Note{}, webui.Ready() },
		Fields: []webui.Accessor[Note]{webui.String[Note]{
			Label: "Code",
			Load:  func(n Note) string { return n.Text },
			Store: func(n *Note, v string) { n.Text = v },
			Rules: webui.StringRules{Pattern: &webui.PatternRule{Expr: `(?=.*\d)[a-z0-9]+`, Message: "letters, with a digit somewhere"}},
		}},
		Submit: webui.Action[Note]{Run: func(context.Context, Note) (webui.Outcome, error) { return webui.Success("Saved"), nil }},
	},
}

// brokenPages are the pages that -broken adds, each broken in a way of its own.
var brokenPages = webui.Pages{Broken, BrokenTable, BrokenPattern}

// themeFor overrides the accent. A Theme is four colours (Accent, OK, Warning,
// Critical) for both modes, and, in Light and Dark, what an app gives one mode alone; the
// library derives the rest and tunes it for light and dark, which are the viewer's choice.
// A value that is not a hex colour is a Compile error, so a colour cannot break out of its
// declaration, and one that cannot be read where it is drawn is too.
func themeFor(accent, palette string) webui.Theme {
	theme := webui.Theme{}
	if palette == "forest" {
		theme = forest
	}
	if accent != "" {
		theme.Accent = webui.Color(accent)
	}
	return theme
}

// forest is a prepared theme: the colours of the Theme are those of both modes, and Light and Dark are what the app gives one mode alone, here the page's background (Canvas, from which
// the panels, the borders and the text are derived) and colours for the status badges that are tuned to read on it.
var forest = webui.Theme{
	Accent: "#2e7d5b", OK: "#2e7d32", Warning: "#b26a00", Critical: "#b3261e",
	Light: webui.ModeColors{Canvas: "#f3f6f2", Accent: "#256d4e"},
	Dark:  webui.ModeColors{Canvas: "#101612", Accent: "#2a7552", OK: "#66bb6a", Warning: "#ffb74d", Critical: "#c62828"},
}

func main() {
	addr := flag.String("addr", ":7689", "listen address")
	flag.Parse()

	a := app
	a.Theme = themeFor(*accent, *palette)
	a.Brand.NoFavicon = *noFavicon
	a.NoConsoleMessage = *noConsoleMessage
	if *sessionSecret != "" {
		a.Secret = []byte(*sessionSecret)
	}
	observer, err := prom.New(registry) // what the app counts, to be served below with the program's own
	if err != nil {
		log.Fatal(err)
	}
	a.Observers = []observe.Observer{observer}
	if *broken {
		a.Pages = append(slices.Clone(a.Pages), brokenPages...)
	}

	// Compile never returns a nil handler: a broken app serves its own errors.
	// MustCompile is the fail-fast form, for a process that should refuse to start.
	handler, err := a.Compile("/admin")
	if err != nil {
		log.Println("webui:", err)
	}

	log.Printf("listening on http://localhost%s/admin/", *addr)
	// A program that takes uploads bounds how long it waits for a request, body included, as ReadHeaderTimeout alone does not.
	srv := &http.Server{Addr: *addr, Handler: routes(handler), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: time.Minute}
	log.Fatal(srv.ListenAndServe())
}

// routes is the whole site: the app behind authentication, and the pages that sign in
// and out. webui does no authentication of its own, so this is where it is.
func routes(app http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/admin/", authenticated(app))
	mux.Handle("GET /uploads/{name}", authenticated(http.HandlerFunc(serveUpload))) // what a File holds, served by the app: see uploads.go
	mux.Handle("GET /uploads/{name}/thumb", authenticated(http.HandlerFunc(serveThumb)))
	mux.HandleFunc("GET /art/{name}", serveArt)          // the pictures of the Activity page: made from the name, on this site
	mux.Handle("GET /metrics", metricsHandler(registry)) // the program's own, with the app's (App.Observers) in it
	mux.HandleFunc("GET /login", loginPage)              // the app's menu links here: "Log out"
	mux.Handle("POST /login", http.NewCrossOriginProtection().Handler(http.HandlerFunc(login)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/", http.StatusFound)
	})
	return mux
}
