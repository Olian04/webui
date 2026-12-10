package webui

import (
	"github.com/Olian04/webui/internal/icon"
	"github.com/Olian04/webui/internal/ir"
)

// Icon is a picture beside a label, such as the one at the start of a [NavPage]. The icons are the library's own: a package of values that implement it, the Font Awesome icons
// being github.com/Olian04/webui/pkg/icon/fontawesome, where each is a value, so that an icon the set does not have is a compile error in the program and not a blank at run time:
//
//	webui.NavPage{Page: Devices, Label: "Devices", Icon: fontawesome.Display}
//
// An icon says what it is drawn from, as data, and the app draws it: it serves one file with every icon that its entries name, and each entry refers to its own in it, so that
// a page carries a few bytes for an icon and not its outline. Icon is sealed: its method returns a type that only this module can name, so a program cannot implement it, and what
// an icon gives is the library's to keep right. A program's own picture, such as its logo, is a [Brand]'s Logo.
//
// A nil Icon is no icon: the entry has the place of one, so that the labels line up.
type Icon interface {
	// Symbol is the drawing that the app's icon file has for this icon.
	Symbol() icon.Symbol
}

// lowerIcon is an icon as the IR holds it: nothing for none.
func lowerIcon(i Icon) ir.Symbol {
	if i == nil {
		return ir.Symbol{}
	}
	s := i.Symbol()
	return ir.Symbol{ID: s.ID, X: s.ViewBox.X, Y: s.ViewBox.Y, Width: s.ViewBox.Width, Height: s.ViewBox.Height, Path: s.SVGPath}
}
