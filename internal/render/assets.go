package render

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/a-h/templ"

	"github.com/Olian04/webui/internal/assetserve"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render/assets"
)

// AssetDir is where framework assets are served, under the mount prefix. Page
// paths may not start with it; validate enforces that.
const AssetDir = "/_webui"

// failureHead inlines the stylesheet, because the failure page is served at
// every address and cannot assume any asset route exists.
var failureHead = sync.OnceValue(func() templ.Component {
	css, err := assets.FS.ReadFile("min/css/app.css")
	if err != nil {
		return templ.NopComponent
	}
	return templ.Raw("<style>" + string(css) + "</style>")
})

// buildAssets reads, hashes and compresses every file the app serves under AssetDir, once, so that
// a request does no work. Each is named for a short hash of its contents before the extension: the
// address changes when, and only when, the file does, so it is cached for a year as immutable. It
// sets the files by the name they are served as, and that name by the one they are known by here
// ("app.css"), which is what a page links to.
func (r *Renderer) buildAssets() error {
	r.files, r.served = map[string]*assetserve.Blob{}, map[string]string{}
	add := func(logical string, body []byte, mime string, brotli ...[]byte) {
		sum := sha256.Sum256(body)
		hash := hex.EncodeToString(sum[:4])
		ext := path.Ext(logical)
		name := strings.TrimSuffix(logical, ext) + "." + hash + ext
		b := &assetserve.Blob{Mime: mime, Cache: "public, max-age=31536000, immutable", ETag: `"` + hash + `"`, Body: body}
		if assetserve.Compressible(mime) {
			if gz := assetserve.Gzip(body); len(gz) < len(body) {
				b.Gzip = func() []byte { return gz } // only a file that shrinks is offered compressed
				if len(brotli) > 0 && brotli[0] != nil {
					pre := brotli[0] // made when the file was built, at the best level
					b.Brotli = func() []byte { return pre }
				} else {
					b.Brotli = sync.OnceValue(func() []byte { return assetserve.Brotli(body) }) // a file the app made: the first time it is asked for
				}
			}
		}
		r.files[name], r.served[logical] = b, name
	}
	read := func(path string) ([]byte, error) { return assets.FS.ReadFile(path) }
	// precompressed is the Brotli copy that the build wrote beside a file (see tools/precompress), or nil when there is none.
	precompressed := func(path string) []byte {
		b, err := assets.FS.ReadFile(path + ".br")
		if err != nil {
			return nil
		}
		return b
	}

	r.addSprite(add)

	for logical, file := range map[string]string{"app.css": "min/css/app.css", "enhance.js": "min/js/enhance.js"} {
		body, err := read(file)
		if err != nil {
			return err
		}
		mime := "text/css; charset=utf-8"
		if strings.HasSuffix(logical, ".js") {
			mime = "text/javascript; charset=utf-8"
		}
		add(logical, body, mime, precompressed(file))
	}
	if err := r.readPrefs(read); err != nil {
		return err
	}
	fileJS, err := read("min/js/file.js")
	if err != nil {
		return err
	}
	add("file.js", fileJS, "text/javascript; charset=utf-8", precompressed("min/js/file.js"))
	uploadJS, err := read("min/js/upload.js")
	if err != nil {
		return err
	}
	add("upload.js", uploadJS, "text/javascript; charset=utf-8", precompressed("min/js/upload.js"))
	phoneJS, err := read("min/js/phone.js")
	if err != nil {
		return err
	}
	add("phone.js", phoneJS, "text/javascript; charset=utf-8", precompressed("min/js/phone.js"))
	if r.hasTheme() {
		add("theme.css", themeCSS(r.app.Theme), "text/css; charset=utf-8")
	}
	if r.hasLogo() {
		add("logo", r.app.Brand.Logo, r.app.Brand.Mime)
	}
	for _, f := range r.app.Brand.Favicons {
		add(faviconName(f.Size), f.PNG, "image/png")
	}
	if r.app.Brand.DefaultFavicon {
		body, err := read("favicon.svg")
		if err != nil {
			return err
		}
		add("favicon.svg", body, "image/svg+xml")
	}
	return nil
}

// Asset is the file served under the name, or false for a name no file has.
func (r *Renderer) Asset(name string) (*assetserve.Blob, bool) {
	b, ok := r.files[name]
	return b, ok
}

// faviconName is the asset a favicon of one size is served as.
func faviconName(size int) string { return "favicon-" + strconv.Itoa(size) + ".png" }

// addSprite makes the one file that has the drawing of each icon that is drawn on the app's pages, and serves it: the icons that the library draws itself, which every app has, and the
// ones that the app names. An app can name an icon in two places only, an entry of its Navigation and one of its Menu (a group and what it holds), and Compile has checked each, and that no ID
// is two drawings, so what the app draws is known now. An icon is drawn as a reference to its symbol in the file, by its ID, and the page carries that and not the outline: with the outline
// in every page the pages were twice the size. The library's own icons are "webui-" and a name, which no icon of an app is (Compile refuses nothing for it, but it is not an ID that a set
// gives), so the two cannot be mistaken for one another.
func (r *Renderer) addSprite(add func(logical string, body []byte, mime string, brotli ...[]byte)) {
	num := func(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
	symbol := func(b *strings.Builder, id string, x, y, w, h float64, path string) {
		fmt.Fprintf(b, `<symbol id="%s" viewBox="%s %s %s %s"><path d="%s"/></symbol>`, html.EscapeString(id), num(x), num(y), num(w), num(h), html.EscapeString(path))
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg">`)
	for _, c := range assets.CoreIcons() {
		symbol(&b, c.ID(), 0, 0, c.Width, 512, c.Path)
	}
	symbols := map[string]ir.Symbol{}
	var collect func(items []ir.NavItem)
	collect = func(items []ir.NavItem) {
		for _, it := range items {
			if it.Icon.ID != "" {
				symbols[it.Icon.ID] = it.Icon
			}
			collect(it.Items)
		}
	}
	collect(r.app.Navigation)
	collect(r.app.Menu)
	for _, id := range slices.Sorted(maps.Keys(symbols)) {
		s := symbols[id]
		symbol(&b, id, s.X, s.Y, s.Width, s.Height, s.Path)
	}
	b.WriteString("</svg>")
	add("icons.svg", []byte(b.String()), "image/svg+xml")
}

// readPrefs reads the script that sets the stored theme and sidebar before first paint. It is in the head of every page and not a file the page links: it has to run before
// anything is drawn, so a file is a request that the first paint waits for, and it is 0.7 KB. The page's policy allows it by its hash (ScriptHash), and no other inline script.
// errPrefsScriptTag is a prefs.js that would end the inline script that carries it.
var errPrefsScriptTag = errors.New("prefs.js has a closing script tag in it, which ends an inline script")

func (r *Renderer) readPrefs(read func(string) ([]byte, error)) error {
	body, err := read("min/js/prefs.js")
	if err != nil {
		return err
	}
	if strings.Contains(strings.ToLower(string(body)), "</script") {
		return errPrefsScriptTag
	}
	sum := sha256.Sum256(body)
	r.prefs, r.prefsHash = string(body), "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'"
	return nil
}

// ScriptHash is the hash of the one inline script of a page, as a content security policy names it, such as 'sha256-...'.
func (r *Renderer) ScriptHash() string { return r.prefsHash }
