package webui_test

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// fileData is what the page tells the script of a file chooser, as the input carries it.
type fileData struct {
	Max         int64
	MaxMessage  string
	Accept      []string
	KindMessage string
	Image       bool
}

// dataOf reads what the page's file input tells the script: its plain attributes, and the accept attribute that is its kinds.
func dataOf(t *testing.T, body string) fileData {
	t.Helper()

	var input []page.El
	for _, e := range page.Parse(t, body).ByAttr("type", "file") {
		if e.Has("data-file") {
			input = append(input, e)
		}
	}
	chooser := page.One(t, "the file input that carries data-file", input)
	d := fileData{MaxMessage: chooser.Attr("data-max-message"), KindMessage: chooser.Attr("data-kind-message"), Image: chooser.Has("data-image")}
	size, err := strconv.ParseInt(chooser.Attr("data-max-size"), 10, 64)
	assert.NoError(t, err)
	d.Max = size
	if accept := chooser.Attr("accept"); accept != "" {
		d.Accept = strings.Split(accept, ",")
	}
	return d
}

// A page links the script for a file chooser only when it has one that can be used: not a page of a form with no file, nor one whose form
// is only read.
func TestAPageLinksTheFileScriptOnlyWhenItHasAFileToChoose(t *testing.T) {
	t.Parallel()

	s := newFileShop(plainFile(webui.FilePNG))
	js := assetURL(t, s.h, "file.js")
	assert.True(t, regexp.MustCompile(`/_webui/file\.[0-9a-f]{8}\.js$`).MatchString(js)) // by the hash of what it holds
	assert.Equal(t, serve(s.h, http.MethodGet, js).Code, http.StatusOK)
	assert.Contains(t, serve(s.h, http.MethodGet, "/admin/f").Body.String(), `<script src="`+js+`" defer></script>`)

	// A form with no file: no script.
	plain := newShop()
	assert.False(t, strings.Contains(serve(plain.h, http.MethodGet, "/admin/device/dev1").Body.String(), "file."))

	// A form that is only read has no chooser, and no script for one.
	h := webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/f", View: webui.Form[attachment]{
		Load: func(context.Context) (attachment, webui.Loaded) {
			return attachment{Held: &webui.FileInfo{Name: "a.pdf"}}, webui.Ready()
		},
		Fields: []webui.Accessor[attachment]{webui.File[attachment]{
			Label: "Attachment", Load: func(a attachment) *webui.FileInfo { return a.Held },
			Store: func(*attachment, *webui.FileHandle[struct{}]) {},
		}},
	}}}}.MustCompile("/admin")
	body := serve(h, http.MethodGet, "/admin/f").Body.String()
	assert.Equal(t, len(page.Parse(t, body).ByAttr("data-file", "")), 0)
	assert.False(t, strings.Contains(body, "/_webui/file."))
}

// The page tells the script what the field takes, in the words the server says beneath it, and the script says them early.
func TestTheFileChooserTellsTheScriptWhatTheFieldTakesInTheServersWords(t *testing.T) {
	t.Parallel()

	s := newFileShop(func(s *fileShop) webui.File[attachment] {
		f := plainFile(webui.FilePNG, webui.FileJPEG)(s)
		f.MaxSize = 2 << 20
		return f
	})
	d := dataOf(t, serve(s.h, http.MethodGet, "/admin/f").Body.String())
	assert.Equal(t, d.Max, int64(2<<20))
	assert.Equal(t, d.MaxMessage, "Must be at most 2 MiB.")
	assert.DeepEqual(t, d.Accept, []string{"image/png", ".png", "image/jpeg", ".jpg", ".jpeg"})
	assert.Equal(t, d.KindMessage, "Choose a PNG or JPEG file.")
	assert.True(t, d.Image)

	// The words are the ones that the server answers with, for the same file.
	assert.Contains(t, multipartPost(s.h, "/admin/f", nil, part{"f1", "a.png", strings.Repeat("x", 2<<20+100)}).Body.String(), d.MaxMessage)
	assert.Contains(t, multipartPost(s.h, "/admin/f", nil, part{"f1", "a.png", "words"}).Body.String(), d.KindMessage)

	// A field that takes no pictures has none shown; one that takes any file has an image shown if the file is one.
	pdf := newFileShop(plainFile(webui.FilePDF))
	assert.False(t, dataOf(t, serve(pdf.h, http.MethodGet, "/admin/f").Body.String()).Image)
	anything := newFileShop(plainFile())
	d = dataOf(t, serve(anything.h, http.MethodGet, "/admin/f").Body.String())
	assert.True(t, d.Image)
	assert.Equal(t, d.KindMessage, "")
	assert.Equal(t, len(d.Accept), 0)
}

// A picture is read as a data: address, which the policy allows, and not made into a blob: one, which it does not.
func TestAPageWithAFileFieldAllowsDataImagesInItsPolicyAndNotBlobs(t *testing.T) {
	t.Parallel()

	s := newFileShop(plainFile())
	csp := serve(s.h, http.MethodGet, "/admin/f").Header().Get("Content-Security-Policy")
	assert.Contains(t, csp, "img-src 'self' data:")
	assert.False(t, strings.Contains(csp, "blob:"))
}
