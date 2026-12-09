package args

import (
	"errors"
	"fmt"
)

// The ways an argument fails to be read or written. Each error says its own words, with the name of the
// argument in them, and wraps one of these, so a caller can tell the kind with [errors.Is].
var (
	// ErrWrongType is a value that is not of the argument type of its page.
	ErrWrongType = errors.New("not the argument type of the page")

	// ErrNoField is a spec for a field that the argument type does not have.
	ErrNoField = errors.New("no such field")

	// ErrPathEmpty is a path argument that is zero, so the address has nothing to put there.
	ErrPathEmpty = errors.New("a path argument is empty")

	// ErrPathRequired is a path argument that the request did not carry.
	ErrPathRequired = errors.New("a path argument is required")

	// ErrSegmentEmpty is a segment of a path argument that is empty, which would be a doubled slash.
	ErrSegmentEmpty = errors.New("a segment of a path argument is empty")

	// ErrSegmentSlash is a segment of a path argument that holds a slash, which would be read back as two.
	ErrSegmentSlash = errors.New("a segment of a path argument holds a slash")

	// ErrSegmentsEmpty is a value that is read as segments and has an empty one.
	ErrSegmentsEmpty = errors.New("it has an empty segment")

	// ErrListSeparator is an element of a list that holds the separator, which would be read back as two.
	ErrListSeparator = errors.New("an element of a list holds the list separator")

	// ErrOverflow is a number that the field cannot hold.
	ErrOverflow = errors.New("the number overflows the field")
)

// argError says its own words and is one of the kinds above.
type argError struct {
	kind error
	text string
}

func (e *argError) Error() string { return e.text }
func (e *argError) Unwrap() error { return e.kind }

// failure is an error of a kind, in words that name what failed.
func failure(kind error, format string, a ...any) error {
	return &argError{kind: kind, text: fmt.Sprintf(format, a...)}
}
