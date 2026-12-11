package ir

import (
	"context"
)

// Observer is told what the runtime does, in plain values, so that the program can count it: the public observe.Observer is handed an event for each of these, which is made of them where the
// app is lowered. Each operation is told when it starts and, by the function that it returns, when it ends, so that a Started is always followed by the Finished or the Failed that it is for.
// The kinds, the results and the formats that it is told are the names below, which the runtime uses and the public types are checked against.
type Observer interface {
	// Begin is a request to a page, which ends with the status that the handler wrote.
	Begin(ctx context.Context, page, method string) func(status int)
	// Load is one of the application's Load functions, which ends with the error it returned, nil for none.
	Load(ctx context.Context, page, kind string) func(err error)
	// Action is an action, which ends with what it came to (one of the Result names), or with the error that its Run returned.
	Action(ctx context.Context, page string) func(result string, err error)
	// Export is the download of a table in a format, which ends with the error that stopped it, nil for none.
	Export(ctx context.Context, page, format string) func(err error)
	// Search is a search across the pages, which ends when it is answered.
	Search(ctx context.Context) func()
	// SearchPage is one page's Search, which ends with the error that it returned, nil for none.
	SearchPage(ctx context.Context, page string) func(err error)
	// NavEntries is one page's NavEntries, which ends with the error that it returned, nil for none.
	NavEntries(ctx context.Context, page string) func(err error)
}

// The kinds of Load that an Observer is told of.
const (
	LoadForm     = "form"
	LoadEditor   = "editor"
	LoadTable    = "table"
	LoadList     = "list"
	LoadCards    = "cards"
	LoadCalendar = "calendar"
	LoadDiff     = "diff"
	LoadMarkdown = "markdown"
	LoadUpload   = "upload"
	LoadToolbar  = "toolbar"
	LoadWhen     = "when"
	LoadOptions  = "options"
	LoadExport   = "export"
)

// LoadKinds are all of them.
var LoadKinds = []string{LoadForm, LoadEditor, LoadTable, LoadList, LoadCards, LoadCalendar, LoadDiff, LoadMarkdown, LoadUpload, LoadToolbar, LoadWhen, LoadOptions, LoadExport}

// What an action can come to, as an Observer is told.
const (
	ResultSuccess = "success"
	ResultWarning = "warning"
	ResultFailure = "failure"
	ResultReject  = "reject"
	ResultInvalid = "invalid"
	ResultDenied  = "denied"
)

// Results are all of them.
var Results = []string{ResultSuccess, ResultWarning, ResultFailure, ResultReject, ResultInvalid, ResultDenied}

// The formats that a table is exported as, as an Observer is told.
const (
	FormatCSV  = "csv"
	FormatJSON = "json"
)

// Formats are all of them.
var Formats = []string{FormatCSV, FormatJSON}
