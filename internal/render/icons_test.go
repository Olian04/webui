package render

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render/assets"
	"github.com/Olian04/webui/test/util/assert"
)

var (
	house = ir.Symbol{ID: "fa-house", Width: 512, Height: 512, Path: "M10 10L90 90z"}
	bell  = ir.Symbol{ID: "fa-bell", X: 0, Y: 0, Width: 448, Height: 512, Path: "M1.5 2.5l3 4z"}
)

// sprite is the file of icons an app serves.
func sprite(t *testing.T, app *ir.App) string {
	t.Helper()
	r, err := New(app, "/admin", []byte("0123456789abcdef"))
	assert.NoError(t, err)
	name, ok := r.served["icons.svg"]
	assert.True(t, ok)
	file, ok := r.Asset(name)
	assert.True(t, ok)
	assert.Equal(t, file.Mime, "image/svg+xml")
	return string(file.Body)
}

// ids are the IDs of the symbols in a file of icons, in order.
func ids(file string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`<symbol id="([^"]+)"`).FindAllStringSubmatch(file, -1) {
		out = append(out, m[1])
	}
	return out
}

// The icons that the library draws are in every app's file of icons, whatever the app names, each once, as "webui-" and its name.
func TestTheFileOfIconsHasTheIconsTheLibraryDrawsWhateverTheAppNames(t *testing.T) {
	t.Parallel()

	var want []string
	for _, c := range assets.CoreIcons() {
		want = append(want, "webui-"+c.Name)
	}
	assert.True(t, len(want) >= 19)
	assert.DeepEqual(t, ids(sprite(t, &ir.App{})), want)
	named := ids(sprite(t, &ir.App{Navigation: []ir.NavItem{{Kind: ir.NavKindURL, Label: "A", Icon: house, URL: "/a"}}}))
	assert.DeepEqual(t, named, append(append([]string{}, want...), "fa-house"))
}

// The icons that an app names, in its sidebar and in its menu, in a group or not, are in the same file, each once, by ID, with the box it is drawn in and its outline, after the
// library's own.
func TestTheIconsAnAppNamesAreInTheFileWithEachOnce(t *testing.T) {
	t.Parallel()

	got := sprite(t, &ir.App{
		Navigation: []ir.NavItem{
			{Kind: ir.NavKindURL, Label: "A", Icon: house, URL: "/a"},
			{Kind: ir.NavKindGroup, Label: "G", Icon: bell, Items: []ir.NavItem{{Kind: ir.NavKindURL, Label: "B", Icon: house, URL: "/b"}}},
		},
		Menu: []ir.NavItem{{Kind: ir.NavKindURL, Label: "C", Icon: bell, URL: "/c"}},
	})
	assert.True(t, strings.HasSuffix(got, `<symbol id="fa-bell" viewBox="0 0 448 512"><path d="M1.5 2.5l3 4z"/></symbol>`+
		`<symbol id="fa-house" viewBox="0 0 512 512"><path d="M10 10L90 90z"/></symbol></svg>`))
	assert.Equal(t, strings.Count(got, `id="fa-house"`), 1)
	assert.Equal(t, strings.Count(got, `id="fa-bell"`), 1)
}

// A library icon and an icon that an app names cannot be mistaken for each other: the library's are "webui-" and a name, and a set's are its own prefix.
func TestAnIconOfTheAppsWithTheNameOfOneOfTheLibrarysIsAnotherIcon(t *testing.T) {
	t.Parallel()

	gear := ir.Symbol{ID: "gear", Width: 10, Height: 10, Path: "M0 0z"}
	got := ids(sprite(t, &ir.App{Menu: []ir.NavItem{{Kind: ir.NavKindURL, Label: "A", Icon: gear, URL: "/a"}}}))
	assert.True(t, slicesContain(got, "gear") && slicesContain(got, "webui-gear"))
}

func slicesContain(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// The icons the library draws are IconName constants (and the Markdown renderer's copy and check, which are IconName constants too), and the file of icons has a symbol for each of
// them. An icon that is named and is not in icons_core.txt is a blank where an icon was meant, and one that is in it and is not named is a symbol that no page refers to.
func TestEveryIconThatTheLibraryDrawsIsInTheCoreList(t *testing.T) {
	t.Parallel()

	core := map[string]bool{}
	for _, c := range assets.CoreIcons() {
		core[c.Name] = true
	}
	drawn := map[string]string{} // the icon, and where it is named
	constant := regexp.MustCompile(`IconName = "([a-z0-9-]+)"`)
	oldClass := regexp.MustCompile(`\bfa-(solid|[a-z0-9]+(?:-[a-z0-9]+)*)\b`)
	skip := map[string]bool{"min": true, "css": true, "node_modules": true}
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
		// There is no icon font: a class of it in the library is an icon that is drawn by a mechanism that does not exist.
		if m := oldClass.FindStringSubmatch(string(raw)); m != nil && !strings.HasSuffix(path, "icon.go") {
			t.Errorf("%s names the class fa-%s: there is no icon font, the icons are drawn from the file of icons (components.Icon)", path, m[1])
		}
		return nil
	}))
	assert.True(t, len(drawn) > 10)

	for name, where := range drawn {
		if !core[name] {
			t.Errorf("the icon %q is named in %s and is not in internal/render/assets/icons_core.txt: add it there, and run make icons", name, where)
		}
	}
	for name := range core {
		if _, ok := drawn[name]; !ok {
			t.Errorf("the icon %q is in icons_core.txt and the library draws no such icon: remove it there, and run make icons", name)
		}
	}
}
