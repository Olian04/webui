package webui

import (
	"image"
	"log/slog"
	"reflect"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/pkg/observe"
)

// App is the declaration of an admin UI. Compile produces the runtime handler.
type App struct {
	// Brand is the name and logo shown in the sidebar, or at the start of the top bar when the app has no sidebar.
	Brand Brand

	// Description is what the app is, in a sentence or two of plain text, for the pages' `<meta name="description">`: what a search engine and a link preview show
	// under the title. It is the same on every page, since the app's pages are views of one thing; a page that needs its own is the application's to serve. Left empty, the
	// pages have none, since a made-up one says nothing. Roughly 50 to 160 characters is what a search engine shows whole.
	Description string

	// NoConsoleMessage turns off the two marks that say what the pages were built with: a `<meta name="generator" content="webui">` in each page's head, and one line in the browser's
	// console, the first time a tab opens a page, that says so and links to the library's repository. They are for the developer who opens the console or the source of
	// the page and wonders; they cost nothing a visitor sees, and a page that does not want them says so here.
	NoConsoleMessage bool

	// Theme restyles the app's colours.
	Theme Theme

	// Pages are the pages to serve. Each page that another links to must be here.
	Pages Pages

	// Navigation is the sidebar, in this order: a [NavPage] for a page with no arguments, a [NavPages] for a page that lists an entry for each of several addresses, a [NavURL] for
	// an address, and a [NavGroup] for a category that holds some of them and that the visitor opens and shuts. A page that is in no entry is not in the sidebar, and lights the
	// entry of its nearest ancestor. With none, the app has no sidebar, and the top bar begins with its mark. A page is listed once.
	Navigation []NavItem

	// Menu is the links behind the button in the top bar that is not part of the sidebar: signing out, an account page on another service, the documentation. It is a list of the
	// same entries, a [NavURL], a [NavPage] and a [NavGroup] of them, where a group is a caption above its entries. With none, there is no button.
	Menu []NavItem

	// Observers are told what the app does, each of them of every event, so that the program can count it or keep a record of it: the requests each page answers and how long they take,
	// how long the application's Load functions take and how often they fail, what actions come to, searches, exports, and the sidebar entries of pages that list several. An
	// [observe.Observer] takes the events it cares about and ignores the rest, so one program can have a counter and a log, side by side. The
	// [github.com/Olian04/webui/pkg/prom] package makes one of a Prometheus registry, [observe.Logger] one of a [log/slog.Logger] that writes a line for each event, and the program can write one of its own for any other kind. Left empty, the app counts nothing.
	//
	// The app serves none of it. The program serves what it collects where it serves the rest of its own, so what is exposed, where, and to whom stay its decisions:
	//
	//	reg := prometheus.NewRegistry()
	//	observer, err := prom.New(reg)
	//	handler := webui.App{Observers: []observe.Observer{observer, observe.Logger(slog.Default())}, Pages: pages}.MustCompile("/admin")
	//	http.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	Observers []observe.Observer

	// Logger is where the app says what went wrong that it could not tell the visitor: a Load that
	// failed, a panic in the application's code, a table export that was cut. It is a
	// [log/slog.Logger], so the application decides where the lines go and at what level. Left nil,
	// the app logs nothing at all: it does not fall back to the default logger, so a library that
	// is mounted in a program is silent until that program asks otherwise.
	//
	//	handler := webui.App{Logger: slog.Default(), Pages: pages}.MustCompile("/admin")
	//
	// Every message begins with "webui:", and names the page by its path template where it is about
	// one, and a line that is about a request has its "correlation_id", the one that [observe.CorrelationID] reads in the application's own code. An error's cause is in the log and never on the page, since it may name what the visitor
	// should not see. What the app did, as opposed to what went wrong in it, is told to [App.Observers], and [observe.Logger] writes that to a logger.
	Logger *slog.Logger

	// Secret keys the addresses of an [Editor]'s Context files. They are served from addresses
	// that carry a key, which a page gives only to a visitor who may edit the editor, so the
	// files are as private as the page is. Left empty, the app makes a random secret when it
	// starts, which is right for one process. Behind more than one instance, set the same
	// value, of at least 16 bytes, on every one: a page drawn by one instance hands out
	// addresses that another must accept. Changing it, like restarting, changes the addresses,
	// so a browser fetches the files again once.
	Secret []byte
}

