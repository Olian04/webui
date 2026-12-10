// Package thumbs makes the small picture of an image that a form shows beside the file it holds, and keeps the pictures it has made.
//
// A picture is derived state: it is made from a file the app holds and is made again whenever it is missing, so the cache is a bound on
// memory and not a store. It reads PNG, JPEG and GIF with the standard library and nothing else (no WebP, which it does not decode).
package thumbs

import (
	"bytes"
	"container/list"
	"context"
	"errors"
	"image"
	_ "image/gif" // registered for image.Decode
	_ "image/jpeg"
	"image/png"
	"io"
	"sync"

	"github.com/Olian04/webui/internal/favicon"
)

const (
	// Size is the side of the square that a picture fits in: twice what it is shown at, for a screen of a high density.
	Size = 64

	// maxPixels is the most pixels an image may have to be scaled: it is read whole into memory, as four bytes a pixel, and scaled from a
	// copy of that, so a small file that is a very large picture (which a PNG can be) is not one to open.
	maxPixels = 25_000_000

	// maxBytes is the most of a file that is read to scale it.
	maxBytes = 32 << 20

	// cacheBytes is what the cache holds at most: the pictures, and a few dozen bytes for each file that has none.
	cacheBytes = 16 << 20

	// noneCost is what the fact that a file has no picture is counted as.
	noneCost = 64
)

// errNone is why no picture could be made of a file: it is no image that is read, or a picture that is too large, or it is damaged.
var errNone = errors.New("thumbs: no picture can be made of this file")

// Make is the picture of the image that r holds, scaled down to fit inside Size pixels, as a PNG, with its own proportions and never
// enlarged. It finds the format by the first bytes, and fails for a file that is no PNG, JPEG or GIF, for one of more than 25 million
// pixels, and for one that is damaged.
func Make(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxBytes {
		return nil, errNone
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxPixels {
		return nil, errNone
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errNone
	}
	var out bytes.Buffer
	if err := png.Encode(&out, favicon.Fit(img, Size)); err != nil {
		return nil, errNone
	}
	return out.Bytes(), nil
}

// Cache is the pictures that were made, by a key that says which file each is of, bounded by the bytes they take: the one used least
// recently goes when it is full. It is safe for use by many requests.
type Cache struct {
	mu      sync.Mutex
	entries map[string]*list.Element
	order   *list.List // front is the most recently used
	bytes   int
	limit   int
}

type entry struct {
	key string
	png []byte // nil for a file that has no picture, which is remembered so that it is not tried again
}

func (e *entry) cost() int { return max(len(e.png), noneCost) + len(e.key) }

// New is an empty cache of the size that the library keeps.
func New() *Cache { return newCache(cacheBytes) }

func newCache(limit int) *Cache {
	return &Cache{entries: map[string]*list.Element{}, order: list.New(), limit: limit}
}

// Picture is the picture of the file that key names, nil when it has none. It is what the cache holds, or else it opens the file, makes the
// picture and keeps it, or keeps the fact that there is none: a file that cannot be opened is not kept, so that it is tried again.
func (c *Cache) Picture(ctx context.Context, key string, open func(context.Context) (io.ReadCloser, error)) []byte {
	if png, known := c.get(key); known {
		return png
	}
	if open == nil {
		return nil
	}
	rc, err := open(ctx)
	if err != nil || rc == nil {
		return nil
	}
	defer func() { _ = rc.Close() }()
	png, err := Make(rc)
	if err != nil {
		png = nil
	}
	c.put(key, png)
	return png
}

func (c *Cache) get(key string) (png []byte, known bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*entry).png, true
}

func (c *Cache) put(key string, png []byte) {
	e := &entry{key: key, png: png}
	if e.cost() > c.limit {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.entries[key]; ok {
		c.bytes -= el.Value.(*entry).cost()
		el.Value = e
		c.order.MoveToFront(el)
	} else {
		c.entries[key] = c.order.PushFront(e)
	}
	c.bytes += e.cost()
	for c.bytes > c.limit {
		last := c.order.Back()
		old := last.Value.(*entry)
		c.order.Remove(last)
		delete(c.entries, old.key)
		c.bytes -= old.cost()
	}
}
