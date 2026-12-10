package webui_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// picture is a PNG of w by h, which is a real image: the library reads it to make the small one.
func picture(t *testing.T, w, h int) []byte {
	t.Helper()

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 47, 158, 143, 255
	}
	var buf bytes.Buffer
	assert.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

// heldFile is a stored file that is read from data, and says how often it was opened.
type heldFile struct {
	opens atomic.Int64
	info  webui.FileInfo
}

func newHeld(name, url, version string, data []byte) *heldFile {
	h := &heldFile{}
	h.info = webui.FileInfo{Name: name, URL: url, Version: version, Open: func(context.Context) (io.ReadCloser, error) {
		h.opens.Add(1)
		return io.NopCloser(bytes.NewReader(data)), nil
	}}
	return h
}

// thumbOf is the address that the page draws for the small picture of the stored file, "" for none.
func thumbOf(t *testing.T, p *page.Page) string {
	t.Helper()

	imgs := p.ByAttr("class", "file-thumb")
	if len(imgs) == 0 {
		return ""
	}
	return page.One(t, "the picture", imgs).Attr("src")
}

func TestAStoredImageIsDrawnWithAPictureTheLibraryMadeAndOpensTheFileOnce(t *testing.T) {
	t.Parallel()

	held := newHeld("photo.png", "/files/photo", "v1", picture(t, 2000, 1000))
	s := newFileShop(plainFile(webui.FileImage))
	s.held = &held.info
	src := ""
	for range 3 { // each draw of the form, and the picture is made by the first
		src = thumbOf(t, pageOf(t, s.h, "/admin/f"))
		assert.Contains(t, src, "/admin/f?")
	}
	assert.Equal(t, held.opens.Load(), int64(1))

	rec := serve(s.h, http.MethodGet, src)
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Equal(t, rec.Header().Get("Content-Type"), "image/png")
	assert.Equal(t, rec.Header().Get("X-Content-Type-Options"), "nosniff")
	assert.Equal(t, rec.Header().Get("Cache-Control"), "private, max-age=31536000, immutable")
	cfg, err := png.DecodeConfig(bytes.NewReader(rec.Body.Bytes()))
	assert.NoError(t, err)
	assert.Equal(t, [2]int{cfg.Width, cfg.Height}, [2]int{64, 32})
	assert.True(t, rec.Body.Len() < 1000) // and not the image
	assert.Equal(t, held.opens.Load(), int64(1))

	// It links to the file at full size, which is the stored file's address and is fetched only when the dialog opens.
	p := pageOf(t, s.h, "/admin/f")
	open := page.One(t, "the button that opens the preview", p.ByRole("button", "Preview photo.png"))
	dialog := page.One(t, "the preview", p.ByRole("dialog", "Preview of photo.png"))
	assert.Equal(t, open.Attr("command"), "show-modal")
	assert.Equal(t, open.Attr("commandfor"), dialog.Attr("id"))
	full := page.One(t, "the full image", dialog.ByAttr("src", "/files/photo"))
	assert.Equal(t, full.Attr("loading"), "lazy")
}

func TestAStoredImageWithNoAddressHasItsPictureAndNoDialog(t *testing.T) {
	t.Parallel()

	held := newHeld("photo.png", "", "v1", picture(t, 100, 100))
	s := newFileShop(plainFile(webui.FileImage))
	s.held = &held.info
	p := pageOf(t, s.h, "/admin/f")
	assert.True(t, thumbOf(t, p) != "")
	assert.Equal(t, len(p.ByRole("button", "Preview photo.png"))+len(p.ByRole("dialog", "Preview of photo.png")), 0)
}

// A file that is no image, a picture that is too large and a damaged one have no picture: the name stands alone, and the file is not opened again to find out.
func TestAFileThatHasNoPictureIsShownAsItsNameAndIsNotOpenedAgain(t *testing.T) {
	t.Parallel()

	for name, data := range map[string][]byte{
		"a pdf":     pdfBytes,
		"damaged":   picture(t, 50, 50)[:40],
		"too large": picture(t, 5100, 5100),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			held := newHeld("a.png", "/files/a", "v1", data)
			s := newFileShop(plainFile())
			s.held = &held.info
			for range 3 {
				p := pageOf(t, s.h, "/admin/f")
				assert.Equal(t, thumbOf(t, p), "")
				assert.Equal(t, len(p.ByRole("button", "Preview a.png")), 0)
				assert.Equal(t, len(p.ByAttr("src", "/files/a")), 0) // the file itself is never shown shrunk
			}
			assert.Equal(t, held.opens.Load(), int64(1))
		})
	}
}

