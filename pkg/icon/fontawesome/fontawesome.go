// Package fontawesome has the Font Awesome Free solid icons, each a value that an entry of the navigation takes as its Icon:
//
//	webui.NavPage{Page: Devices, Label: "Devices", Icon: fontawesome.Display}
//
// There is a value for each icon, by its Font Awesome name in Go style: "arrow-up-right-from-square" is [ArrowUpRightFromSquare]. An icon that Font Awesome does not have is not a
// name in this package, so a program that asks for one does not compile. A program that names none of them does not carry any: only what it names is in the file of icons that its app
// serves, and a value that a program never refers to is not linked into it.
//
// An icon whose name an app reads from its configuration is found by [ByName], which takes the Font Awesome name:
//
//	icon, ok := fontawesome.ByName(link.Icon) // "cloud"
//	if !ok {
//		icon = fontawesome.ArrowUpRightFromSquare
//	}
//
// A name that is not one is not found, and what to use then is the app's to say. Calling ByName has a cost that naming a value has not: a program that calls it carries every icon, about
// 1.4 MB, since a name that is read at run time can be any of them. A program that never calls it does not (the linker drops it, and what only it refers to), so having it here costs the others
// nothing. An app whose configuration may name only a few icons does better with a map of its own from the names it allows to the values, which costs no more than the icons in it. A name is found
// when there is a value for it, which is when Font Awesome ships an icon under that name: it ships some of its aliases as icons of their own ("xmark" and the older "times" are both), and a name
// that it gives only as an alias, with no icon of its own, is not found.
//
// To pick one by looking, open docs/icons.html in the repository: every icon with its Go name, a search, and a click that copies the name.
//
// Font Awesome Free is by Fonticons, Inc. The icons are licensed CC BY 4.0, see LICENSE.txt, which is Font Awesome's own and has to go with them. The values are generated from the
// package @fortawesome/fontawesome-free by tools/fontawesome: do not edit them.
package fontawesome

import (
	"github.com/Olian04/webui/internal/icon"
	"github.com/Olian04/webui/pkg/webui"
)

// SVG is one Font Awesome Free solid icon. Every one is drawn as a single outline in a box that starts at 0,0 and is 512 high, so a width and the outline are all that it holds.
type SVG struct {
	id    string
	width float64
	path  string
}

// Symbol is the icon's drawing, for the file of icons that the app serves.
func (s SVG) Symbol() icon.Symbol {
	return icon.Symbol{ID: s.id, ViewBox: icon.ViewBox{Width: s.width, Height: 512}, SVGPath: s.path}
}

// ASSERT: SVG is an icon
var _ webui.Icon = SVG{}
