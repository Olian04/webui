package webui

import (
	"errors"

	"github.com/Olian04/webui/internal/render/assets"
	"github.com/Olian04/webui/internal/runtime"
)

// The kinds of problem that [App.Compile] reports. A [CompileError] carries one as
// its Kind, so a caller can tell what sort of problem it is with [errors.Is]
// without reading the words: Detail says which, the kind says what sort.
var (
	// ErrMissing is something a declaration needs and does not have: a Label, a
	// Load, a Store, a View.
	ErrMissing = errors.New("missing")

	// ErrNil is a nil where a declaration is needed: a nil page, accessor or view.
	ErrNil = errors.New("nil")

	// ErrDuplicate is one name, ID, path or option declared twice where it must be
	// unique.
	ErrDuplicate = errors.New("duplicate")

	// ErrOutOfRange is a number outside what it can be: a Min above its Max, a
	// negative size.
	ErrOutOfRange = errors.New("out of range")

	// ErrInvalid is a value that is spelled wrongly: an ID, a path, an origin, a
	// colour, a pattern, a language.
	ErrInvalid = errors.New("invalid")

	// ErrConflict is two options that contradict each other, or one that needs
	// another that is not there.
	ErrConflict = errors.New("conflict")

	// ErrMisplaced is a thing in a place that cannot hold it: a Secret in a table, a
	// Group in a Group.
	ErrMisplaced = errors.New("misplaced")

	// ErrUnknown is a reference to something that is not declared: a link to a page
	// that is not mounted, a SortBy that is not a column.
	ErrUnknown = errors.New("unknown")

	// ErrUnavailable is something the declaration asks for that this program does
	// not carry: the code editor.
	ErrUnavailable = errors.New("unavailable")
)

// Errors that a program can receive while it runs, or from [App.Compile]. Each is matched with
// [errors.Is]: the error that carries it adds what failed in its own words.
var (
	// ErrNoApp is [Open] or [ArgsOf] called with a context that did not come from a page of a
	// compiled app.
	ErrNoApp = errors.New("no compiled app in this context")

	// ErrArgsType is [ArgsOf] asked for a type that is not the argument type of the current page.
	// It is a mistake in the declaration, so [ArgsOf] panics with an error that wraps it.
	ErrArgsType = errors.New("not the argument type of the page")

	// ErrSearchIncomplete is a [SearchRows] with no rows, no hit or no field.
	ErrSearchIncomplete = errors.New("webui: SearchRows needs rows, a hit and at least one field")

	// ErrOutcomeWhere is an [Outcome] that says two things about where to go.
	ErrOutcomeWhere = errors.New("two ways to say where to go")

	// ErrRejectModel is a [Reject] of an [Outcome] about another model than the action's.
	ErrRejectModel = errors.New("not the action's model")

	// ErrLogoEncode is a Brand.Logo that does not encode as PNG.
	ErrLogoEncode = errors.New("does not encode as PNG")

	// ErrFileTooLarge is what reading a file of a [FileUpload] or [File] fails with when the file
	// has more bytes than the panel takes. The visitor is told so in its place, whatever the
	// action made of it.
	ErrFileTooLarge = runtime.ErrFileTooLarge

	// ErrEditorNotInstalled is the code editor asked for by a program that did not import
	// pkg/codeeditor. [App.Compile] reports it as an [ErrUnavailable].
	ErrEditorNotInstalled = assets.ErrEditorNotInstalled
)

var (
	// errLogoScale is a favicon that could not be made of the logo. The encoder reports it, and today cannot: it is given a square that was made for it, of a size that the library chose.
	errLogoScale = errors.New("does not scale")

	errNotDateTime = errors.New("not a date and time")
	errNotAChoice  = errors.New("not a choice")
)