// A file with no Open has no picture, as one that had no thumbnail had none.
func TestAStoredFileWithNoOpenHasNoPicture(t *testing.T) {
	t.Parallel()

	s := newFileShop(plainFile(webui.FileImage))
	s.held = &webui.FileInfo{Name: "a.png", URL: "/files/a", Version: "v1"}
	assert.Equal(t, thumbOf(t, pageOf(t, s.h, "/admin/f")), "")
}

// The picture is kept under the Version, so a file that has an Open and no Version is not shown as a picture, and the app is told why, once. So is a
// file in a field that takes no image, which is not opened.
func TestAFileWithNoVersionOrInAFieldThatTakesNoImageHasNoPictureAndTheAppIsToldOnce(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		kinds   []webui.FileKind
		version string
		why     string
	}{
		"no version":  {[]webui.FileKind{webui.FileImage}, "", "no Version"},
		"a pdf field": {[]webui.FileKind{webui.FilePDF}, "v1", "takes no image"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			held := newHeld("a.png", "/files/a", c.version, picture(t, 10, 10))
			var log bytes.Buffer
			s := newLoggedFileShop(slog.New(slog.NewTextHandler(&log, nil)), plainFile(c.kinds...))
			s.held = &held.info
			for range 3 {
				assert.Equal(t, thumbOf(t, pageOf(t, s.h, "/admin/f")), "")
			}
			assert.Equal(t, held.opens.Load(), int64(0))
			assert.Equal(t, strings.Count(log.String(), "not shown as a picture"), 1)
			assert.Contains(t, log.String(), c.why)
		})
	}
}

// The address is the page's own, so the page's Guard runs: a visitor that it refuses is told so and not sent the picture.
func TestThePicturesAddressIsBehindThePagesGuard(t *testing.T) {
	t.Parallel()

	var denied atomic.Bool
	held := newHeld("a.png", "/files/a", "v1", picture(t, 100, 100))
	s := newFileShop(plainFile(webui.FileImage), func(p *webui.Page[webui.NoArgs]) {
		p.Guard = func(context.Context, webui.NoArgs) error {
			if denied.Load() {
				return errors.New("no")
			}
			return nil
		}
	})
	s.held = &held.info
	src := thumbOf(t, pageOf(t, s.h, "/admin/f"))
	assert.Equal(t, serve(s.h, http.MethodGet, src).Code, http.StatusOK)
	denied.Store(true)
	rec := serve(s.h, http.MethodGet, src)
	assert.True(t, rec.Code != http.StatusOK)
	assert.False(t, strings.Contains(rec.Header().Get("Content-Type"), "image/png"))
}

// A picture is of the file that the address names: once the field holds another, by its Version, the old address is not the new file's.
func TestAPicturesAddressNamesTheFileByItsVersion(t *testing.T) {
	t.Parallel()

	first := newHeld("a.png", "/files/a", "v1", picture(t, 100, 50))
	second := newHeld("b.png", "/files/b", "v2", picture(t, 50, 100))
	s := newFileShop(plainFile(webui.FileImage))
	s.held = &first.info
	old := thumbOf(t, pageOf(t, s.h, "/admin/f"))
	s.held = &second.info
	now := thumbOf(t, pageOf(t, s.h, "/admin/f"))
	assert.True(t, old != now)
	assert.Equal(t, serve(s.h, http.MethodGet, old).Code, http.StatusNotFound)
	rec := serve(s.h, http.MethodGet, now)
	assert.Equal(t, rec.Code, http.StatusOK)
	cfg, err := png.DecodeConfig(bytes.NewReader(rec.Body.Bytes()))
	assert.NoError(t, err)
	assert.Equal(t, [2]int{cfg.Width, cfg.Height}, [2]int{32, 64})

	// An address for a field the page does not have, or a Version that is not held, is no picture.
	assert.Equal(t, serve(s.h, http.MethodGet, strings.Replace(now, "v2", "v3", 1)).Code, http.StatusNotFound)

	// A Version that another page has is not this page's: the picture is kept per page, view and field.
	assert.Equal(t, serve(s.h, http.MethodGet, "/admin/f?p.0.thumb.nothing=v2").Code, http.StatusOK) // the page, which ignores a parameter for a field it has not
}
