package webui_test

import (
	drawing "github.com/Olian04/webui/internal/icon"
	"math"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Olian04/webui/pkg/icon/fontawesome"
	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// drawn is an Icon of a test's own: the symbol it is given. Only this module can write one, which is what seals Icon.
type drawn drawing.Symbol

func (d drawn) Symbol() drawing.Symbol { return drawing.Symbol(d) }

// shape is a well-formed icon with the ID it is given, drawn in a ten by ten box.
func shape(id string) drawn {
	return drawn{ID: id, ViewBox: drawing.ViewBox{Width: 10, Height: 10}, SVGPath: "M0 0L10 10z"}
}

// panics is an Icon whose Symbol fails.
type panics struct{}

func (panics) Symbol() drawing.Symbol { panic("no drawing") }

// iconApp has one entry for each icon it is given, each to a page of its own.
func iconApp(icons ...webui.Icon) webui.App {
	var pages webui.Pages
	var nav []webui.NavItem
	for i, icon := range icons {
		id := webui.PageID[webui.NoArgs]("/p" + string(rune('a'+i)))
		pages = append(pages, webui.Page[webui.NoArgs]{Path: id, View: webui.Stack{}})
		nav = append(nav, webui.NavPage{Page: id, Label: "Entry " + string(rune('A'+i)), Icon: icon})
	}
	return webui.App{Pages: pages, Navigation: nav}
}

func compileProblems(t *testing.T, app webui.App) string {
	t.Helper()
	var all string
	for _, e := range compileErrors(t, app) {
		all += e.Error() + "\n"
	}
	return all
}

// An icon is data that the app is compiled with, so what is wrong with it is said at startup, naming the entry and what to change: a drawing that cannot be a symbol of the file
// of icons is not found as a missing picture in a page.
func TestCompileRefusesAnIconThatIsNotWellFormed(t *testing.T) {
	t.Parallel()

	box := drawing.ViewBox{Width: 10, Height: 10}
	for name, tc := range map[string]struct {
		icon webui.Icon
		want []string
	}{
		"an ID with a capital":       {drawn{ID: "Fa-house", ViewBox: box, SVGPath: "M0 0z"}, []string{"App.Navigation[0]", "Icon", `"Fa-house"`}},
		"an ID with a space":         {drawn{ID: "fa house", ViewBox: box, SVGPath: "M0 0z"}, []string{"App.Navigation[0]", `"fa house"`}},
		"an ID with a quote":         {drawn{ID: `a"b`, ViewBox: box, SVGPath: "M0 0z"}, []string{"App.Navigation[0]", "ID"}},
		"no ID":                      {drawn{ViewBox: box, SVGPath: "M0 0z"}, []string{"App.Navigation[0]", "ID"}},
		"a box with no width":        {drawn{ID: "a", ViewBox: drawing.ViewBox{Height: 10}, SVGPath: "M0 0z"}, []string{"App.Navigation[0]", "ViewBox"}},
		"a negative height":          {drawn{ID: "a", ViewBox: drawing.ViewBox{Width: 10, Height: -1}, SVGPath: "M0 0z"}, []string{"App.Navigation[0]", "ViewBox"}},
		"a box that is not a number": {drawn{ID: "a", ViewBox: drawing.ViewBox{Width: math.NaN(), Height: 10}, SVGPath: "M0 0z"}, []string{"App.Navigation[0]", "ViewBox"}},
		"an infinite box":            {drawn{ID: "a", ViewBox: drawing.ViewBox{X: math.Inf(1), Width: 10, Height: 10}, SVGPath: "M0 0z"}, []string{"App.Navigation[0]", "ViewBox"}},
		"no path":                    {drawn{ID: "a", ViewBox: box}, []string{"App.Navigation[0]", "Path"}},
		"a path with markup":         {drawn{ID: "a", ViewBox: box, SVGPath: `M0 0"/><script>alert(1)</script>`}, []string{"App.Navigation[0]", "Path"}},
		"a path with a word":         {drawn{ID: "a", ViewBox: box, SVGPath: "move to the corner"}, []string{"App.Navigation[0]", "Path"}},
		"a Symbol that panics":       {panics{}, []string{"App.Navigation[0]", "Icon", "Symbol"}},
	} {
		refuses(t, compileProblems(t, iconApp(tc.icon)), tc.want...)
		_ = name
	}
}

func TestCompileAcceptsAnIconOfASetAndOneOfTheProgramsOwn(t *testing.T) {
	t.Parallel()

	_, err := iconApp(fontawesome.House, shape("acme-logo"), nil).Compile("/admin")
	assert.NoError(t, err) // a nil icon is no icon
}

// The app serves one file with every icon it names, so one name cannot be two drawings.
func TestCompileRefusesTwoDifferentDrawingsWithOneID(t *testing.T) {
	t.Parallel()

	same := drawn{ID: "fa-house", ViewBox: drawing.ViewBox{Width: 10, Height: 10}, SVGPath: "M5 5z"} // not the house of the set
	refuses(t, compileProblems(t, iconApp(fontawesome.House, same)), "App.Navigation[1]", "Icon", `"fa-house"`, "App.Navigation[0]")
	_, err := iconApp(fontawesome.House, fontawesome.House, shape("a"), shape("a")).Compile("/admin")
	assert.NoError(t, err) // the same drawing again is one icon
}

// What an entry says of its icon is a reference to a symbol in the file the app serves, and the file has that symbol, drawn from what the icon gave.
func TestAnIconIsDrawnFromTheAppsFileOfIcons(t *testing.T) {
	t.Parallel()

	h := iconApp(fontawesome.House, shape("acme-logo")).MustCompile("/admin")
	p := pageOf(t, h, "/admin/pa")
	sprite := assetURL(t, h, "icons.svg")
	assert.True(t, regexp.MustCompile(`^/admin/_webui/icons\.[0-9a-f]{8}\.svg$`).MatchString(sprite))

	entry := page.One(t, "the first entry", p.ByRole("link", "Entry A"))
	icon := entry.Children()[0]
	assert.Equal(t, icon.Tag(), "svg")
	assert.Equal(t, icon.Attr("aria-hidden"), "true") // the entry is called by its label
	assert.Equal(t, icon.Children()[0].Attr("href"), sprite+"#fa-house")
	assert.Equal(t, page.One(t, "the second entry", p.ByRole("link", "Entry B")).Children()[0].Children()[0].Attr("href"), sprite+"#acme-logo")

	rec := serve(h, http.MethodGet, sprite)
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, rec.Header().Get("Content-Type"), "image/svg+xml")
	assert.Contains(t, rec.Header().Get("Cache-Control"), "immutable")
	body := rec.Body.String()
	assert.Contains(t, body, `<symbol id="fa-house" viewBox="0 0 512 512"><path d="M277.8 8.6`)
	assert.Contains(t, body, `<symbol id="acme-logo" viewBox="0 0 10 10"><path d="M0 0L10 10z"/></symbol>`)
}

