package render

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render/assets"
	"github.com/Olian04/webui/internal/sfnt"
	"github.com/Olian04/webui/test/util/assert"
)

// iconSheetAndFont is what an app is served for its icons: the stylesheet, and the font it names, parsed.
func iconSheetAndFont(t *testing.T, app *ir.App) (string, *sfnt.SFNT) {
	t.Helper()
	r, err := New(app, "/admin", []byte("0123456789abcdef"))
	assert.NoError(t, err)
	sheet, ok := r.Asset(r.served["fontawesome.css"])
	assert.True(t, ok)
	file, ok := r.Asset(r.served["fa-solid.woff"])
	assert.True(t, ok)
	assert.Equal(t, file.Mime, "font/woff")
	font, err := sfnt.ParseSFNT(file.Body, 0)
	assert.NoError(t, err)
	return string(sheet.Body), font
}

func TestAnAppThatNamesNoIconCarriesTheOnesTheLibraryDrawsAndNothingElse(t *testing.T) {
	t.Parallel()

	sheet, font := iconSheetAndFont(t, &ir.App{})
	core := assets.CoreIcons()
	assert.Equal(t, strings.Count(sheet, "@font-face"), 1)
	assert.Equal(t, strings.Count(sheet, ":before{"), len(core))
	codes := map[rune]bool{}
	for _, name := range core {
		code, _ := assets.IconCode(name)
		codes[code] = true
		assert.Contains(t, sheet, ".fa-"+name+":before{")
		assert.True(t, font.GlyphIndex(code) != 0)
	}
	assert.True(t, int(font.NumGlyphs()) <= len(codes)+1) // the glyphs, and the one that stands for a character the font has not got
}

// Every app has the same font: the icons that an app names are not in it, since they are drawn from a file of their own.
func TestTheFontIsTheSameForEveryAppWhatEverItNames(t *testing.T) {
	t.Parallel()

	bare, _ := iconSheetAndFont(t, &ir.App{})
	named, _ := iconSheetAndFont(t, &ir.App{Navigation: []ir.NavItem{{Kind: ir.NavKindURL, Label: "Docs", Icon: house, URL: "/docs"}}})
	assert.Equal(t, bare, named)
	first, err := New(&ir.App{}, "/admin", []byte("0123456789abcdef"))
	assert.NoError(t, err)
	second, err := New(&ir.App{Menu: []ir.NavItem{{Kind: ir.NavKindURL, Label: "Docs", Icon: house, URL: "/docs"}}}, "/admin", []byte("0123456789abcdef"))
	assert.NoError(t, err)
	assert.Equal(t, first.served["fa-solid.woff"], second.served["fa-solid.woff"])
}

var (
	house = ir.Symbol{ID: "fa-house", Width: 512, Height: 512, Path: "M10 10L90 90z"}
	bell  = ir.Symbol{ID: "fa-bell", X: 0, Y: 0, Width: 448, Height: 512, Path: "M1.5 2.5l3 4z"}
)

// sprite is the file of icons an app serves, or "" for an app that has none.
func sprite(t *testing.T, app *ir.App) string {
	t.Helper()
	r, err := New(app, "/admin", []byte("0123456789abcdef"))
	assert.NoError(t, err)
	name, ok := r.served["icons.svg"]
	if !ok {
		return ""
	}
	file, ok := r.Asset(name)
	assert.True(t, ok)
	assert.Equal(t, file.Mime, "image/svg+xml")
	return string(file.Body)
}

// The icons that an app names, in its sidebar and in its menu, in a group or not, are drawn from one file that has each once, by ID, with the box it is drawn in and its outline.
func TestTheIconsAnAppNamesAreOneFileOfSymbolsWithEachOnce(t *testing.T) {
	t.Parallel()

	got := sprite(t, &ir.App{
		Navigation: []ir.NavItem{
			{Kind: ir.NavKindURL, Label: "A", Icon: house, URL: "/a"},
			{Kind: ir.NavKindGroup, Label: "G", Icon: bell, Items: []ir.NavItem{{Kind: ir.NavKindURL, Label: "B", Icon: house, URL: "/b"}}},
		},
		Menu: []ir.NavItem{{Kind: ir.NavKindURL, Label: "C", Icon: bell, URL: "/c"}},
	})
	assert.Equal(t, got, `<svg xmlns="http://www.w3.org/2000/svg">`+
		`<symbol id="fa-bell" viewBox="0 0 448 512"><path d="M1.5 2.5l3 4z"/></symbol>`+
		`<symbol id="fa-house" viewBox="0 0 512 512"><path d="M10 10L90 90z"/></symbol>`+
		`</svg>`)
}

func TestAnAppThatNamesNoIconHasNoFileOfThem(t *testing.T) {
	t.Parallel()

	assert.Equal(t, sprite(t, &ir.App{}), "")
	assert.Equal(t, sprite(t, &ir.App{Navigation: []ir.NavItem{{Kind: ir.NavKindURL, Label: "A", URL: "/a"}}}), "")
}

// The core is what every app has, so an icon that the library draws and that is not in it is a blank where an icon was meant, on the pages whose app did not name it. The
// library names an icon in three ways: a constant of IconName, a class in a script or in markup, and a name that an app gave, which is not the library's to list.
func TestEveryIconThatTheLibraryDrawsIsInTheCoreList(t *testing.T) {
	t.Parallel()

	notIcons := map[string]bool{"solid": true, "solid-900": true} // the font's own class and the name of its file
	drawn := map[string]string{}                                  // the icon, and where it is named
	constant := regexp.MustCompile(`IconName = "([a-z0-9-]+)"`)
	class := regexp.MustCompile(`\bfa-([a-z0-9]+(?:-[a-z0-9]+)*)\b`)
	skip := map[string]bool{"fonts": true, "min": true, "css": true, "sfnt": true}
	assert.NoError(t, filepath.WalkDir("..", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && skip[d.Name()] {
			return filepath.SkipDir
		}
		if d.IsDir() || strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "_templ.go") || strings.HasSuffix(path, "_gen.go") || strings.HasSuffix(path, ".txt") || strings.HasSuffix(path, ".br") {
			return nil
		}
		raw, err := os.ReadFile(path) //nolint:gosec // G304: the files of this repository
		if err != nil {
			return err
		}
		for _, m := range constant.FindAllStringSubmatch(string(raw), -1) {
			drawn[m[1]] = path
		}
		for _, m := range class.FindAllStringSubmatch(string(raw), -1) {
			if !notIcons[m[1]] {
				drawn[m[1]] = path
			}
		}
		return nil
	}))
	assert.True(t, len(drawn) > 10)

	core := map[string]bool{}
	for _, name := range assets.CoreIcons() {
		core[name] = true
	}
	for name, where := range drawn {
		if !core[name] {
			t.Errorf("the icon %q is named in %s and is not in internal/render/assets/icons_core.txt: add it there", name, where)
		}
	}
	for name := range core {
		if _, ok := drawn[name]; !ok {
			t.Errorf("the icon %q is in icons_core.txt and the library draws no such icon: remove it there", name)
		}
	}
}
