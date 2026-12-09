package webui

import (
	"fmt"
	"strings"
)

// CompileError is one problem in a declaration. Go cannot recover the file and line
// of a struct literal at run time, so a problem is located by the page's path and
// its argument type, and both always appear in Error.
//
// [App.Compile] reports every problem it finds at once, as an error that wraps one
// CompileError for each: [errors.As] finds the first, and the error's
// Unwrap() []error lists them all.
type CompileError struct {
	// Page is the path of the page the problem is on, or empty for a problem with
	// the app itself.
	Page string

	// Args is the name of the page's argument type.
	Args string

	// Detail says what is wrong.
	Detail string

	// Fix says what to do about it.
	Fix string

	// Kind is what sort of problem it is: one of [ErrMissing], [ErrNil], [ErrDuplicate],
	// [ErrOutOfRange], [ErrInvalid], [ErrConflict], [ErrMisplaced], [ErrUnknown] or
	// [ErrUnavailable]. Match it with [errors.Is] on the error from [App.Compile].
	Kind error

	// cause is the error that made the problem, where there is one: an ID that is
	// not valid, an origin that is not an origin.
	cause error
}

// Unwrap is the kind and the cause, so [errors.Is] finds either.
func (e CompileError) Unwrap() []error {
	var errs []error
	if e.Kind != nil {
		errs = append(errs, e.Kind)
	}
	if e.cause != nil {
		errs = append(errs, e.cause)
	}
	return errs
}

// where is the coordinates of the problem: the page's path and argument type.
func (e CompileError) where() string {
	var b strings.Builder
	if e.Page == "" {
		b.WriteString("app")
	} else {
		fmt.Fprintf(&b, "page %q", e.Page)
	}
	if e.Args != "" {
		fmt.Fprintf(&b, " (%s)", e.Args)
	}
	return b.String()
}

// Error is the problem and where it is, then its fix on a line of its own.
func (e CompileError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s", e.where(), e.Detail)
	if e.Fix != "" {
		fmt.Fprintf(&b, "\n  Fix: %s", e.Fix)
	}
	return b.String()
}