// Brand is the product identity shown in the sidebar, or at the start of the top bar when the app has no sidebar.
//
// The browser tab's icon is made from Logo: scaled to the sizes browsers ask
// for and served by the app, so there is no file to produce and host. An app with
// no Logo gets the library's own mark. NoFavicon turns that off.
type Brand struct {
	// Name is the product's name, shown in the sidebar and as the first
	// breadcrumb, and in the tab title.
	Name string

	// Logo is shown in the sidebar and scaled into the browser's favicon. Any
	// [image.Image] will do.
	Logo image.Image

	// NoFavicon stops the favicon being generated and served, for an app that
	// brings its own.
	NoFavicon bool
}

// Color is a colour written as a hex string: "#3d71d9", or "#3d7" short, or
// "#3d71d9cc" with an alpha. Compile refuses anything else, so a colour cannot
// close the declaration it is written into.
type Color string

// Theme is what an app may restyle. Left at its zero value, the app has the design as it is.
//
// Four colours carry meaning: Accent, OK, Warning and Critical. Each is the colour as the
// design draws it; the library derives the rest (hover, the readable text tint, the faint
// background and border of a badge) and tunes them for light and dark, which are the
// viewer's choice and not the app's. A field left empty keeps the design's own colour.
//
// Light and Dark are what the app gives one mode alone: a colour there wins over the
// one given above, in that mode, and each has a Canvas, the page's background in that mode,
// from which the library derives every other surface, the borders and the text, so that a theme
// can be a whole look and not four spots of colour on the design's own. A Canvas is one colour,
// which cannot be right in both light and dark, so it is given for the mode it is for, and an app
// may give one for either or both. The viewer still chooses between the modes, which are the
// design's own light and dark: a Theme does not add a third.
//
// Compile checks that what it derives can be read: the text on the surfaces it is drawn on
// at 4.5:1, and what is only decoration at 3:1, in each mode. A colour that fails is an
// error that names the field, the pair and what to change, and not a button whose label is
// out of sight.
type Theme struct {
	// Accent is interactive: primary buttons, links, the active entry in the
	// sidebar, the focus ring. White is drawn on it, so it must be deep enough for that.
	Accent Color

	// OK is healthy, saved: a badge with ToneOK, and the toast of a Success.
	OK Color

	// Warning is attention without failure: a badge with ToneWarning.
	Warning Color

	// Critical is failed, destructive: a badge with ToneCritical, error text, the
	// destructive button, which has a white label.
	Critical Color

	// Light is what the app gives the light theme alone.
	Light ModeColors

	// Dark is what the app gives the dark theme alone.
	Dark ModeColors
}

// ModeColors are an app's colours for one mode, which win over the Theme's own in that mode. A field
// left empty is the Theme's colour, or the design's if the Theme has none.
type ModeColors struct {
	// Canvas is the page's background in the mode, an opaque colour. The panels, what is raised
	// above them, inputs, borders, hover and text are derived from it, lighter or darker as the mode asks.
	Canvas Color

	// Accent, OK, Warning and Critical are those of the Theme, for this mode only.
	Accent, OK, Warning, Critical Color
}

// pageLike is Page[A] with the argument type erased so Pages can mix A.
type pageLike interface {
	pagePath() string
	pageArgType() reflect.Type
	validatePage(f *facts) []CompileError
	lowerPage() *ir.Page
}

// Pages is the list of pages in an [App]. A [Page] differs by its argument type,
// so the elements are an interface that only [Page] implements.
type Pages []pageLike
