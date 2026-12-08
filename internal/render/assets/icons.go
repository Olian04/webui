package assets

import "slices"

// CoreIcon is the drawing of one of the icons that the library draws itself: what the design uses (the chevrons, the alert, the search, the theme switch...) and what the
// Markdown renderer puts in (the copy button). Every app's file of icons has them, whatever the app names, and an entry of the app's draws from the same file. The names are in
// icons_core.txt and the drawings are generated from Font Awesome Free's SVGs by tools/fontawesome (coreicons_gen.go): every one is drawn in a box that starts at 0,0 and is 512
// high, so a width and the outline are all that is kept.
type CoreIcon struct {
	Name  string  // Font Awesome's, without the "fa-": "chevron-down"
	Width float64 // the box is 0 0 Width 512
	Path  string  // the outline, as SVG path data
}

// ID is what the file of icons calls it, which no icon that an app names has: "webui-chevron-down".
func (c CoreIcon) ID() string { return "webui-" + c.Name }

// CoreIcons is every icon that the library draws itself, in order of name.
func CoreIcons() []CoreIcon { return slices.Clone(coreIcons) }

// CoreIconNamed is the icon of a name, or false for a name that the library does not draw.
func CoreIconNamed(name string) (CoreIcon, bool) {
	for _, c := range coreIcons {
		if c.Name == name {
			return c, true
		}
	}
	return CoreIcon{}, false
}