// A page carries a reference and not the outline, which is the reason for the file: the same entries with an outline each made every page about twice as big.
func TestAPageCarriesAReferenceToAnIconAndNotItsOutline(t *testing.T) {
	t.Parallel()

	h := iconApp(fontawesome.House, fontawesome.Bell, fontawesome.Server).MustCompile("/admin")
	body := serve(h, http.MethodGet, "/admin/pa").Body.String()
	assert.False(t, strings.Contains(body, "<path"))
	assert.False(t, strings.Contains(body, "M277.8 8.6"))
}

// The file of icons is the library's own as well, so an app that names no icon has one, and it has only the library's.
func TestAnAppThatNamesNoIconHasAFileOfOnlyTheLibrarysIcons(t *testing.T) {
	t.Parallel()

	h := iconApp(nil, nil).MustCompile("/admin")
	file := serve(h, http.MethodGet, assetURL(t, h, "icons.svg")).Body.String()
	assert.Contains(t, file, `<symbol id="webui-chevron-down"`)
	assert.False(t, strings.Contains(file, `id="fa-`))
}

// Every Font Awesome icon is a value of the set, drawn as one path in a box that starts at 0,0, so that an icon that is not in the set is not a name in the program.
func TestEveryFontAwesomeIconIsWellFormed(t *testing.T) {
	t.Parallel()

	for name, icon := range map[string]webui.Icon{"House": fontawesome.House, "Bell": fontawesome.Bell, "N0": fontawesome.N0, "ArrowUpRightFromSquare": fontawesome.ArrowUpRightFromSquare, "Display": fontawesome.Display} {
		sym := icon.Symbol()
		assert.True(t, strings.HasPrefix(sym.ID, "fa-"))
		assert.Equal(t, sym.ViewBox.Height, 512.0)
		assert.True(t, sym.ViewBox.Width > 0 && sym.SVGPath != "")
		_ = name
	}
	assert.Equal(t, fontawesome.House.Symbol().ID, "fa-house")
	assert.Equal(t, fontawesome.ArrowUpRightFromSquare.Symbol().ID, "fa-arrow-up-right-from-square")
	assert.Equal(t, fontawesome.N0.Symbol().ID, "fa-0")
}

