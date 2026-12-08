package webui

import (
	"fmt"
	"math"
	"regexp"

	"github.com/Olian04/webui/internal/ir"
)

// Icon is a picture beside a label, such as the one at the start of a [NavPage]. A set of icons is a package of values that implement it: the Font Awesome icons are
// github.com/Olian04/webui/pkg/icon/fontawesome, where each is a value, so that an icon the set does not have is a compile error in the program and not a blank at run time:
//
//	webui.NavPage{Page: Devices, Label: "Devices", Icon: fontawesome.Display}
//
// An icon says what it is drawn from, as data, and the app draws it: it serves one file with every icon that its entries name, and each entry refers to its own in it, so that
// a page carries a few bytes for an icon and not its outline. A program may implement Icon for a picture of its own, such as its logo, with a [Symbol] of the outline; what it
// gives is checked when the app is compiled, as anything else an app declares is.
//
// A nil Icon is no icon: the entry has the place of one, so that the labels line up.
type Icon interface {
	// Symbol is the drawing that the app's icon file has for this icon.
	Symbol() Symbol
}

// Symbol is an icon's drawing: the name that the file refers to it by, the box it is drawn in, and its outline.
type Symbol struct {
	// ID is the icon's name among all the icons that an app names, in lower-case letters, digits and hyphens: "fa-house". A set puts its own prefix in front, so that two sets
	// can both have a "house". Two icons with the same ID must be the same drawing.
	ID string

	// ViewBox is the coordinate system that Path is written in. It is scaled to fit the box that the entry gives its icon, whatever its size is here.
	ViewBox ViewBox

	// Path is the outline, as SVG path data: "M10 10 L90 10 L50 90 Z".
	Path string
}

// ViewBox is the box that a path is drawn in, in the path's own units: where its corner is and how wide and high it is.
type ViewBox struct{ X, Y, Width, Height float64 }

var (
	iconID   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	pathData = regexp.MustCompile(`^[MmLlHhVvCcSsQqTtAaZz0-9eE+\-., \t\r\n]+$`)
)

// checkSymbol is what is wrong with an icon's drawing, or empty.
func checkSymbol(s Symbol) string {
	switch {
	case !iconID.MatchString(s.ID):
		return fmt.Sprintf("has the ID %q, which is not a name in lower-case letters, digits and hyphens", s.ID)
	case !finite(s.ViewBox.X) || !finite(s.ViewBox.Y) || !finite(s.ViewBox.Width) || !finite(s.ViewBox.Height) || s.ViewBox.Width <= 0 || s.ViewBox.Height <= 0:
		return "has a ViewBox with a size that is not above zero, or a number that is not finite"
	case s.Path == "" || !pathData.MatchString(s.Path):
		return "has a Path that is empty or is not SVG path data (the letters of its commands, numbers, signs, dots, spaces and commas)"
	}
	return ""
}

func finite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }

// lowerIcon is an icon as the IR holds it: nothing for none.
func lowerIcon(i Icon) ir.Symbol {
	if i == nil {
		return ir.Symbol{}
	}
	s := i.Symbol()
	return ir.Symbol{ID: s.ID, X: s.ViewBox.X, Y: s.ViewBox.Y, Width: s.ViewBox.Width, Height: s.ViewBox.Height, Path: s.Path}
}
