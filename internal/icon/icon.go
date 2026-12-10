// Package icon is the drawing of an icon, which an [webui.Icon] gives. It is an internal package so that no program outside this module can name the type that
// Icon's method returns, and so no program outside it can implement Icon: the icons are the library's own (pkg/icon/fontawesome), and its own tests'.
package icon

import (
	"fmt"
	"math"
	"regexp"
)

// Symbol is an icon's drawing: the name that the app's file of icons refers to it by, the box it is drawn in, and its outline.
type Symbol struct {
	// ID is the icon's name among all the icons that an app names, in lower-case letters, digits and hyphens: "fa-house". A set puts its own prefix in front, so that two sets
	// can both have a "house". Two icons with the same ID must be the same drawing.
	ID string

	// ViewBox is the coordinate system that SVGPath is written in. It is scaled to fit the box that the entry gives its icon, whatever its size is here.
	ViewBox ViewBox

	// SVGPath is the outline, as SVG path data: "M10 10 L90 10 L50 90 Z".
	SVGPath string
}

// ViewBox is the box that a path is drawn in, in the path's own units: where its corner is and how wide and high it is.
type ViewBox struct{ X, Y, Width, Height float64 }

var (
	id       = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	pathData = regexp.MustCompile(`^[MmLlHhVvCcSsQqTtAaZz0-9eE+\-., \t\r\n]+$`)
)

// Check is what is wrong with an icon's drawing, or empty.
func Check(s Symbol) string {
	switch {
	case !id.MatchString(s.ID):
		return fmt.Sprintf("has the ID %q, which is not a name in lower-case letters, digits and hyphens", s.ID)
	case !finite(s.ViewBox.X) || !finite(s.ViewBox.Y) || !finite(s.ViewBox.Width) || !finite(s.ViewBox.Height) || s.ViewBox.Width <= 0 || s.ViewBox.Height <= 0:
		return "has a ViewBox with a size that is not above zero, or a number that is not finite"
	case s.SVGPath == "" || !pathData.MatchString(s.SVGPath):
		return "has an SVGPath that is empty or is not SVG path data (the letters of its commands, numbers, signs, dots, spaces and commas)"
	}
	return ""
}

func finite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }
