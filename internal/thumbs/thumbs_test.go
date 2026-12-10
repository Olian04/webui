package thumbs

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math/rand/v2"
	"strconv"
	"testing"

	"github.com/Olian04/webui/test/util/assert"
)

func solidImage(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 200, 60, 20, 255
	}
	return img
}

func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	assert.NoError(t, png.Encode(&b, img))
	return b.Bytes()
}

func sizeOf(t *testing.T, data []byte) image.Point {
	t.Helper()
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	assert.NoError(t, err) // the picture is a PNG, whatever the image was
	return image.Point{X: cfg.Width, Y: cfg.Height}
}

func TestAPictureKeepsTheProportionsAndTheLongestSideIsTheSize(t *testing.T) {
	t.Parallel()

	var j, g bytes.Buffer
	assert.NoError(t, jpeg.Encode(&j, solidImage(300, 600), nil))
	assert.NoError(t, gif.Encode(&g, image.NewPaletted(image.Rect(0, 0, 90, 30), color.Palette{color.Black, color.White}), nil))
	for _, c := range map[string]struct {
		file []byte
		want image.Point
	}{
		"a wide png":  {pngOf(t, solidImage(400, 200)), image.Point{X: 64, Y: 32}},
		"a tall jpeg": {j.Bytes(), image.Point{X: 32, Y: 64}},
		"a gif":       {g.Bytes(), image.Point{X: 64, Y: 21}},
	} {
		got, err := Make(bytes.NewReader(c.file)) // the format is found by the first bytes: no kind is needed
		assert.NoError(t, err)
		assert.Equal(t, sizeOf(t, got), c.want)
	}
}

// A picture that is already small is not enlarged, and the picture is much smaller than a large image.
func TestAPictureNeverEnlargesAndIsMuchSmallerThanTheImage(t *testing.T) {
	t.Parallel()

	got, err := Make(bytes.NewReader(pngOf(t, solidImage(20, 10))))
	assert.NoError(t, err)
	assert.Equal(t, sizeOf(t, got), image.Point{X: 20, Y: 10})

	// Noise does not compress, so the large image is large as a file too.
	noise := image.NewNRGBA(image.Rect(0, 0, 1500, 1000))
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // G404: a fixed seed, for a test that is the same each time; it is noise to resist compression and not a secret.
	for i := range noise.Pix {
		noise.Pix[i] = byte(rng.Uint32() & 0xff)
	}
	big := pngOf(t, noise)
	got, err = Make(bytes.NewReader(big))
	assert.NoError(t, err)
	assert.True(t, len(got) < len(big)/100)
	assert.Equal(t, sizeOf(t, got), image.Point{X: 64, Y: 43})
}

func TestAPictureIsNotMadeOfWhatIsNoImageItReads(t *testing.T) {
	t.Parallel()

	p := pngOf(t, solidImage(10, 10))
	for name, data := range map[string][]byte{
		"no data": nil,
		"a pdf":   []byte("%PDF-1.7\n1 0 obj\n"),
		"text":    []byte("hello"),
		"a webp":  append([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), make([]byte, 32)...),
		"damaged": p[:30],
	} {
		_, err := Make(bytes.NewReader(data))
		if err == nil {
			t.Errorf("%s: a picture was made", name)
		}
	}
}

// A small file can be a very large picture, which is read whole into memory to be scaled: it is refused by its size before it is decoded.
func TestAPictureIsNotMadeOfAnImageOfMoreThan25MillionPixels(t *testing.T) {
	t.Parallel()

	big := pngOf(t, image.NewGray(image.Rect(0, 0, 5100, 5100))) // 26 million pixels, and a file of a few kilobytes
	assert.True(t, len(big) < 200_000)
	_, err := Make(bytes.NewReader(big))
	assert.True(t, errors.Is(err, errNone))

	got, err := Make(bytes.NewReader(pngOf(t, image.NewGray(image.Rect(0, 0, 4000, 4000))))) // 4k, and more, is fine
	assert.NoError(t, err)
	assert.Equal(t, sizeOf(t, got), image.Point{X: 64, Y: 64})
}

