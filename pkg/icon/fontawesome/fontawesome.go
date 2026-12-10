// Package fontawesome has the Font Awesome Free solid icons, each a value that an entry of the navigation takes as its Icon:
//
//	webui.NavPage{Page: Devices, Label: "Devices", Icon: fontawesome.Display}
//
// There is a value for each icon, by its Font Awesome name in Go style: "arrow-up-right-from-square" is [ArrowUpRightFromSquare]. An icon that Font Awesome does not have is not a
// name in this package, so a program that asks for one does not compile. A program that names none of them does not carry any: only what it names is in the file of icons that its app
// serves, and a value that a program never refers to is not linked into it.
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