// docs/icons.html is the page to pick an icon from, and it is written by the same build as the values, so it has a symbol and a button for each of them, by the same names: a page that
// lacks an icon, or names one the package does not have, is one that was not rebuilt (make icons).
func TestTheIconCatalogueHasEveryFontAwesomeIcon(t *testing.T) {
	t.Parallel()

	gen, err := os.ReadFile("../pkg/icon/fontawesome/icons_gen.go")
	assert.Equal(t, err, nil)
	cat, err := os.ReadFile("../docs/icons.html")
	assert.Equal(t, err, nil)

	// "var House = SVG{id: "fa-house"": the Go name and the icon's name, in the values; and in the page, in the button of each.
	values := regexp.MustCompile(`(?m)^var (\w+) = SVG\{id: "fa-([^"]+)"`).FindAllStringSubmatch(string(gen), -1)
	buttons := regexp.MustCompile(`<button type="button" class="cell" data-go="([^"]+)" data-fa="([^"]+)">`).FindAllStringSubmatch(string(cat), -1)
	symbols := regexp.MustCompile(`<symbol id="fa-([^"]+)" viewBox`).FindAllStringSubmatch(string(cat), -1)
	assert.True(t, len(values) > 1000)
	assert.Equal(t, len(buttons), len(values))
	assert.Equal(t, len(symbols), len(values))
	for i, v := range values {
		assert.Equal(t, buttons[i][1], v[1])
		assert.Equal(t, buttons[i][2], v[2])
		assert.Equal(t, symbols[i][1], v[2])
	}
}

// ByName finds an icon by its Font Awesome name, for each of them: a lookup that was not rebuilt with the values (make icons) lacks one, or has one that is not there.
func TestByNameFindsEveryFontAwesomeIconByItsName(t *testing.T) {
	t.Parallel()

	gen, err := os.ReadFile("../pkg/icon/fontawesome/icons_gen.go")
	assert.Equal(t, err, nil)
	values := regexp.MustCompile(`(?m)^var (\w+) = SVG\{id: "fa-([^"]+)"`).FindAllStringSubmatch(string(gen), -1)
	assert.True(t, len(values) > 1000)
	for _, v := range values {
		got, ok := fontawesome.ByName(v[2])
		assert.True(t, ok)
		assert.Equal(t, got.Symbol().ID, "fa-"+v[2]) // it is that icon, and not another
	}

	arrow, ok := fontawesome.ByName("arrow-up-right-from-square")
	assert.True(t, ok)
	assert.Equal(t, arrow, fontawesome.ArrowUpRightFromSquare)
	old, ok := fontawesome.ByName("times") // Font Awesome ships this alias of "xmark" as an icon of its own
	assert.True(t, ok)
	assert.Equal(t, old, fontawesome.Times)
	digit, ok := fontawesome.ByName("0") // a name that starts with a digit is N0 in Go
	assert.True(t, ok)
	assert.Equal(t, digit, fontawesome.N0)
}

// A name that is not a Font Awesome icon's is not found, and the lookup does not guess: not the Go name, not another case, not a name with a space, not nothing.
func TestByNameDoesNotGuess(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", "nothing", "House", "HOUSE", "house ", " house", "ArrowUpRightFromSquare"} {
		_, ok := fontawesome.ByName(name)
		assert.False(t, ok)
	}
}
