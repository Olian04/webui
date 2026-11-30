package assets

import (
	"testing"

	"github.com/Olian04/webui/internal/sfnt"
)

// icons_core.txt names each icon the library draws with the code point it is at in the font, which is copied from Font Awesome's download by hand. They must say the same: a
// code point that the font has no glyph at is a blank where an icon was meant.
func TestEveryCoreIconIsAGlyphOfTheFont(t *testing.T) {
	t.Parallel()

	font, err := sfnt.ParseSFNT(iconFontSource, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(CoreIcons()) < 10 {
		t.Fatalf("the core list has %d icons", len(CoreIcons()))
	}
	for _, name := range CoreIcons() {
		code, ok := IconCode(name)
		if !ok {
			t.Fatalf("%q is in icons_core.txt and has no code point", name)
		}
		if font.GlyphIndex(code) == 0 {
			t.Errorf("%q is at U+%04X, where the font has no glyph", name, code)
		}
	}
}

func TestAnIconFontOfANameThatIsNotACoreIconIsAnError(t *testing.T) {
	t.Parallel()

	if _, err := IconFont([]string{"house", "no-such-icon"}); err == nil {
		t.Fatal("no error for a name that is not an icon of the font")
	}
	if _, err := IconFont(CoreIcons()); err != nil {
		t.Fatal(err)
	}
	if _, ok := IconCode("house chimney"); ok {
		t.Fatal("IconCode takes a name that is not one")
	}
}