// counting is an open that says how often it was called.
type counting struct {
	data  []byte
	opens int
	err   error
}

func (c *counting) open(context.Context) (io.ReadCloser, error) {
	c.opens++
	if c.err != nil {
		return nil, c.err
	}
	return io.NopCloser(bytes.NewReader(c.data)), nil
}

func TestAFileIsOpenedOnceWhateverItHoldsAndTheAnswerIsKept(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := New()
	img := &counting{data: pngOf(t, solidImage(200, 100))}
	for range 3 {
		assert.Equal(t, sizeOf(t, c.Picture(ctx, "image", img.open)), pt(64, 32))
	}
	assert.Equal(t, img.opens, 1)

	// A file that is no image, one that is too large a picture and one that is damaged have no picture, and are not tried again.
	for name, data := range map[string][]byte{
		"pdf":     []byte("%PDF-1.7"),
		"damaged": pngOf(t, solidImage(50, 50))[:40],
		"large":   pngOf(t, imageGray(5100)),
	} {
		f := &counting{data: data}
		for range 3 {
			assert.Nil(t, c.Picture(ctx, name, f.open))
		}
		assert.Equal(t, f.opens, 1)
	}
}

// A file that cannot be opened is not remembered as one that has no picture: the next draw asks again.
func TestAFileThatCannotBeOpenedIsTriedAgain(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	c := New()
	f := &counting{err: errors.New("gone")}
	assert.Nil(t, c.Picture(ctx, "k", f.open))
	assert.Nil(t, c.Picture(ctx, "k", f.open))
	assert.Equal(t, f.opens, 2)
	assert.Nil(t, c.Picture(ctx, "k", nil)) // no Open is no picture
}

func TestThePicturesTheCacheKeepsAreBoundedByTheirBytesAndWhatWentIsMadeAgain(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	file := &counting{data: pngOf(t, solidImage(64, 64))}
	one := len(mustMake(t, file.data))
	c := newCache(one*3 + 100) // room for three pictures and a little over
	for i := range 20 {
		assert.NotNil(t, c.Picture(ctx, strconv.Itoa(i), file.open))
		assert.True(t, c.bytes <= c.limit)
	}
	assert.True(t, len(c.entries) <= 3)

	// The most recently used stay: key 19 is there, key 0 went and is made again, from the file.
	before := file.opens
	assert.NotNil(t, c.Picture(ctx, "19", file.open))
	assert.Equal(t, file.opens, before)
	assert.NotNil(t, c.Picture(ctx, "0", file.open))
	assert.Equal(t, file.opens, before+1)

	// What is touched is kept: a used key outlasts those that were not.
	c = newCache(one*3 + 100)
	for _, k := range []string{"a", "b", "c"} {
		c.Picture(ctx, k, file.open)
	}
	c.Picture(ctx, "a", file.open) // used again, so "b" is the least recently
	c.Picture(ctx, "d", file.open)
	_, hasA := c.get("a")
	_, hasB := c.get("b")
	assert.True(t, hasA)
	assert.False(t, hasB)

	// A picture larger than the whole cache is made and not kept, and holds nothing else out.
	tiny := newCache(10)
	assert.NotNil(t, tiny.Picture(ctx, "k", file.open))
	assert.Equal(t, len(tiny.entries), 0)
}

func TestManyFilesWithNoPictureAreBoundedToo(t *testing.T) {
	t.Parallel()

	c := newCache(10_000)
	nothing := &counting{data: []byte("x")}
	for i := range 1000 {
		c.Picture(context.Background(), "none"+strconv.Itoa(i), nothing.open)
		assert.True(t, c.bytes <= c.limit)
	}
	assert.True(t, len(c.entries) < 1000)
}

func pt(x, y int) image.Point { return image.Point{X: x, Y: y} }

func imageGray(side int) image.Image { return image.NewGray(image.Rect(0, 0, side, side)) }

func mustMake(t *testing.T, data []byte) []byte {
	t.Helper()
	got, err := Make(bytes.NewReader(data))
	assert.NoError(t, err)
	return got
}
