package ir

import "time"

// Observer is told what the runtime does, so that the program can count it, in plain values: the public Observer is handed an event for each of these, which is made of them where the
// app is lowered. The kinds, the results and the formats that it is told are the names below, which the runtime uses and the public types are checked against.
type Observer interface {
	Begin() func(page, method string, status int, started time.Time)
	Load(page, kind string, started time.Time, err error)
	Action(page, result string)
	Export(page, format string)
	Search(started time.Time)
	SearchFailed(page string)
	NavFailed(page string)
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
	ResultError   = "error"
)

// Results are all of them.
var Results = []string{ResultSuccess, ResultWarning, ResultFailure, ResultReject, ResultInvalid, ResultDenied, ResultError}

// The formats that a table is exported as, as an Observer is told.
const (
	FormatCSV  = "csv"
	FormatJSON = "json"
)

// Formats are all of them.
var Formats = []string{FormatCSV, FormatJSON}
