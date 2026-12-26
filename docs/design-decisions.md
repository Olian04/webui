# Design decisions

Why the library is shaped the way it is: the decisions that are not obvious from the
code, with their costs. Read this before changing the shape of the public API. The
standing preferences behind them are a small public surface, as much as possible
checked by the compiler, behaviour the library owns and infers instead of hooks the
user implements, a static top-level declaration style, and everything working with
JavaScript switched off.

HTML is the state of the application, and the only thing the server answers a browser with (hypermedia as the engine of application state, as in
[HATEOAS](https://htmx.org/essays/hateoas) and [hypermedia-driven applications](https://htmx.org/essays/hypermedia-driven-applications), whose thinking is a big
inspiration here): a page, a panel that script asks for by `X-Webui-View`, and whatever a script-made request is answered with are HTML, which holds the links, forms and
buttons that a visitor can use in that state, and the script only asks for it and puts it in the page. There is no JSON endpoint, and a script does not learn what the
server's states mean or build markup from data. What this costs: a script feature needs a fragment that the server renders, which is more work than a JSON answer, and a
client that is not a browser has no data format to read.

The user-facing behaviour is documented in the package documentation
(`go doc github.com/Olian04/webui/pkg/webui`, or pkg.go.dev). `design.md` is the
visual language, and `design-mapping.md` says which declared type produces which
design element.

## Declaring pages and arguments

- Arguments are one struct per page. `Open` is compiler-checked and `Guard` is
  typed. Cost: reflection enters the user-facing path for encode/decode, with
  `Compile` in front of it so failures land at startup;
  `Pages` goes back to an interface slice since `Page[A]` differs per `A`;
  cross-page reuse becomes struct embedding rather than shared vars; and a zero
  field cannot be distinguished from an absent one without a pointer.
- Non-string arguments: built-in decoding for `int`, `int64`, `bool` and
  `float64`; a type that is none of these is a compile error, with a fix.
- The rest of a path is a list. The last segment of a path may be `{name...}`, which
  takes every segment from there on, and its field is a `[]string`, one element for
  each. It was once a `string` of the segments joined by "/", which made every user
  split it and made a slash inside a name ambiguous; a slice says what the segments
  are, and the codec refuses what a slice cannot say (an empty element, or one that
  holds a slash, which would be read back as two). The address holds the joined
  segments, escaped one by one. A path segment is one value, so a slice is refused for
  `{name}` and for any `{name...}` that is not the last segment (a query parameter that repeats
  is the other list, below). It is the last segment only because `net/http.ServeMux`, which
  routes the pages, allows a rest wildcard only there; a route of our own to lift that
  would have had to re-implement what the mux gives for nothing (cleaning, escaped
  segments, `HEAD`, `405` with `Allow`).
- A slice that is not the rest of a path is a query parameter that repeats. It was refused ("a URL
  carries one value per name") for as long as the only list was the rest of a path, but a repeated
  key (`?tag=a&tag=b`) is how URLs, HTML forms and `URLSearchParams.getAll` have always carried a list, and
  the machinery was there already: a table's multi-select filter keeps every value of a parameter, joined
  by the unit separator in the request's arguments, and the address builder writes such a value back as
  repeated parameters. The spec says which fields are lists (`ArgSpec.List`, with the kind of one element, so
  `[]string`, `[]int`, `[]int64`, `[]float64`, `[]bool` and slices of defined types of them all work), the
  parser keeps every value of those keys, and the codec parses each element on its own and reports each that
  fails (a 400, with the value).
- **What a repeated parameter leaves out on purpose.** An empty string, which a URL cannot tell from none (so `[]string{""}` is
  as absent as `nil`), and an empty list, which is as absent as a nil one; and what it refuses: an element holding U+001F (the
  separator, which would be read back as two), and a slice of anything but the five types (a `[]byte` is a mistake, not a list
  of numbers). A slice for `{name}` is a compile error with a fix that says to write `{name...}` or to drop the segment so that
  it is a query parameter. The one limit is the address's own: a long list is a long URL.

- Optionality: a zero field means absent and stays out of the URL. A field
  where zero is meaningful needs a pointer — the same trade as `Rules`.
- Argument names come from the lower-cased field name, overridable with a
  `webui:"..."` tag. `Compile` rejects duplicates, unsupported field types, and
  path placeholders with no matching field.
- `ArgsOf` returns one value and panics on a mistake, because the only ways it
  can fail are a wrong type or a `ctx` from outside a page: neither is something
  a caller can handle, and an error to check at every call site buys nothing. The
  runtime recovers any panic in a closure into the "Something went wrong" page
  and a log line with the stack, instead of a dropped connection.
- The runtime keys `ctx` on an unexported type, which `ArgsOf` and `Open` read. A string key would collide with
  any other package using the same string, and `go vet` does not catch it.
- Pages that link to each other are still static `var`s, with one rule. A list
  whose rows `Link` to a detail page, whose form action redirects back with
  `Open(ctx, List, ...)`, is a cycle Go rejects at build time:
  `initialization cycle for List`. Go counts any mention of a package-level
  variable inside an initializer, function literals included, so splitting the
  `Link` and the `Action` into their own `var`s only lengthens the chain. A
  constant is not a variable, so a page that is linked back to declares its path
  as a `webui.PageID[A]` constant, and the link back names the constant:

  ```go
  const DevicesPath webui.PageID[webui.None] = "/device"

  var Devices = webui.Page[webui.None]{Path: DevicesPath, ...} // links forward: Page: Details
  var SaveDevice = webui.Action[Device]{
    Run: func(ctx context.Context, d Device) (webui.Outcome, error) {
      return webui.Success("Deleted").Then(webui.Open(ctx, DevicesPath, webui.None{})), nil
    },
  }
  ```
- **What the `PageID` constant gives, and costs.** `PageID[A]` carries the argument type, so `Page[None]{Path: DetailsPath}`
  and `Open(ctx, DevicesPath, DeviceArgs{})` do not compile. `Path: "/device"` still does: a literal or an untyped constant
  converts. `Open` and `Link.Page` take a page or its `PageID`; only a `string` variable can no longer be a `Path`.

- `Open` can fail at render time (a zero path argument), so `Target` carries an
  error, which it keeps to itself: a `Target` is opaque and only `Outcome.Then`
  reads it, so a redirect can only be to a page of the app. A row link that cannot
  be built is a plain row and is logged rather than panicking, and `Outcome.Then`
  with one is an error.
- `Open` is `webui.Open(ctx, page, args)`, not a method, so `Page` carries no
  behaviour at all. Type inference still gives a compile error on the wrong
  argument struct: `type OtherArgs does not match inferred type DetailsArgs`.
  Resolving through the runtime means a `Target`'s address includes the mount prefix,
  so it is a real href and the renderer no longer prepends anything; and an
  unmounted page is caught at render rather than producing a dead link.
  `Link` declares its destination page and an `Args` function instead of
  building the `Target` itself, which moves target checking from render time to
  `Compile`. `Open` remains for programmatic navigation, such as
  `Outcome.Then`.

## Validation and rules

- Validation is declarative. `Rules` is a per-value-type struct of data, not
  closures, so the same set renders as HTML constraint attributes (`required`,
  `minlength`, `pattern`, `min`, `max`) and re-runs on the server before
  `Submit`. A rule is a plain scalar when its zero value already means "no
  constraint" and its message is derivable (`MinLen`); a struct pointer when
  either fails — `Pattern` because a regex explains nothing to a user, `Min`
  because a zero bound is a real constraint and Go will not let you write `&0`.
  The set is closed: a rule the framework does not define cannot be added
  without writing client code, so anything beyond it goes in `Run`.
- The browser says what the server says. The browser checks the constraint attributes before it sends a form, and
  says what it found in words of its own: "Please match the format requested.", "Please fill out this field." A refused
  value reads the same whoever refuses it, so the words are written once, in `internal/rules`, which `Check`
  (the server, beneath the field) and `Validity` (the browser) both use, and a test keeps them equal. `Validity` is a map
  by the names of the properties of the control's `ValidityState` (`valueMissing`, `tooShort`, `tooLong`,
  `patternMismatch`, `rangeUnderflow`, `rangeOverflow`, `badInput`, `stepMismatch`), the standard
  vocabulary of the Constraint Validation API, put in an attribute for each, named for the property in kebab case (`data-msg-value-missing`, `data-msg-pattern-mismatch`), on each editable input and select. They were one JSON object in `data-validity`, which the script parsed; one attribute is a plain value that the script reads and the HTML says.
- **With script the browser's words are the server's, and are taken back when the value changes.** When a control
  reports itself invalid (the `invalid` event), the first reason that is true, in the order the server checks, goes to
  `setCustomValidity`, which the browser then shows in its own bubble; it is taken back when the value changes, since a custom
  message keeps a control invalid until it is. Nothing is drawn by the page and nothing is reinvented: the bubble, the focus and
  the blocking of the submission are the browser's. Without script the browser says its own words, and a pattern's message
  follows them as the control's `title`, which is what the attribute is for. Left as they were: a moment's own parse errors, and
  the range slider, which cannot leave its bounds. What it costs: a `tooShort` or `tooLong` message is only given for a value
  the visitor edited, which is the browser's rule for those two, so a value that was loaded too long is caught by the server.

- `Store` is pure assignment with no error return, and no `ctx`. The ordering
  problem came from `Store` seeing `*M`; rules see only their own value, so
  inter-field dependencies are not expressible and need no ordering.
- A `Pattern` runs twice, in Go on the server and in the browser as the `pattern` attribute, and the two regular
  expressions are not one: RE2 is not "the intersection" of Go's and JavaScript's, and it is not. Measured, in Go 1.27 and in V8 with the `v` and the `u` flags (a corpus that is kept with the tests): a browser **ignores** a `pattern` it cannot compile, with no error, so the field is not checked
  in the page; both accept some patterns and read them differently (`.` and `\s` match more characters in a
  browser; `[a&&b]` is an intersection under `v`); and Go reads a great deal that a browser refuses (`\pL`, `\A`, `\z`,
  `\Q..\E`, `(?i)`, `(?P<n>)`, `\_`, `\-`, `[a-]`, `[(]`, `[/]`, a loose `]` or `}`, `\x{41}`, POSIX classes).
- **`Compile` accepts only a subset of patterns, and writes the rest as the browser reads it.** So `Compile` reads the pattern
  itself and accepts only a subset, listed in "Text rules and patterns" in the package documentation, each part of which was
  held against both engines: the corpus, 380 patterns by 110 inputs, is recorded as data and the Go tests hold the library to it
  without a browser; a random search of 60,000 accepted patterns against V8 found no difference. What the engines read
  differently is written for Go as the browser reads it, not refused: `.` becomes `[^\n\r\x{2028}\x{2029}]` and `\s` the white
  space of a browser, tested against every code point. Left out on purpose and listed in the test: named groups, flags in a
  group (not in the browsers that have `v`), the long names of a property, and the C categories (what is unassigned is the
  Unicode version of the engine, which is also why a category added to Unicode lately may differ; they agree today).
- **What the subset of patterns costs.** An app with a pattern outside the subset fails to compile with a message that says what to write; the subset has no
  lookahead, so "has a digit somewhere" is not a pattern; Firefox and Safari have engines of their own, and the corpus holds
  only what the specification settles. The expression is anchored on both sides, because an HTML `pattern` attribute must match
  the whole value and the server has to reach the same verdict as the browser, and the pattern is compiled alone first so that
  `a)|(b` cannot close the group it is put in.

- **Text rules** (`StartsWith`, `EndsWith`, `Contains`, `NotStartsWith`, `NotEndsWith`, `NotContains`) are plain
  strings, since their zero value is no constraint and their message is derivable. The server tests them with the
  `strings` package; the browser has no attribute for them, so each is a JavaScript expression that the whole value
  matches when it holds the rule, and the input's one `pattern` is all of them and the field's own as lookaheads
  (`(?=(?:...)$)`), which is the browser's alone: the server never runs them as patterns, which is why a
  pattern may have no lookahead and a text rule may. When the field has more than one condition on its text, the
  browser can only say that the pattern does not match, so `data-part-N` carries each condition, with `data-part-N-msg` its words, and
  `enhance.js` gives `setCustomValidity` the first that the value fails (the order the server tests them), which
  keeps the page and the server saying the same thing; without script the browser says its own words and the title,
  which holds every message. Case is exact. A text no value can hold (a line break, `StartsWith` with a
  `NotContains` in it, a text longer than `MaxLen`) is a compile error. Not done: case-insensitive rules, a list
  of texts for one rule, and a rule on a number or an enum.
- Any struct a user fills with an unkeyed literal from another package trips
  `go vet`'s composites check, so nested literals in the API must expect keyed
  fields; `Reject` takes `webui.Field[Device](IP, "...")` messages, which are keyed.

## Accessors

- An accessor says how its value reads with `Format`, a function the application writes, on `Int`, `Float`, `OptionalInt`, `OptionalFloat`, `Time` and `OptionalTime`. It changes only what is read (a table cell, a
  field with no Store, and what the search looks in): sorting, filters, the range bounds, an
  editable input and the export keep the value, so a size can read "1.5 GiB" and sort as
  bytes.
- **The library ships no formats.** Considered and dropped: formats as constants (`FormatBytes`, `FormatDuration`), which is less API to write and less to get wrong, but a list that grows with every unit someone needs, and
  a way for an application to say anything else; and a second accessor that shows what another sorts by, which is a second
  declaration of one column. What it costs: each application writes its bytes formatter; the range filter of a number is typed
  in the number and not in what Format shows; a moment's Format is not handed an empty or unparsable value, which shows as it
  did. A Format that panics is logged and the value shown as it is, so one bug is a plain number and not every page that has the
  column.

- **The Loader says what is sorted and filtered, not the accessor** (`NoSort` and `NoFilter` were a flag on each accessor that is
  a column, and are gone). A column used to leave itself out of sorting or filtering, which hid its sort link or filter and made the
  address's sort or filter by it be ignored. That was one question asked in two places: a `PagedLoader` already lists the columns it
  handles in `SortBy` and `FilterBy`, and the table lowered the two answers together. The source is what knows what it can order
  and search, so it is the one that says: a `PagedLoader`'s lists decide (a nil list means none), a `RowsLoader` is the quick one
  for a small collection held in memory and sorts and filters every column by its value (a number as a number, anything else as text),
  and a `CursorLoader` sorts the page in hand and filters nothing. A `Secret` is never sorted or filtered, by its kind, and listing one
  is refused. What it costs: a few sort links that order by something uninteresting (a column of tags, a chart), and a
  table of rows can no longer hide one column's sort; whoever needs that control moves to a `PagedLoader`. Not done: a rule for the
  whole table, and a per-column opt-out on the `RowsLoader`, which would be the flag again under another name. In the demo, the events table
  gained a sort link on Detail and the sites table a range filter on Mean rate.

- **How many rows a page holds is the Loader's, not the view's** (`PageSize` moved from `Table` and `Cards` to `RowsLoader`, `PagedLoader` and
  `CursorLoader`). The source is what is paged, and it is handed the size as the `Limit` of its query or the `limit` of its cursor, so the number
  belongs beside the thing that receives it; the view only shows what it is given. Zero means 25, for every loader and so for every view: a
  default that changed with the view consuming the loader would make one fact (how a source is paged) depend on who asks. Cards used to default
  to five, a number from when Cards had Show more; it now pages 25 like a table, and an app that wants a short panel says so. A negative size is
  refused at the loader. What it costs: a table's size is no longer beside its title, and a loader shared by two views has one size for both.
  Not done: a size on the view that overrides the loader's, which is one fact said in two places, and a default per view, which is the same
  fact said by two defaults.

- **A picture is an `Image[M]` accessor, and the other naked functions were audited and stay.** `Cards.Image` was a `func(M) string`, but a picture is a value that a view shows, as the
  headline, the facts and the badge are, so it is an accessor (`Image[M]{Load}`): the same shape for every thing a card shows. It is the concrete type of `Cards.Image`, so a `String` there
  is a compile error, and an `Image` anywhere else a list of accessors is (a column, a form field, a `Group`) is refused, since a picture in a column is a question of sizing that is
  not asked yet (webui-y3t) and is additive. The trusted origins are the `Image`'s (`Image.TrustedOrigins`, and `Cards.TrustedOrigins` is gone): a picture's address is data, so which servers may serve it is a rule of the
  picture, and one idea is one type. An earlier plan kept them on `Cards` as a policy of the panel (as `Markdown.TrustedOrigins` is, which is the one place for the pictures inside a text); the owner
  chose the picture. The page's content security policy is still the union of the origins of every picture on it. The audit of every exported func-typed field of `pkg/webui` kept the rest:
  `Calendar.Date` (positions an item on a day, which the calendar never shows), `Nav.Label` (the text of an entry for page arguments, not for a model, so a label, sort and filter do not
  apply), `Href.URL` (where a control leads, a destination: the `URL` accessor is for a link that is shown), `Key`, `Guard`, `Run`, `Args`, `Crumb`, `Search`, `Today`, every loader's `Load`,
  `Format`, and the `Load` and `Store` of the accessors. They are behaviour or identity, not something drawn.
- **A card has the actions of a table row, and its picture opens what its headline does.** `Cards.Actions` is `[]Control[M]`, the type and the rules of `Table.Actions`, drawn as a row of
  small buttons at the foot of the card: not a second kind of control, and not several sections (the owner's correction: one set). Validation (`validateRowActions`), lowering
  (`lowerRowActions`), the per-item guard and address (`controlAccess`, which `rowControls` is now written with) and the POST (`row:<n>:<key>`, found again by key in the page that the address names)
  are the table's own, so an action cannot mean one thing in a row and another in a card, and `Key` is required when any of them posts. The picture is a second way to what `Open` does, not
  a second control: a link or a button around it with `tabindex="-1"` and `aria-hidden`, so a keyboard and a screen reader meet one control, the headline, and an item that the headline
  does not lead from has a plain picture. Not done: bulk actions and a selection on cards (a selection is a table's), and a menu for many actions (an app that has more than a few has a page).
- **Cards are sorted and filtered by what they show, in one popover.** A table has column headers to hold a sort link and a filter, and `Cards` has none,
  so the controls are one `<details>` in the panel head, "Sort and filter" (a mock of a bar under the title, of this popover and of sort links alone
  was drawn first, and this one chosen). What can be sorted or filtered is what a card draws: its headline, its facts and its badge, which already
  lower to fields with a key, so the address, `tablequery`, the runtime's readers and the renderer's `filterView` are the table's own, generalised from "a
  table's columns" to "a panel's fields" and not copied. The Loader decides as it does for a table (a `RowsLoader` every one, a `PagedLoader` what it
  lists, a `CursorLoader` the page in hand and no filters), so the `Cards`-has-no-columns refusal is gone and a list is refused only for naming something the
  panel does not show. The button carries a number: how many filters are on, one for each field filtered, not the sort, so that a panel that is looked at
  through a filter says so before it is opened. Not done: a search box (the owner: not yet). What it costs: two things a card shows may not share a name, as two columns may not.

- **A field may say what it is for, with `Help`.** A label names a field and its rules say what a value may be, and neither says what
  it is for or what to put in it ("0.25 keeps one event in four"). `Help` is a field of every accessor, and so is one method on the accessor interface (`meta`) in place of one for each. It goes in the popover that is
  already beside the label, the information icon that lists the rules, as a section of its own: the heading "Help:" and the
  text, above "Rules:" and its list. A second icon was tried first (a question mark beside the information icon) and dropped: two
  icons on one label is more to see and to tell apart for what is one question, what the visitor should know about the field, and
  one popover has one place for a keyboard and a screen reader to land and read all of it. The popover is the panel's
  `Description` popover, so it needs no script. A `Placeholder` was not stretched to it: it disappears when the visitor types and is only for text. A read-only field
  shows it too, since what a value is for is as true when it is only read. A table does not: a column header is a name and
  a sort, and a `Placeholder` is not there either. It is text, not markup, so a popover is never a way into the page. The
  cost is that the help and the rules are in one popover that the visitor must hover for, which is the reason to keep a `Help` to a line or two.

- `Group` listed as a column is rejected by `Compile` rather than flattened —
  flattening would mean defining what a nested group is in a cell.

- A nested `Table` inside a form's `Fields` stays out of scope. If it turns out
  to be wanted, it is solved then.

- **A `Select`'s options may be the app's, read when a request is answered** (`Select.LoadOptions`, in place of
  `Options`; both is a compile error). A select that is edited chooses from what there is now, and a submission is held
  to it, so a value that someone added is accepted at once and one that was taken away is refused, and a form that
  was opened before the change is told so (the 422 draws it again with the options as they are). The same
  options give a table with `Load` its filter (the source filters, so the library can only offer what it is told) and
  say, in every table, form, export and page search, what a value reads and the tone it is drawn in. With `Rows` the
  filter stays the values the rows hold, as for `Options`.
- **A select reads its options when a request is answered, by a function that the field carries.** The field carries a
  function, and each request that needs the options asks for a copy of the form or the table with them read; nothing is kept between requests, since fields are shared, and the app knows how
  long its options may be old, so a slow source is cached by the app, as for `NavEntries`. A source that fails fails the panel
  as a failed `Load` does (a POST is answered with the toast); a value that is empty, listed twice or holds the separator is the
  source's mistake and fails the same way. Counted in the metrics as a load of the kind `options`, only when there was a source
  to read. Not done: letting the visitor enter a value that is not among the options (`Open`), which a `<select>` cannot take
  and which would be a combobox for one value and a tag input for several; a select of several values that grows with what was
  entered is the case that would need it.

- **A `Secret` is an accessor of its own** (a value that is typed and never read back, such as an API key). It was a flag on `String`, and the flag needed a compile error for each of `String`'s fields that it could not be combined with (`Required`, `Multiline`, no `Store`), which is the case where a type should say so: so it is a type, and `Secret[M]` has `Label`, `Load func(M) bool`, `Store func(*M, string)`, `Rules`, `Placeholder` and `Help`, and no `Required` or `Multiline` to refuse. `Load` returns whether there is a value, as `File.Load` returns what is kept while its `Store` takes what was sent, so the library is never given the stored value and cannot put it in the page. Everything that reads a field reads its `Get`, which returns `""`, so there is no second place to forget: not the input, a table cell, search, sort, filters or the CSV and JSON files. The form that answers a refused submission would still echo what was typed, which it does for every field so that the value does not look reset, so a secret is left out of the echo too.
  An empty submission leaves the stored value (its setter ignores `""`), since the page cannot show the value and the visitor cannot be asked to type it again to change something else; so a `Secret` has no `Required`, which would say both things. Clearing one is not something a form does: the app offers its own `Action` for it if it wants one, as a choice of its own (a `Removable` checkbox, as `File` has, was not taken for that reason). A secret needs a `Store`, and is a compile error in a table and a toolbar (a toolbar shows values, and there is nothing to show); an `Editor`, a `Diff` and a `Markdown` take a `String`, so a `Secret` is not accepted there by the type. The placement checks stay `Compile` errors until there is a second interface for the accessors that take input.
  The input is `type="password"` with `autocomplete="new-password"`, so a browser does not offer what it saved for the site.
- **A secret that has a value says that it has one, and nothing of it.** That there *is* a value is shown, since an empty box
  reads as "nothing is stored": the input's placeholder is a row of bullets, always eight, so that neither the
  value nor its length is in the page, in place of the accessor's own `Placeholder`, which is shown when nothing is stored. It
  is a placeholder and not a `value` made of bullets, which would be submitted and stored, and the standard way to show text in
  an empty input. The only thing the page learns of a secret is a yes or no, which is got by asking `Load` whether it
  returned something.

- **A `String` can be `Multiline`** (a text area for a description or some JSON), as a flag on the accessor and not a
  type, so its rules, placeholder and `Store` come with it. What a text area cannot do is refused when the app compiles:
  it has no `pattern` attribute, and the text rules reach the browser as one, so a `Pattern` or a text rule on a multiline
  field is an error (check the text in `Run`), and so is one in a toolbar, which shows one line for each value.
  `Required`, `MinLen` and `MaxLen` stay and are the browser's too. A browser sends a line break of a text area as CRLF, which
  its own `maxlength` counts as one character and `utf8.RuneCountInString` as two, so a text that the page accepted could be
  refused by the server; the form's binding reads CRLF as `\n` before it checks and stores, which is also what an app wants to
  handle. A text that wants highlighting, a language service or a schema is an `Editor`, not this. In a table the cell
  keeps the lines (`white-space: pre-line`) and shows three of them; the CSV quotes the rest; a filter, a sort and a search
  read the text as it is.

- **A value that may be absent is an accessor of its own** (`OptionalInt`, `OptionalFloat`, `OptionalSlider`, `OptionalBool`), not a
  flag on `Int`: the Go type differs (`*int`), so `Load` and `Store` do, and a flag could not make `func(M) int` say
  "none". They are four types and not one generic, since the accessors are one type for each Go type already and a generic
  `Optional[T]` would need a constraint that names which of them to draw. Absent is not zero in any place that matters:
  the input is empty and says so, an emptied one is stored as nil (for a field that may be absent; for any other an empty number is refused, see "A value that is always there is always required"), `Required` is what makes one that must be there, a table
  sorts it first and leaves it out of a range as it does a missing moment (it has no number to sort by), and an export leaves a CSV cell
  empty and writes JSON `null`. `OptionalBool` is a select of Yes and No: a checkbox cannot be three-valued without script, and an
  unchecked one is not sent at all, so "off" and "never asked" are one request. The plain `Bool` (`Load` returns a `bool`, like `Int` against `OptionalInt`) is a toggle switch, which is a checkbox underneath: with no third state, an
  absent field is no, which is what an off one sends. It is drawn as a switch because it is a setting that is on or off, and not an item that is picked; the checkbox is for picking (a row, a choice of several). The first version of this accessor was named `Bool` and returned a `*bool`, which was `OptionalBool` under the plain name, and left the library with no accessor for a
  value that is always yes or no; it was renamed, and `Bool` is the value. That reuses the drop-down, its check on the
  server, the badge, the filter and the CSV labels; its cost is a click more than a switch, which is what the third
  state costs. In a `Toolbar`'s `Form` they are values to read, computed from the model by their `Load`.

- **A kind of text that has an input of its own is an accessor of its own** (`Email`, `Phone`, `Website`, `ColorPicker`), not a
  type on `String`. The first version was a typed `String.Input`, and it needed a compile error for every field of `String` that
  it could not be combined with: `Multiline` (an input of its own), and for a color `MinLen`, `MaxLen`, `Pattern`
  and the text rules. Rules that a type has to forbid by an error are rules it should not have: the accessors have only
  the fields that make sense for them, so those combinations cannot be written, and a `ColorPicker` has no `Rules` and no
  `Placeholder` at all. What they share with `String` (the rules, the placeholder, sorting and filtering as text) is one
  helper, and they are text in a table.
- **`type=` is a hint, and the server is the check.** An email is held to the HTML standard's own grammar, which is what the browser does, so the two agree (it is looser
  than the RFCs, and "a@b" is one); `net/mail` was weighed and dropped for that, since it accepts display names and quoted forms
  that an email input refuses. A web address is held to more than the browser holds it to: a browser accepts any address with a
  scheme, `javascript:` among them, and what is stored is likely to be linked, so the server wants an http or https address with
  a host, and says so in the rules popover, since the browser would not. That is a disagreement, and it is the safe one: the
  page accepts "ftp://x" and the server refuses it, with the same words beneath the field.
- **The names: `Website` and not `URL`, `ColorPicker` and not `Color`.** It is `Website` and not `URL` because `URL` is the
  link, which has no `Store`, reads site paths and `mailto:` too, and is a different thing from a web address to type; one name
  for both would have made a field with a `Store` allow what a link allows. `Color` was taken by the theme's, so the picker is
  `ColorPicker`. A phone number is checked only for being digits and the punctuation of one, since there is no grammar for them.
  A color picker cannot be empty, so an empty `Load` shows black.

- **A phone number is a country and a national number, in the HTML.** The server draws the selector of the calling code and the
  `type="tel"` input that holds the national number, and composes the number from the two when they are posted (`<name>.cc` and
  `<name>`); E.164 is stored, with no spaces. The script, in a file of its own that only a page that edits a number links, only spaces
  the digits as they are typed, by the grouping that the chosen option says; it builds nothing, holds no list of countries, has no hidden
  input, and does not guess a country. E.164 was chosen over keeping the spaces: one number then has one form, so it can be compared,
  searched and dialled, and the spacing is only how it is shown. This is the hypermedia audit's finding of the one script that built a
  control from data and decided what was sent. The costs: about 250 `<option>`s in the HTML of each page that edits a number, where it
  was one blob that the browser cached with the script; the visitor's country is guessed from `Accept-Language`, by the server, which
  makes the page vary on it, and is the region of the language and not where the visitor is; the example that the empty input showed
  for the country chosen is dropped (a field's own `Placeholder` stays); and a number pasted whole with its `+` is read by the server,
  and not moved into the selector by script.
- **The grouping of a phone number is data, and approximate.** The spacing is data, not code: groupings for about twenty
  countries where the national format is known, and threes for the rest, which is approximate and says so; `libphonenumber`
  metadata would be right for every country and is 80 to 150 kB and a licence to carry. The countries are a Go table,
  `internal/phone`, which is also what the server validates `DefaultCountry` with and what the options of the selector are drawn
  from, so what is offered is what the server accepts. The costs: the numbering plan of
  `+1` has more countries than the US and Canada, which are not listed (a number of one of them is typed as `+1 242 …`, and is
  still the right number); a number that is already stored without a code, or with an extension, is not split, since doing so
  would change it, and stays the plain input until it is cleared; and the length and pattern rules of the field are not the
  browser's, because what is typed there is the national part and the rule is about the number that is sent: the
  server holds it to them, in a page that says so beneath the field.

- **`DateOnly` makes a moment a day.** A date and time picker asks for a time of day that a date of birth, a renewal or a deadline
  does not have, and a moment of midnight shown as "00:00" is noise. `DateOnly` is a flag on `Time` and `OptionalTime`, not
  a type, since all else about them is the same: it is `type="date"`, shown and filtered as a date, and a day is midnight
  UTC, so what is stored is that moment. A time of day that arrives by hand is dropped to the day. A filter's bounds are date inputs; the bound "to" is
  the midnight of that date and not the end of it, which is right for what a day column holds, and a column that mixes would
  want a moment, not a flag.

- **A file is a `File` accessor, and the library keeps no file.** `Store` is handed a `FileHandle` (a base name that is made safe, the
  content type that was sniffed, and `Data`, the whole of the file, in memory) and copies it where the app
  keeps files; `Load` returns a `*FileInfo` (name, size, URL and a thumbnail: see below) for what is kept. The library stores and serves nothing: where a file lives
  (disk, a bucket, a database), who may fetch it and when it is deleted are the program's, as reloading is. Dropped: a handle that is a path (the library would own a directory), a reader over the spool of `net/http`
  (a megabyte of a file in memory and the rest in a temporary file on the server's disk, which the library did not choose and the app could not turn off),
  and a download route of the library's own (it would own serving, and caching and authorisation with it). The cost: the app writes a
  route to serve what it stored, and the docs say how to serve it safely (`attachment`, `nosniff`, the sniffed type); the demo is the
  working example. A `File` is for a file that can be held in memory, and a file that is too large to be (several gigabytes, on its way to an
  object store) is not a form value at all: it is a `FileUpload`, a transaction of its own (see below).

- **A file too large to hold is a `FileUpload` panel, whose action is handed the file as a reader.** A form field is one value in a single
  transaction (bind, rules, Guard, `Run`, all-or-nothing), which is why a file in a form is held in memory and checked with the rest: a stream
  of several gigabytes to an object store is not part of that, and three designs that put the store behind the field (a writer with `Submit` and
  `Discard`, a typed token with `Commit` and `Discard`, an `UploadSpool` that `Store` is handed a handle of) each leaked how a file is stored into
  every form with a file, and made the form's order the upload's lifecycle. A `FileUpload` is a panel of its own with its own POST, so none of that is
  there: `Receive` is an `Action[FileHandle[M]]`, the `FileHandle` (name, sniffed content type, kind and a `Reader`) is its subject, and its `Run` is the upload,
  which reads the `Reader` wherever it goes and returns an `Outcome`; the Guard, which is the action's, decides how the panel is drawn (asked with a
  `FileHandle` that has no reader: `Disabled` disables, any other error leaves the panel out) and refuses the post. What `Run` needs of the page it reads with `ArgsOf`. One file per panel, in one request: what the visitor chooses beside it is the panel's options (below). The first 512 bytes are read before the Guard, so that it can see the kind, and the
  `Reader` is held to `MaxSize`, which is required and has no default (the cap is the app's to say, as for a `File`); a file larger than it is refused as
  "Must be at most …", whether `Run` read to the end or stopped early (what it did not read is read by the library, bounded by the limit of the body, so that the
  browser is answered and not reset). Only the kinds that the first bytes tell can be accepted (the images, PDF and any file), since the file is read once, by
  `Run`: JSON, CSV and text are told by all of the file, and are a `File`'s. Dropped: the same panel as a form with `Open`, `Commit` and `Discard`; a
  generic panel of the page's arguments; several files in one request (a result and a failure for each, and partial success); a progress bar and
  upload by script (below). The costs: a visitor that the Guard refuses has only the first 512 bytes of the file read, and a browser that was sending a
  large file may see the connection closed; a `Run` that fails after a partial write to a store leaves it for the app to clean up, which the library cannot,
  not knowing the store; and the browser's own load indicator is the only progress, since the input stays the control and the post is the browser's own
  (the earlier decision), which the script below reverses for this panel.

- **What is chosen beside the file is the panel's model: `FileUpload[M]`.** The first version had no inputs and was not generic, since a panel's type parameter is its loaded model and
  it had none; an app that moved to it needed a choice beside the file ("replace if it exists", a storage class, a folder) that was made before the file was sent, and a second step
  after the upload cannot be. So the panel has a model, the options, as a form has: `Load` gives the defaults (optional), `Fields` are the inputs, any accessor of a form with a `Store`
  and rules (a `File` among them is a compile error), and the type parameter is named `M` as on every other panel. They are lowered, bound (`bindFunc`) and drawn (`formField`) by the
  form's own machinery, and are an `ir.Form` with a placeholder Submit, which is what makes its fields inputs. The fields come before the file in the page, so the request sends them first:
  they are bound, and checked by their rules, before any of the file is read, a refusal answers like a table action's (a toast of the messages) without reading the file, and the options
  are `FileHandle.Options` for the Guard and `Run`. A field that arrives after the file is ignored. Dropped: only page arguments (a visitor cannot choose with them on the page that
  uploads); a fixed kind of extra input (a bool or a select) of the library's (it would decide what apps choose); and options that can be read after the upload (the choice cannot
  change what is already being written). The costs: **an upload with nothing to choose says `FileUpload[struct{}]` and `FileHandle[struct{}]`**, since Go cannot default a type
  parameter, a break from the version that was not generic; the Guard is asked after the options are bound, so a visitor it would refuse sees a field's message first when they post by
  hand without the fields; and the options are the visitor's word, which `Run` checks as it does anything else.

- **A file of no bytes is a file.** A part that has a filename is a file that was chosen, whatever it holds: a chooser that was left alone sends no filename, and a post with none is
  answered "Choose a file.", where the first version answered an empty file the same, which told a visitor who had sent a folder with `installer.yaml` in it, empty, to choose a file.
  Run is handed an empty file as any other, with a reader that is at its end, and an app that has no use for one says so in its own words; a panel that takes only some kinds says "This file
  is empty." and not that a kind is to be chosen. A `File` in a form, where an empty part is what a chooser that was left alone sends in some browsers, still takes it for nothing chosen.

- **A `FileHandle` says what the browser said, apart from what the library made safe.** `Name` is the base name, made safe, and is never a path; `Path` is the folder that a
  file was sent in (a visitor who chose a folder), made safe by a rule that never lets it leave the folder the app puts it in (both slashes separate, empty, `.` and `..` elements are
  dropped and a `..` is not followed, controls are taken out, elements and depth are bounded); `RawName` is the name exactly as sent, so that an app can tell the visitor that it
  changed; `DeclaredType` is the media type the browser said, without parameters, beside `ContentType`, which is what the first bytes hold, since the visitor often knows better
  what an object is (a `.json` file sniffs as `text/plain`). Go's `Part.FileName` applies `filepath.Base`, so the raw name is read from `Content-Disposition`. The costs: three
  more fields on a type every upload sees, two of them the visitor's word and to be trusted with nothing; and there is **no test helper** in the public API: the names that a test posts (`_view`
  and `file`) are documented as stable instead, which `httptest` and a few lines of `mime/multipart` can use.

- **A file is of a kind by what it holds.** `Accept` lists kinds (`FilePNG`, `FileJPEG`, `FileGIF`, `FileWebP`, `FileImage`, `FilePDF`,
  `FileJSON`, `FileCSV`, `FileText`, `FileAny`), and the server reads the first 512 bytes with `http.DetectContentType` for the
  binary kinds and the whole file for JSON (exactly one value, streamed), CSV and text (UTF-8, no NUL). The type that the browser
  sends and the file's extension are the visitor's, so they are a hint (`accept=`) and nothing else: a PDF named `.png` is a PDF. There
  is no SVG kind: SVG is XML that a browser runs, so an app that takes it says `FileAny` and owns the risk, and `FileText` does not take
  HTML or XML for the same reason.
- **An upload says what it is twice: a media type and a kind.** A `FileHandle` says what it is twice, and they are not one value:
  `ContentType` is a media type (`image/png`, `text/csv; …`, `application/octet-stream`), which is what to serve it as and
  cannot be a `FileKind`, since a file of no named kind has one too; `Kind` is the named kind it was found to be, for an app
  that takes several and wants to branch (`FileAny` for none, which only a field that takes any file lets in, and never
  `FileImage`, which is four kinds). It is the most specific of the kinds in `Accept` that the file is, by a fixed order
  (a fixed order of the library's: the images and the PDF, which exclude one another, then JSON, then CSV, then text, then any),
  and not the first listed, which would make what an upload is depend on how the app happened to write `Accept`; a JSON file is
  also text, and `42` is JSON and CSV. The order is the library's and is not API, since an app that wants another can say it
  with the kinds it lists. The cost: a CSV is any text that parses as records (a line of words is one), which sniffing cannot
  tell apart; a text file with a byte-order mark or in UTF-16 is not text; and `FileAny` knows only what was sniffed.

- **A `FileUpload` with script sends its files one at a time, with a progress bar, and the server answers each in HTML.** Several files, a folder, a result for each file
  and a progress bar are one feature, because they all need what a plain form post cannot do: a request for each file that script makes. So `upload.js`, linked only by a page
  that has a `FileUpload` and after `file.js`, takes over the form's submit: for each chosen file, in order, it sends the form's controls and then the file (with its
  folder in its name, which the server reads as `Path`) with an `XMLHttpRequest`, for the progress events that `fetch` has none of, to the form's own address, with the
  `X-Webui-View` header that a request for one panel's HTML carries. A POST with that header is answered with **HTML, never data**, and the status says how it went (below): one list item with the outcome's
  tone and text and, when the outcome goes somewhere, a link to it, written at the places where a flash and a redirect are, so every other post is unchanged. The script
  puts the item in the file's row as it is and reads nothing from it but that link, and whether a file went well is its status: when every file was a success and the last
  outcome went somewhere it follows the link, as a browser that was redirected would, and the panels around it (tables) are asked for again from the
  server by a `webui:changed` event that `enhance.js` answers, so that what was just sent is in them. A `Cancel` aborts the request in flight and marks the rest "Not
  sent". `Multiple` is the one option, and a folder is not a second: it adds `multiple` to the chooser (by script, never in the markup, so that without script a post
  never drops files that were chosen), a *Choose folder* button on a hidden `webkitdirectory` input, and the expansion of a folder that is dropped with
  `webkitGetAsEntry`. This **reverses "the input stays the control" for this panel**: its post, with script, is the script's request and not the browser's own form post,
  and the two are kept in step by sending the same controls in the same order; the post without script is still the browser's, and is what the server tests use. Dropped:
  several files in one request (a result for each, partial success, and no progress either); a JSON answer that the script would turn into markup (the server answers script with
  HTML, which the decisions log opens with); and a reload after the last file (it loses the results, and a refused file is the thing to read). The costs: a second way to send
  a form to keep in step with the first, for this panel only; a script of about 300 lines with no test harness, whose behaviour is checked in a browser by hand and its tokens by
  the tests; a progress bar per file and not of the whole queue; and a request for each file, which for hundreds of small files is slower than one.

- **A post that script makes is answered in HTML, for any panel, with the status of how it went.** The first version of the upload's answer was the upload's: a list item that
  any other post with the header would have been given with no place to go, a form that was refused was given the whole page, and the script told success from failure by the
  word in the item's tone. It is one contract now, for every panel. A post with `X-Webui-View` is answered with HTML and never with a redirect, a cookie or data: **an accepted
  action is the item with a 200** (a warning too: it was done), **a refused outcome, rule or file is the item with a 422** (understood, and refused), **a Guard's refusal is the item
  with a 403** (the visitor may not, which is not that what they sent was refused), **a failure is the item with a 500**, and a refused page Guard, a post from another site and an
  argument that did not parse are the item with their own statuses; **a form that was refused is the form**: the HTML of the panel, drawn again with what was typed and what was
  refused, and nothing round it, as a request for the panel is answered, with the 422. The item is `li.result` with `data-tone` for how to draw it, `.result-text` and, when the
  outcome goes somewhere, `a.result-next`: a link that is the next action, which the script follows and has not to know. So a script reads the status that HTTP has for it and the
  link that the HTML has, and never a tone, and an app's tone is for the eye. What the script still says itself is what only it can know: "Not sent." for a file that a *Cancel*
  stopped before it was sent, "Cancelled." and "The upload could not be completed." for a request that did not reach an answer, which have no response to be the server's words. The
  panel's form is told by plain attributes (`data-upload` marks it and `data-multiple` says that it takes several files), and not by JSON that the script parses. The costs: a
  status for each way it can go is more than a 200, and a script that sends a form (there is none yet) has the form's HTML to swap in and the item to read.

- **A link says whether it replaces its panel: `data-in-place`.** The script followed any link in a panel that led to the page's own path by replacing the panel,
  which it guessed from where the link led, so the markup of a link did not say what following it would do. The server declares it now, on the links that are the
  panel's own: the sort links of a column, the pager's buttons, a filter's *Clear*, the ways on from an empty table and a failed panel's *Try again*. The script follows
  those in place and every other link is a navigation, which is what a link is; it still refuses an address that is not this page's, since the panel is asked for at
  the same path. A panel that reloads says so with `aria-busy`, which the stylesheet draws as the rows pulsing and out of reach: the rows are the ones that were there
  (the script no longer builds a skeleton table, and a request that fails leaves them as they were). The search box's words are the page's own: *Searching…* is in a template that the
  server wrote beside the box, a search that could not be made is the server's fragment with a 500, and a request that got no answer at all says "The search could not
  be reached.", which is not that nothing matches. Left as it is, on purpose: the filter's submit still builds the address from its fields, dropping the empty ones, which
  a browser without script sends and the server tolerates. The costs: an attribute on each of those links, which a new kind of link has to remember; and no
  link that replaces its panel can be added without it, which is the point.

- **A file chooser has script for a drop, a picture and an early word, and the input stays the control.** `file.js`, linked only by a
  page that has a file to choose, as `phone.js` is for a number, puts the chooser in a drop zone and puts what is dropped in the input
  (`input.files = ...`, from a `DataTransfer` of the first file), so the request is the browser's own multipart post, which a `fetch` would
  have replaced with a second way to send a form to keep in step with the first. The picture of a chosen image is read with
  `FileReader.readAsDataURL`, and not `URL.createObjectURL`: the policy lets an image be `'self'` or `data:`, and a `blob:` address would
  have meant widening it for this.
- **The picture of a chosen image is a `data:` address, small, and never SVG.** Only PNG, JPEG, GIF and WebP are drawn, and only
  up to 4 MiB, since a data address is held in the page (SVG is a document that can run script, and is not drawn). The size and
  the kind are told to the script by the server in plain attributes of the input (`data-max-size`, `data-max-message`, `data-kind-message` and `data-image`, with the kinds in the input's own `accept`), in the words the server uses, through `setCustomValidity`, so
  the browser's own message appears and the form does not submit. The kind check is a hint: it goes by the type that the browser
  gives and the extension, and a file that has no type is not refused, since a wrong refusal here is worse than a right one
  late; the server is the check. The cost: a page of a form that a visitor may only read still links the script, which is the
  page's and is not asked per visitor, and has nothing to do; a drop of several files takes the first; and `accept=` now has the
  extensions as well as the media types, so that the script can tell a file by its name. A file that is chosen and not sent has a *Clear* button; the *Remove* of a stored file is a checkbox, which needs no script.

- **The stored picture is a thumbnail that the app made, and the full image is fetched only when it is clicked.** Showing the stored file
  as the picture at 32 pixels sent the visitor the whole image (a 4K photograph, on every load of the form) to show a few pixels of it.
  `FileInfo` has a `Thumbnail`, a path on this site, which the page shows (in the markup, so it needs no script) as a button that opens
  the file at full size in a native `<dialog>`, by an invoker command (`commandfor`, `command="show-modal"`), which is what `Confirm` does and so has the
  same costs: Chrome and Edge 135, Firefox 144 and Safari 26.2 without script, and `enhance.js` for an older browser. The full image is an `<img loading="lazy">` in
  the closed dialog, which has no box and so is not fetched until the dialog opens (measured: not loaded before the click, loaded after, with all script removed
  from the page). A background image on a placeholder was weighed: it defers the same way, since a closed dialog is not rendered, but it has no size of its own,
  so a 64px logo and a 4K photograph would fill the same box (a `contain` that enlarges the one and fits the other), no alt text, and the address in a style attribute.
  The image has its size, its alt and no inline style.
- **The library makes no thumbnail, and offers no helper for one.** The library keeps no files, so it cannot make the thumbnail itself: the app does, when its
  `Store` is handed the image, and serves it, and `FileInfo.Thumbnail` is only its address. Without one the form shows the name alone. Dropped: showing the file
  itself, which is what was wrong; the library keeping a thumbnail beside every upload, which is keeping files; a WebP reader, which is an image dependency
  for every program; **a package that makes the thumbnail for the app (`pkg/thumbnail`), which was in the API and is gone;** and **the library making the picture
  from a `FileInfo.Open` when the form is drawn, and keeping it in a bounded in-memory cache** (built, measured and removed). Measured in a browser, with a
  3.2 MB 4000x3000 JPEG: 3128 KB and 3193 ms at 9 Mbps shown as it is at 32 px, against 7 KB and 196 ms for the 64 px PNG; with a 19 KB logo the two are the same
  within the round trip. So the gain is for large images, and the price of the library making it was a cache that the library bounds, a route for the picture
  behind the page's `Guard`, and a key that trusts a `Version` that `Compile` cannot check (a `Version` that two files share shows one visitor's picture to another),
  with the whole file read again from the app's store whenever an entry is evicted, or the process restarts: derived state, in the library, for what an app that has
  large images can do once, when it keeps the file. The default for a `FileInfo` with no `Thumbnail` stays the name alone and not the full image shrunk, which is the
  3 MB download on every load that this entry began with. The cost: an app that wants a picture makes the small one and a route to serve it; there is no
  picture without one, which is the library's choice and not a gap; and the picture of a file that is chosen is made in the page, in a canvas, from a data: address
  of the whole file, which is held only as long as it takes to draw it, and read again when the dialog is opened.

- **A form that has a file is multipart, read after the page's Guard, once, into memory.** The form's `enctype` is `multipart/form-data` only when it has
  a file field, so no other form changes. The page's body limit is the sum of its files' `MaxSize` and the usual megabyte (the library sets no ceiling on a `MaxSize`: how large a file may be is the app's to say, and an early version that refused more than 256 MiB was dropped for that; the sum saturates at the largest size there is, so that an app that says "as large as it likes" for more than one file has no limit, and not a negative one), for a
  multipart body only; an urlencoded post to the same page keeps the usual one. The page's `Guard` runs before the body is parsed,
  so a visitor it refuses has nothing read from them, and a body over the limit is "That submission was too large." The body is read once, in
  order, with `MultipartReader`, and not `ParseMultipartForm`, which keeps a megabyte in memory and writes the rest to a temporary file: the values go to
  the form, and each file is read into memory (its first 512 bytes first, so that a file of the wrong kind is refused before the rest is held) and
  checked, so nothing of a submission is written to disk. A file that is refused is not held, and the rest of it is read and thrown away, since a
  browser that is not read to the end resets the connection and the visitor sees that instead of the reason; the other parts are still read, so the form
  is drawn again with what was typed. An action's own `Guard` runs after `Bind` (it is handed the model), so for a refused action the file has been received
  and is dropped with the request. The costs: memory for each upload that is arriving is up to its `MaxSize`, so the app sets one that it can hold
  for as many visitors as send at once; `_view` names the form that the files are of, so it must come before them, as the markup of the library has it, and a
  body that has it after is "not understood". A program that takes uploads sets `ReadTimeout`, which the demo does, since `ReadHeaderTimeout` does not bound a body.

- **A file is stored only when the whole submission is accepted.** `Bind` checks every field and applies each value that passed,
  but a file is the one value that is held back until nothing is refused: a form that another field refuses has stored no file, and
  shows the stored one again. A browser never fills a file chooser in, so the file that was chosen is lost either way; the field says
  "Choose the file again". Dropped: keeping the upload on the server between the two requests (state to expire, and to clean up
  behind a load balancer), which is what the 422 design avoids for everything else. `Required` is met by a stored file that is not
  being removed or a new one; a new file with a removal is a replacement. A `File` is a form input and a table column, and not a toolbar item: a toolbar shows values, and a file has only a name to show.

## Guards and refusals

- **Every state that stops a visitor is HTML with the way on in it.** The hypermedia audit found states that were a line of plain text or a message with nothing to follow, and each is
  now the page of the state with the links that the state offers, written by the server. A method an address does not take is a 405 in the shell, with what it does answer and a link to open
  it; a post from another site is a 403 in the shell with a link to the page (and a fragment of the same words for script); the 400 for an argument that did not parse says so and leads on to
  the page without its query, and no longer tells the visitor to edit an address; a 500 leads on to the same address, to try again; a page whose render failed so badly that no shell could be
  drawn is the smallest page of HTML with a link, not a line of text. A panel that failed has a *Try again* link to the page's address, and a table that shows nothing has the way on that the
  reason offers: *Go to the first page* when it is past its end, *Clear the filters* when some are set. A script's post that a page's Guard refused is answered with the refusal's words
  and its `Href` for any status, and not only for the 403. A breadcrumb parent and a form's *Cancel* and *Back* are asked of the Guard of the page they lead to, as a toolbar link and a row
  link are, so that none leads the visitor to a 403 that nothing on the page had said: a refused parent is its words and no link, and a way back that is refused is not drawn. A control that
  its Guard disabled gives its reason as text and not only as a tooltip on hover: the wrapper takes the keyboard focus (which shows the tooltip as hover does), and a screen reader reads
  "Not available: reason" after the button; and a form that is only read says why in its footer when its Guard said `Disabled`. Left as they are, on purpose: the pager's disabled *Previous*
  and *Next* stay drawn (the buttons keep their places, which "nothing moves under the pointer" asks for, and a disabled button is announced as one), and a source that does not know its
  total can still show a *Next* that leads to an empty page, which the table then says and leads on from. The costs: more markup in the states, and the in-process Guard check that a link
  asks is paid for each breadcrumb parent on every page that has one.



- **What a visitor may be told is a `Refusal`, a typed error with a status.** A `Guard`'s error was always a 403 with its text, and a
  `Load`'s was "Could not load" with the cause hidden, since either may name what a visitor should not see; so an app that
  wanted a 404 for a record that is not there, or a 401 with a link to set up a credential, had no way to say so. `NotFound`,
  `Unauthorized` and `Forbidden` make a `Refusal`, `WithLink(label, target)` gives it a link (the `Target` that `Open` builds, read
  inside `pkg/webui`, since it has no parts to read outside; not called `Then`, which on an `Outcome` redirects the user
  and here would only offer a link that they choose to follow), and it is found with `errors.As`, so a wrapped one counts.
- **A refusal is the page's status in a `Guard`, and is said in place in a panel.** A refusal is read where the page's `Guard`
  and the loads of a table, a form, a diff, a markdown and an editor are lowered, which is the one place a type assertion
  belongs. In a `Guard` the status is the page's, and the page draws the state of that status (the sidebar, the search and the
  links only ask whether there is an error, so they are unchanged, and a POST to a refused page is redirected to the page that
  says it, as before). In a panel's `Load` the page has its status by then (a page that streams has sent it), so the panel says
  the message and its link in place of "Could not load", and the page stays 200: said in the documentation and not hidden. A
  refusal is the visitor's matter and not the app's failure, so it is not logged; an error that is anything else is as it was.
  Not done: a status for a panel's refusal, which would make a page that has begun to be sent a lie, or buffering every page to
  be able to.

- Row actions are decided at render, per row, by the same `Guard` that authorises the POST. A bulk action's `Guard` receives the
  selection, which does not exist yet: it is asked of each row as a selection of one, and the button is drawn if it accepts any (see
  *A Guard's result decides how its control is drawn*).

- **A Guard's result decides how its control is drawn.** An action's `Guard` returns an error to refuse, and what the error is
  says the rest: an ordinary one leaves the control out; `webui.Disabled(message)` draws it disabled, with the message in a
  tooltip. Either way the same `Guard` refuses the POST, and for a request made by hand its message is the toast. It applies to a table's row
  actions, its bulk actions, a toolbar's buttons and a `Link` (which is left out when the page it leads to refuses the visitor, the way the
  sidebar leaves out an entry).
- **What was dropped beside the Guard's result, and what it costs.** Dropped: a field on `Action` (`HideWhenGuarded`,
  `DisabledMessage`) for what the `Guard` already knows, since a field is a second place to say it and cannot depend on the row;
  one rule for every control, hiding or disabling (hiding is right for a viewer who has no business with an editor's buttons,
  disabling for "Already granted", and no rule is right for both); and a separate "disabled when" condition on `Action`, which
  is the same `Guard` said again. The costs: a left-out control cannot be discovered, and its reason is seen only on a hand-made
  request or a refused page; a bulk `Guard` must accept a selection of one, and is called for each row of the window, for each
  bulk action, whenever the table is drawn, as a row action's is (a `RowClick` `Link` asks the destination page's `Guard` once
  for each row, which for a `Guard` that reads a database is a read for each); the column of row buttons is there when some row
  of the window has one, so it comes and goes between the pages of a table; a `Link` is left out whichever error the
  destination's `Guard` returns, since `Disabled` has no meaning for a page; a `RowClick` action that is refused leaves the row
  shown and doing nothing, since it has no button to leave out or to disable, whichever error says so; and a bulk action whose
  `Guard` refuses every row is disabled with the first message that was given, or left out if none was. The Save of a form is
  read-only for either (a form that cannot be sent would only invite typing). A `Guard` that panics is an application bug, which
  leaves the control out and is logged, since a page must not fail for it. A table with no row actions and no bulk action drawn
  has no form, no checkbox column and no bar, and a toolbar with nothing drawn is not there.

## Actions and outcomes

- `Run` says how it ended with an `Outcome`, by intent, not by assembling a
  toast and a status: `Success` and `Warning` are accepted (the action was done and
  the user is sent back, or on with `.Then(target)`), and differ in that a
  `Warning` says something to be aware of. `Failure` and `Reject` are not accepted
  (nothing was done): the form is shown again with what was typed kept, and they
  differ in that a `Failure` speaks for the whole form and a `Reject` for fields,
  by `webui.Field[Device](IP, "already in use")`, variadic. The toast, its colour
  and the status code follow from the constructor, and there is no default
  message: a zero `Outcome` is a quiet success. An `error` is for something the
  user cannot fix by editing the form, and shows only that something went wrong.
  `Outcome` stays non-generic by erasing the model inside `Reject`, so bulk
  actions do not inherit a meaningless `[]FieldError[[]Device]`.
- Pipeline: parse -> rules -> `Store` -> `Guard` -> `Run`. `Store` applies to a
  copy of the model `Load` returned, not a zero one, so read-only fields (an ID
  with no `Store`) are intact for `Guard` and `Run`. Parse failures
  short-circuit, so a form with both a malformed number and a duplicate value
  shows the parse error first and the duplicate only on the next submit.
- An accepted POST is answered with a `303`, so that a reload of the page it leaves the visitor on
  never sends it again (the browser would ask, and for an action that already ran, a yes
  would run it twice). Its toast rides a short-lived `HttpOnly` cookie. The same goes for what
  is not about the form's fields: an error in `Run`, an action `Guard` that refuses, a request
  that is not understood and a body that is too large each go back to the page with a toast, and
  a page `Guard` or argument error on a POST goes to the same address, whose GET draws the real 400
  or 403. The one exception is a cross-origin POST, which stays a plain 403: a forged request is
  never redirected. POSTs are checked with `http.CrossOriginProtection` (Fetch metadata and
  `Origin`); behind a proxy that rewrites `Host`, wrap the handler and allow the public origin.
- A refused form is answered with the page and a `422`, not redirected. A `Reject`, a `Failure` and
  a rule that the input fails mean that nothing was done, so a reload that sends the POST again
  does no harm, and the browser's own question about it is the right one. The response draws the
  form with the model as bound so far, the values as typed, the field messages and the toast, as
  the answer to the POST, so nothing is kept on the server or put in a cookie. Every other way to carry
  them across a redirect is a convention of its own, and was weighed and dropped: the address (it
  would put what was typed in history and logs), a cookie (it goes with every request to the mount, is
  limited to a few kilobytes while an editor takes 16 MiB, and sends what was typed to the server again
  and again), and a store on the server, which is what this replaced: it is per process, so behind a load balancer without stickiness the second request could reach another instance, it needed a bound and a timer, and it made a refusal show as a 303 in the metrics.
- **What a refused form that is not redirected costs.** The browser asks "send the form again?" when the page it answered with is reloaded,
  which is its standard behaviour for a response to a POST, and with script there is no workaround for it on purpose. A table
  action that is refused has no fields to draw again, so it keeps the redirect and a toast. A `Then` or a `Back` that leaves the
  form still takes the user there, with the message as a toast, and what was typed is not kept, as before.

- The re-render after a rejection must echo the raw submitted input, not the
  model value, or the user's bad input disappears and the form looks like it
  reset.

- **An action may ask first, with a native `<dialog>`.** `Action.Confirm` puts a question between the click and the
  request. A `<dialog>` opened by an invoker command (`commandfor`, `command="show-modal"`) needs no script, which is the rule
  for everything here, and gives focus handling, Escape, the top layer and a backdrop for free; the confirming button is
  a submit button inside the dialog, which sits in the form that the action's button was in, so the request is the one
  the button would have made, with its `_act` and nothing else new on the server. `window.confirm()` was weighed and
  dropped: it needs script, cannot be styled, and is blocked in some embeds. The costs, in the docs: invoker commands
  need Chrome and Edge 135, Firefox 144, Safari 26.2, so `enhance.js` adds a small click handler for an older browser, and an
  older one with no script cannot open the dialog, and so cannot do the action (it fails closed, which is the safe way; a page of its own to confirm on, reached by a link, was weighed in the hypermedia audit and dropped, since it would serve only a browser that is both without commands and without script, and would add a page for each confirming action and a way to carry a bulk selection in an address);
  a form whose Save asks is not submitted by Enter in a field, because Enter clicks the form's first submit button, which
  would be the one in the closed dialog, so a disabled one is put ahead of it; and it asks the visitor, not the server, so
  a hand-made request is not asked and a Guard is what refuses. A row action's dialog is named by the row's position and the
  action's, never the key, so nothing a row says is in an id. A `RowClick` action has no button and may not have one.

- **A job is followed by the panel that shows it, which says that it is not final, in the value its `Load` returns.** A button that starts something long
  was first thought of as an action result that says "ask me again" (a `RetryAfter`), which the client would answer by posting the same action again. That makes
  the action something that must be safe to repeat, a POST used for what a GET does, and a cookie that has to carry the form of the retry; it was dropped for
  the view saying it: the action only starts the job and returns `Success`, and the panel that shows the job returns `webui.Ready().RefreshAfter(d)` from its
  `Load` while it is not done.
  A `Load` now returns a `Loaded` beside the model, in place of the `error` it returned, as an action's `Run` returns an `Outcome`: `webui.Ready()`,
  `webui.Failed(err)` (a `Refusal` in it is still the visitor's to be told, and a failed load does not refresh), and `.RefreshAfter(d)`. The error was a
  native return value that could say only that it failed; a value of our own can say more as the library does, and `Loaded` is where the next thing a load can
  say goes without another break. It is the return of a loader's `Load`, `Form.Load`, `Diff.Load`, `Document.Load`, `Editor.Load`
  and `FileUpload.Load`, and of the rows that `SearchRows` takes, so that one function serves a table and its search. A source of options, an action's
  `Run` and an accessor's projection keep what they return. The panel (only its own, since panels are built at once and each has its own hint in the
  context) says so in its head and in `data-refresh-after`, the delay in whole seconds; with script `enhance.js` asks for that panel again after that time, with
  the header that asks for one panel, and replaces it, and the answer says so again or does not, which is what ends it. Without script the head says
  "Updating, reload in 5 s" and the visitor reloads. This is the standard polling idiom of hypermedia applications, and the loop that was wanted: the
  request that asks again can say it again. The delay is at least a second. The script waits while the tab is hidden and while focus is inside the panel,
  which a reader or someone typing would lose, and a failed request ends it with the panel as it was. The costs: every `Load` of every application is
  changed once (`return x, nil` is `return x, webui.Ready()`, and an error is `webui.Failed(err)`), where `return m, err` of a store no longer passes through
  as it is; the server is asked for as long as a page is open and visible (visitors × panels ÷ interval), with no cap of its own, so a `Load` that never stops
  saying it is a fault of the application; a panel with a form in it is replaced when nothing in it has focus, so it is for panels that show state; a
  a toolbar says it through a `Form` in it; and a job that no panel shows has nothing to poll, so the application adds one.

## Toolbar

- **A `Toolbar` is a row of controls for the page, with no type parameter, and its values are a `Form` that it loads.** It is a panel and not
  a panel (no frame), in a `Stack` with what it is for. It was `Toolbar[A]`, typed by the page's arguments, with the arguments handed to its `Action`s and
  `Link`s and read by its accessors, but a type parameter of a panel is the model that the panel's own `Load` fills and the panel then reads, and a toolbar had
  no `Load`: the arguments were passed through it, which is what `ArgsOf(ctx)` is for, and the values it showed were computed from them or from a global, with
  nothing to say that they were still changing. Now the buttons are the existing `Action[None]` and `Link[None, B]` (no `ToolbarAction`, no
  `ToolbarLink`: a button with no model has the empty one, and reads the page with `ArgsOf`), and the values are a plain `Form[M]` in the toolbar's item list,
  which already has a `Load`, fields and a title. The item list is a sealed interface, `ToolbarItem`, whose method takes `None`: `Action[M]`, `Link[M, B]`
  and `Form[M]` have such a method, and `Action[M]` and `Link[M, B]` match it only when `M` is `None`, so a button with a subject of its own does not
  compile (the accessors have no such method any more, so an accessor is not an item). The toolbar is the panel, and so what is refreshed: a `Form`'s
  `Load` returns `Loaded`, and the shortest `RefreshAfter` of the forms makes the toolbar `data-view` and `data-refresh-after`, without a note: a panel says "Updating…" in its head, but a toolbar's row has little room
  and an inline note moves what is in it, so a visitor without script is not told to reload one. A form in a toolbar is a group (`role="group"`, named by its `Title`, which is required), is read-only (no `Submit`),
  has no `Description` or `Help` of its own and no field that is multiline, secret or a file; the compile says so, with what to do. A form whose `Load` fails is
  its title and "Could not load" (or a refusal's words) in its place, and the rest of the toolbar stands, where a failed read of a select's options still
  fails the whole toolbar. The costs: every toolbar was changed once (the type parameter, the accessors, the subject of the buttons); a `Form` in a
  toolbar is a restricted use of a general type, checked when the app compiles; a slow `Load` holds the whole toolbar, as a panel's holds its panel; and
  the toolbar now has a `data-view`, so `syncPanels` asks for it again after a panel or tab moves, which also keeps the address its buttons post to right.
  Writable fields, a `Form`'s `Submit` drawn in the toolbar, are not here.

- **A toolbar shows values and has no inputs.** It once had inputs that wrote the page's arguments, and they were removed outright: an input that changes
  the page needed what a `Form` already is (a form and a request path of its own, a way of reporting a refused value, and script to apply it, or a
  button without), and a toolbar of values with no button still carried a form. What remains is what a toolbar is good for: buttons, links, and values to read. An accessor in a
  toolbar's `Form` is its label and its value as a read-only form field shows it; its `Store` is ignored, as a table ignores it, so
  the one accessor declaration serves a form, a table and a toolbar's form (a compile error for a `Store` there was weighed and dropped for that: it
  would have forced a second declaration of any accessor shared with a form). A page whose arguments the visitor sets is for a `Form` panel,
  or for links to the page with other arguments. The cost is that a page's argument that only a link sets, such as a window, cannot be
  chosen from the toolbar of the page. Because a value is only read, the accessors that cannot be a form's input (`Optional*`, `URL`) fit a toolbar's form too,
  computed from the model by their `Load`; `Secret`, `Multiline` and `File` are refused (nothing to read, one line of text, and an input).
  A toolbar with a button has one form, which posts the buttons, and one with only links and values has none.

- **A toolbar has two groups, `Left` and `Right`, and they are one row.** A gap between the groups takes what the page has
  to spare, so the right ones are at the right edge. When there is no room for every control in a row the gap goes and
  the controls flow from the left in rows, the left ones first, as one group; the right group does not wrap as a unit onto a line
  of its own. CSS cannot ask whether the content fits, so a few lines of script measure the controls as they are (their widths
  and the gaps between them, which do not depend on the layout, so the answer does not flip with it) against the toolbar's width, and
  set a class that removes the gap; the toolbar is watched as it resizes. Without script the gap stays, which wraps a little less
  well and works. Not done: a breakpoint in CSS, which would be right for the toolbars of one app only.

- **A toolbar's buttons post, as every action does.** The request names the toolbar and the position of the item, and
  the same step runs the `Guard` and the `Run` as for any action, so a button that the `Guard` refuses is left out or disabled with the reason, and the request is
  refused with it. A failure, or a reject, is a toast, as for a table action, since there are no fields to point at; a
  success returns to the address it was at, with the toast. Not done: buttons that take input of their own (a popover with fields over a new model),
  which `Form` on a page of its own already is, and which the toolbar's `Link` leads to. Also not done: a `Toolbar` field of
  `Table`, which would put the same items in a table's header beside its title.

## Tables, filters and view state

- Pagination and sorting are library-owned view state. A table always pages, 25
  rows a page unless its Loader's `PageSize` says, since one that listed every row would
  grow without bound, and every column of a `RowsLoader` is sortable and filterable (a `PagedLoader`'s lists say which
  columns are, see Accessors).
- **A table's rows come from a `Loader`, which is one of three kinds.** (They were three fields, `Rows`, `Load` and `Feed`, of which exactly one was to be set: a `Compile` check for "none" and for "more than one", which is a state the type could not say. A `Loader[M]` is a sealed interface, so a table has one source and cannot have two.) A `RowsLoader` returns every row and the library filters, sorts and pages them from the columns' own accessors, a number as a number and text
  as text, so a table over a slice has no query code at all. A `PagedLoader` is for a source that pages itself: it receives a `PagedQuery` and
  returns `PagedWindow{Items, Total}`, doing the work itself; `Total` below what has been shown means unknown. A `CursorLoader` is for a source
  that pages by a cursor: the rows come in the source's order, and it is handed the cursor and a page size and returns the rows
  and the next cursor. A cursor continues one sequence, so there is nothing for the library to filter: the table has no filters,
  only First page, Previous and Next, and says which rows it shows.

- **A feed sorts only the page in hand.** Its columns sort the page in hand and no more: the library orders the rows `Feed`
  returned, with the same comparison `Rows` uses, in the query that built the page, and the source is not told. The sort is view
  state in the address like any other, so Next and Previous keep it, and each page is ordered within itself; the sort link stays
  on the page, since the cursor is the way back to it, and the footer says "sorted within this page" so that the order is not
  mistaken for the sequence's. What this costs: a sort by a column does not find that column's smallest value in the sequence,
  only on the page, which is all a cursor can honestly offer; a source that can sort should be a `Load`. The export of a feed
  ignores the sort, since it is the sequence from its first page to its last. The address carries the cursor, the first row's
  number and the pages before, so nothing is kept on the server; Previous goes back as far as the address remembers (a bounded
  number of characters, the oldest forgotten first). It is a source of its own, not a mode of `Query`, so a table can never
  carry both a cursor and an offset. Exactly one of the three is set, which `Compile` checks. Setting a filter returns every
  table to its first page.

- Column filtering is library-owned view state, like sorting. Hovering a
  header shows a filter icon; it opens a form that is a plain GET, so it works
  without script. A column with a fixed set of options — a `Select`, whose options
  are the ones it lists, in that order — gets a multi-select of exactly those, a numeric
  column (`Int`, `Float`, `Slider`) or a moment (`Time`, `OptionalTime`) a minimum and a maximum, and every other
  column a text input.
- **What a `Load` is handed of the filters.** `Load` reads them through the accessors (see "A source is asked about a column by its accessor"): the options chosen, or the one text
  typed, or a `Bounds` (inclusive, either end optional). A number is
  compared as a number, never as text: "5" is not a way to ask for more than 5. A chosen option that is not an option, an empty
  text, a bound that is not a finite number and a column the table does not have never arrive, and a typed filter is cut at 200
  characters. A multi-select is repeated parameters (`devices.filter.status=a&devices.filter.status=b`), which is also what a
  form of checkboxes submits; a range is `devices.min.occurrences=300&devices.max.occurrences=500`. Nothing on the page sets its
  query arguments: they come from the address (a link, `Open`), and a `Toolbar` can show their values (a `Form` that reads them with `ArgsOf`) but not change them.

- A link inside a panel that changes only that panel's arguments
  fetches the *same URL* with an `X-Webui-View` header and replaces that panel;
  without script it is an ordinary navigation. The page `Guard` runs on every
  request, view ids are derived from the `View` tree by position, and
  framework parameters never touch the URL. `Vary: X-Webui-View` is set. After
  a panel moves, sibling panels that embed the old address are fetched again and
  forms keep what was typed (only their `action` is patched). After an action
  the whole page re-renders (a panel-level refresh after an action is not done).
- Transport parameters travel as headers, never in the URL; *view state* is in
  the URL, because it is what a copied address has to reproduce. The URL
  carries the page's arguments and the view state of its tables and tabs,
  headers carry read-side transport (`X-Webui-View`), form bodies carry
  write-side routing. View state is named `<id>.<param>` (`devices.offset`,
  `devices.sort`, `devices.desc`, `tabs.tab`), and an argument name may not
  contain `.`, so the two can never collide; `Compile` rejects one that does.
  An ID is a lower-case word, unique within its page (two pages may reuse one),
  and defaults to the component's title (a view's `ID` field sets it). Parameters for a panel the page does not
  have are ignored. Consequence: an iframe cannot set headers, so embedding a
  panel later needs its own path and a standalone document, rather than reusing
  the refresh mechanism.
- Why the library owns view state instead of the argument struct: the struct
  would have to carry `Offset`, `Sort`, `Descending` and `Tab` fields for the
  framework's benefit, and the table would name them by string. The cost is
  that nothing outside the panel can read or set that state — `Guard` and
  sibling panels cannot depend on the selected tab, and `Open` cannot link to a
  sorted table.
- `Rows` is filtered and sorted by the library from the accessors' own values (`internal/tablequery`); `Load` is the escape hatch. A column is named in the address by
  its `ID`, or by its `Label` lower-cased with dashes when it has none (see "A column, a tab and a
  view are named by an ID" below); `Compile` refuses two columns of one name.

- Export is the table's, and opt-in. `Table.Export` puts two links in the footer, CSV and
  JSON, that download every row the sort and filters keep. It is a declaration and not
  a default because it is a way to take all of the rows at once, and a table that
  does not say so offers nothing and ignores the parameter, as for any panel the page
  does not have. The address is the page's own with `<table>.export=csv|json`, so
  it runs the page's Guard like any request, and it never appears in the links of the
  page the visitor then sees. The parameter is read from the request and is not one
  of the table's view keys, which is what keeps it out of them.
- An export reuses the table's own `Load`, which is the one thing the library can rely
  on. `Rows` is asked for everything, with no limit. `Load` is asked for 500 rows at a
  time from `Offset` 0, with the table's sort and filters, until a window comes back
  empty or the `Total` is reached, or a cap of 100,000 rows.
- **A column, a tab and a view are named by an `ID`, and the label is only the default.** A column's sort, filter and range, a tab's selection and a view's state were spelled from its `Label` or `Title` (`devices.sort=last-seen`), so rewording a header, or translating it, moved every saved link that named it, and the only way to keep one was never to touch the text. Each column accessor, `Tab`, `Table`, `List`, `Cards` and `Calendar` now has an optional `ID`: one name on all of them, because the same idea under two names (it was first `Key` on a column and `ID` on a view) is a misuse waiting to happen, and not `Key`, which a table's rows already use for their own identity. The name says what it is, an identity that outlives the text, and not how the library shows it: that it is spelled into an address is the library's business. Left empty it is what it was, the slug of the label or title, so nothing that works changes. It is a string, so this is not a type that a compiler checks and it does not stop a typo; what it does is make the name independent of display text, which a source cannot do for itself, and `Compile` checks what a program cannot: an ID is spelled as `Slug` leaves a name (`args.ValidID`, which also has no `.`, the mark of view state), two columns or two tabs of one name are refused however they came by it, a label with nothing to spell needs an `ID`, and two views of a page with the same `ID` are refused, except in two panels of one `Tabs`, which are never on screen together. A name that an `ID` takes is kept out of the way of the ones that titles give, wherever on the page it is. The query is read by the same name (`keyOf`), so a source that asks `Status.Filter(q)` and the address agree by construction. This reverses the earlier "there is no key to declare": that held while a label was the only text a column had, and was wrong for a label that is translated.
- **A `Select` holds the type of value its field holds.** `Option.Value`, `Load`, `Store` and the filter that a source reads were `string`, so a status that was a type of its own (`type Status string`) was written once in the model and again in each option, and every read of a filter was a conversion by hand. `Select[M, V ~string]` and `Option[V]` carry the type: `Load func(M) []V`, `Store func(*M, []V)`, `Options []Option[V]`, `LoadOptions` and `Filter(q) []V` (a `Select[M, string]` is what every one was). The IR stays string-only, so the whole of the change is in `Select`'s own lowering and checks; `Accessor[M]` does not mention `V`, so a table's `Columns`, a `PagedLoader`'s `SortBy` and the rest are as they were. A `List` or `Cards` had a `Select[M]` as its `Badge`, which cannot be given a type parameter that they do not have, so its `Badge` is a `SelectLike[M]`: the interface that only a `Select` of any `V` satisfies, as `BoolLike` is for a `Bool` or an `OptionalBool`, and nil is no badge. What this does not do: an untyped constant converts to any type made of a string, so `Value: "oepn"` still compiles for a `Status`; what is caught is a `Load`, a `Store`, an `Options` or a `Filter` of the wrong type, and a value read back that needs no conversion. Nor can `Compile` know that `Load` returns only values among the options: it has no model to call it with, so that is checked when a form is submitted and in a source's own test.
- **A source is asked about a column by its accessor, and says which columns it handles.** A `PagedLoader` used to find its sort, filters and ranges in maps keyed by a column's `Label`, so a rename or a typo compiled and did nothing, and a column that the source forgot kept its sort link and its filter and did nothing (the demo's "Last seen" did, twice, until a missing key was found by hand). Both are now declared in types. `PagedQuery` keeps `Offset`, `Limit` and `Descending` and nothing keyed by text; the rest is read through the accessors that declared the columns: `q.SortedBy(LastSeen)`, `Status.Filter(q)` (the options chosen), `Name.Filter(q)` (the text typed), `Occurrences.Filter(q)` (`Bounds[int]`, whole numbers: 5.5 as a minimum is 6), `Rate.Filter(q)` (`Bounds[float64]`), `LastSeen.Filter(q)` (`Bounds[time.Time]` in UTC: a source is given moments, not the Unix seconds that the address holds). Each kind a table filters has a `Filter` of its own type, so a column is read as what it holds. `ColumnRef` is what `SortedBy` takes: any accessor, with no method of its own that a program can write. The column is found by the key the address names it by, which is why a table's labels cannot share one (`Compile` refuses them: the address's lower-case spelling, so "Last seen" and "last seen" clash). A `PagedLoader` also lists the columns that it handles in `SortBy` and `FilterBy`: the table has a sort link or a filter only for those, and the others lower as `NoSort`/`NoFilter` (so the address's sort or filter by one is ignored, as it already was for a column that leaves itself out), and `Compile` refuses an accessor that is not a column of the table, one listed twice, one that says `NoSort`/`NoFilter` already, and a list or cards given a loader that lists columns. A loader that lists none sorts and filters nothing. What `Compile` cannot see is a column that is listed and never read in `Load`: the source's own test is where that is found. A separate key for a column, apart from the label, was considered and not needed: renaming a label no longer breaks a source, and the address keeps its spelling. `PagedRange` is gone, and so are `Query.Sort`, `Query.Filters` and `Query.Ranges`; the library is not at v1.0.
- **An export stops a source that does not end.** A source that ignores `Offset` and has no `Total` would hand out its first
  batch for ever, so a batch that is the same as the one before it, row for row, ends it. It is the whole batch and not its
  first row that is compared: a table whose rows are not unique has batches that begin with equal rows, and cutting those short
  would drop data without a word. `Feed` is followed from the first page to the last, ending at a cursor seen twice. An export
  that may be incomplete says so in the page, not in a header that nothing reads: the table's footer says *cut at 100,000 rows* beside the export links whenever the table has more rows than the cap, or does not say how many it has (a note in the file would be data). It is a note of the table and not of the download, since a download is a link whose response the page never sees; a source that repeats itself is a fault of the source and is logged, and the table does not know of it. The whole file is built in memory before it is
  written: a failure half way could not change the status, and the cap bounds it.

- What a cell holds is decided once, for both files. CSV is the text the table shows, so
  it is what the person saw, except that a number is a number, an address is the address
  and not the words that link to it, and any other text that starts with `=`, `+`, `-`,
  `@`, a tab or a carriage return gets a quote before it, as spreadsheets run such a
  cell as a formula. A number is left alone, so that a negative one is not turned into
  text. The file starts with a byte order mark, which Excel needs to read it as UTF-8
  (a tool that does not want one has to strip it). JSON keeps the types: a number is a
  number, a moment is an RFC 3339 time in UTC or `null` when there is none, a `Select` is
  the list of its values (what the model stores, not what they say), and anything else is
  a string. A `Select` in CSV is the labels of its values joined by `; `, since that is
  what the cell shows and a comma in a quoted cell reads as a list of one. Its keys are the columns' labels, in the columns' order. Row actions,
  row links and the selection column are not columns and are not in the file.

## Search

- Search belongs to pages, not tables. A `Page` has a `Search`, handed the text and a
  limit, that returns `Hit`s: the arguments of that page that each result leads to, a
  title and a line beneath. It was a table's, which could be searched only with a `RowClick` to a `Link`, and a page with path arguments only while the visitor was on it. A hit is the thing and the page that shows it, so the
  question "who provides the results" has one answer, the page the result opens.

- Each hit is checked against the page it leads to, with the page's own `Guard` and the
  hit's arguments, so the search never offers what following it would refuse; the page's
  `Guard` is not asked with no arguments to decide whether to search at all, since
  one that looks the thing up refuses an empty id for the wrong reason. The
  search itself runs for every visitor, so one that is costly or private looks at the
  context. A search that fails or panics leaves that page out, and the rest answer.
  Results are grouped under the page's name in the navigation, or the entry it
  borrows from, which is what the visitor knows the page as.

- `SearchRows` is the in-memory case: it makes a `Search` from rows, a `Hit` builder and
  the fields to look in, so an app that lists its rows in a `Rows` table pays one
  declaration on the detail page and no query code, as it did with `Table.Search`.
  A table-level `Search` was removed and not kept beside it: two ways to say the same
  thing, with different limits, would have been the first thing a reader had to learn
  to choose between.

- **The search finds things, ranks them, and is only there when there is something to find.** It first also listed the app's own
  pages, filtered from the sidebar by script. That was dropped: the sidebar is already the list of pages, a search that lists
  it again puts every page above the things the visitor typed for, and an app with no `Search` had a box that could only
  filter the sidebar. Now the box is drawn only when some page has a `Search`, empty it shows nothing, and the results are those of
  the pages' Searches. They are ordered by `internal/rank`, one scale for every app, from the title (and the description, at 0.6):
  exact 1, a word that starts the title 0.95, a start 0.9, a word that ends it 0.85, an end 0.8, a word of its own 0.75, the start
  of a word 0.65, inside a word 0.4, characters in order with others between 0.2, and a floor of 0.05 for a result a source found for
  a reason neither shows. A clean match is above a sequence in the middle of a word, which is what a person typing means. The library
  scores and the source does not, so there is no `Hit.Score` to set wrong and a source that cannot rank (a database's `LIKE`)
  ranks like any other; a source with a relevance of its own cannot say so, which is the cost, and it is the one place an app
  would want a field. Results are grouped by page and the
  groups ordered by their best result, so the context that tells two things of one name apart stays, rather than one flat list.
  `SearchRows` ranks every row that matches before it keeps the limit, since the first rows that match are not the best.

- **The search asks every page at once, answers whole, and answers in HTML.** The pages' searches were asked one after the other under one
  shared deadline, so one slow search held the others back and the answer took the sum of them. Each page now runs on a goroutine of its own
  with its own deadline (two seconds), so the answer takes as long as the slowest, and a page that is late is left out and the rest answer.
  A deadline works through the context, so a `Search` that does not look at it would still block its goroutine; the answer no longer waits
  for it (the slot it writes to is buffered, and nothing it does after the request ends is logged), which is the cost of not trusting
  every `Search` to behave. Results are **not** streamed as each page answers: they would arrive in the order the pages happened to be
  fast, move under the pointer as they came, and the visitor would click the wrong one; the answer is sent once, ranked.
- **The search answers in HTML, with one renderer for the box and the page.** The same endpoint answers in HTML, not JSON: for
  script, which asks with the `X-Webui-View` header (named `search`, as a request for one panel is, and not with a parameter of the address; the answer varies by it and says so with `Vary`), the box's own list (the labels and the links, with `role="option"`), which it puts in the box; and
  without it, a page of results in the shell, with the sidebar and a breadcrumb, which is what the box's button submits to when
  there is no script to list the results as it is typed in. One renderer makes both, so they cannot disagree, and the script has
  no markup of its own to keep in step with the server's. The cost is that the script inserts server HTML (escaped by the
  template) where it used to build nodes from data. The box is a form, so without script it has a button, joined to its right
  edge as one control, and with script the button is hidden and Enter follows the highlighted result; while the next results are
  asked for, the last are dimmed and out of reach, and Enter then submits the form instead.

## Navigation and links

- A tab, with script, is read alone. Following one was a navigation to the same page with another `tabs.tab`, which read
  every panel of the page again though only the tab had changed. The click now asks for the `Tabs` alone, with the panel
  header a panel's refresh uses (`X-Webui-View`, the id of the `Tabs` in the form of a panel's, which the page carries
  as `data-tabs`), and the answer, the strip and the selected tab, replaces it; the address moves with
  `pushState`, and back and forward reload the page as they do for a panel. It is the page's own request, so the Guard
  runs and an id that names nothing is a 404. What it costs, and how it is paid:
    - the other panels' links, forms and the Refresh button carry the selection in their addresses, and a panel that
    moved has the panels around it asked for again (`settle`, which asks `syncPanels`): a panel that is read and has links
    that replace it is asked for and replaced, a form keeps what was typed and takes the action of the server's copy, and the strip
    of another set of `Tabs` is replaced (its panel is not). The script does not know how an address is made: an earlier version put
    the selection (`data-tabkey`, `tabs.tab`) right in place in every link, post form and filter of the page itself, which was
    the client writing the application's addresses, and it is gone with the attribute. The cost is a request for each panel
    that has such a link or form, where there was none, for the sake of the server writing every address;
  - a tab that has an editor or a diff is a plain navigation, since the language service and the files an editor is given
    are told to the page as it is made, from the panels it was made with, and a text with code in it is too when the page
    has no editor to colour it with; a tab that does not, and any answer that is not the `Tabs`, is the same, which is
    what the link was before. Moving the editor's configuration into the panel, so that a tab could bring its own editor, was
    weighed in the hypermedia audit and dropped: the editor script already mounts an editor that arrives in a swapped panel,
    but what the panel would need to bring (its stylesheet, a module script that script has to run, the worker of each language
    service, the context files, and language services that are switched on when an editor needs one and not when the page
    loads) is a rebuilt Monaco bundle and about a hundred and fifty lines of script that has no test harness, for a request
    that was a navigation anyway, and a navigation is what a link does, not a departure from hypermedia. The page's editor
    configuration stays one JSON data island in its head, which the script reads once, and the server owns what is in it;
  - a tab that was read is read again when it is chosen again: there is no cache, which is the app's.

- A page with no `Label` lights the entry of its nearest ancestor path (the longest
  proper prefix that is a page with a `Label`, never the root). There is no field to
  declare, because the breadcrumb already derives its parents the same way.
- A page with path arguments has entries through `Page.NavEntries`, a function of `ctx`
  that returns the arguments each entry opens and what it says. It is on the page and
  not on `Nav`, because the arguments are typed by the page and `Nav` is not generic.
  `Nav` still gives the icon and the section of all of them, and must have no label,
  since each entry has its own. It is loaded when a full page is drawn, for the visitor
  it is drawn for, and not kept between pages: what a sidebar lists is as likely to
  depend on who is looking as anything, and a cache the library cannot key would be
  wrong for someone. The price is paid on the way of every page, so it is bounded: a
  deadline of two seconds, the first fifty entries, and a panic or an error leaves the
  page drawn without them and logs the cause. A fragment (a refreshed panel), an asset
  and the search do not load it, since none of them draws the sidebar.
- An entry that lists several is left out when the page's `Guard` refuses the visitor
  with that entry's own arguments. The `Guard` is not asked with no arguments to decide
  for all of them, as it is for a page with one entry: a `Guard` that looks the thing up
  would refuse an empty name and hide every one.
- Which entry is lit is the one whose arguments fit the address best: its page is the one
  lit (the page itself or the page that borrows its place), and its path and query
  arguments are the ones in the address, with state that is not an argument (a table's
  sort, where the visitor came from) ignored. An argument the address lacks does not
  match, so a page that borrows the place lights the general entry, and an entry that
  needs a query argument only when the page carries the same one. When
  several fit, the one with the most arguments wins, so a general entry is not lit beside
  a more particular one.
- Sidebar entries whose page `Guard` refuses the visitor are left out; the `Guard` is asked with no arguments, as a visitor who opened the page bare would be. (A search result is checked with its own arguments: see Search.) The page still answers 403 to anyone who types the address. A `Guard` that panics
  when asked this way hides its entry like one that refuses, and the cause is logged
  with the page: the question is asked while every full page is drawn, the
  server-error page included, so a panic there would take down the page that
  reports the panic.
- Going back is the library's. A `Link` to a page that has a form adds the address of
  the page it is on, view state included, in the reserved parameter `webui.from`. It
  rides along through the form's own links, its re-render after a rejection and its
  POST, and a chain of pages unwinds one hop at a time, bounded so the address cannot
  grow without end. Without it Cancel goes to the breadcrumb parent and a save stays
  put. It is only ever followed when it is a path in the app, so it cannot become an
  open redirect. Expressing this as a hook the form implemented was tried and
  rejected: every link into the page had to remember to set it.
- The author can override where an outcome leaves the user, for every kind of outcome,
  with three methods that exclude each other. `Then(target)` goes to a page. `Back()`
  goes to where the user came from (else the breadcrumb parent, else stays), and
  `Stay()` stays. They exist for the cases the kind of outcome gets wrong: a `Failure`
  after which there is nothing to retry (the thing was deleted meanwhile) goes back,
  and a `Success` on a page the user goes on tuning stays. A `Failure` or `Reject` that
  goes back is not shown again, so what was typed is lost and a `Reject`'s messages
  are joined into the toast, as they already are for `Then`; the author chose to
  leave. `Stay` on a not-accepted outcome changes nothing, since keeping what was
  typed is what it does already. Cancel is navigation with no outcome to consult, so
  it always goes back.
- **The breadcrumb is derived from the path, and a page may say its own crumb.** A path has the value of an argument,
  such as an opaque id, and a person knows the thing by something else, its name. `Page.Crumb func(ctx, A) string` is
  asked for it, and not `Nav.Label`, which names an *entry* and stays refused on a page with arguments (an entry is one
  address). It names the page in its own last crumb, which is also the tab title, and as a parent in the trail of a page
  below it, where the arguments come from the path (`Decode`), so a parent whose arguments are not all in the path keeps
  the path's words, as it keeps its link. It is a function and not a field of the arguments because what it needs is
  loaded: it costs a call for each page drawn, so it has the deadline of `NavEntries` (two seconds, for the crumbs of a
  page together), and a failure, a panic or an empty answer falls back to the path's words and is logged, since a
  breadcrumb must not take a page down. It is not asked of a parent whose `Guard` refuses the visitor: what the Crumb
  knows is not theirs, and the page itself, when its Guard refuses, is drawn with the path's words. The cost is that
  the `Guard` runs once more for each page with a Crumb. A path that takes the rest, `{name...}`, has the segments for
  crumbs and may not have one (a parent above it may).

## Shell and theme

- **What script changes is said, and the focus is kept.** The audit found that a panel that was replaced (a sort, a page, a filter, a poll) dropped the focus to the page
  and said nothing, that a toast was in a live region that already held it when the page was drawn (which is not announced) and went after 3.4s including the
  ones about failures, that a refused form had the title of the page before it and no focus on what was refused, that the page's polling could not be stopped, that
  the upload's button was disabled while it held the focus and its live region was created hidden, and that the search's results were not counted aloud. Now the shell
  has an empty status region, `data-announce`, that script writes into ("Devices updated: 11–20 of 42"), the focus that was in a replaced panel goes to the new one's
  title, a panel that is replaced in the background is not from under someone typing in it, a toast is its own live region (an alert for a failure, a status for the rest) and
  is put in again once the page has loaded, a confirmation stays 8s and a warning or failure until dismissed, its dismiss control a button with script and the radio's
  label without, a refused form's title says so and the first refused control has `autofocus` (script moves it to the custom select that replaced the `<select>`, and a
  required one that was left empty says what is missing as an alert), the upload's focus goes to *Cancel* and back, its queue is out of sight and not hidden, the search says
  how many results it has in a status region, and a panel that polls has a *Pause* that stops it until *Resume*, and says when it finishes. The costs: a toast that stays
  must be dismissed, which is a step more than it was; the toolbar's polling has no pause, since the row has no room for the control (it is the one place a person cannot
  stop it); the toasts that come with a page are announced a moment after it loads, by being put in again, which moves them in the DOM; and without script nothing is
  announced, though nothing needs to be, since each action is a page.

- **A page has one h1, a way past the sidebar and the top bar, and landmarks for the readers who go by them.** The audit found no h1 (the page's name was only the breadcrumb and
  the title), no skip link (the sidebar, search and menus come before the content), a status bar outside every landmark, header cells with no `scope`, a column of
  "Dismiss" buttons that were the same button to a reader, a filter that was on and said nothing, a control whose help was in a popover that nothing referred to, and
  a state page title that was a paragraph. Now the shell holds an `h1` with the last crumb's label, hidden with `.sr-only` (the breadcrumb is where the page's name is
  seen, and a second, drawn, heading would repeat it; a panel is an h2, and a state page's title an h2 beneath it), a `Skip to content` link first in the body that
  leads to `main` (`tabindex="-1"` so that following it starts reading there), the status bar as a `footer` named *Page status* (the late half of a streamed bar is not
  a landmark of its own), `scope="col"` on every header cell and a word for the empty header of the selection column, a pager that is a `nav` named for its table,
  a row's buttons and selection box named by the text of its first cell, a filter that is on named *(on)*, the popover of a field's help and rules given an id that the
  input is `aria-describedby` (with the error after it), an upload result that says *Done*, *Warning* or *Failed* before its words, the confirm dialog an
  `alertdialog`, the theme button a `switch`, and a link that opens a tab saying so. The costs: the h1 is not seen, so a sighted reader does not have the page's name
  twice; the text of a row's first cell is long for a button's name when it is a long name (it is read, and not drawn); and markup that apps' own tests match changed
  (the state title, the status bar, the pager, the row buttons). Not done: a breadcrumb as an ordered list, a fixed label for the collapse button, and a focusable
  scrolling body for a table with nothing in it to tab to, which are small and wait for a reason.

- **A strip of tabs is named by its tabs, and a task box is named *Task*.** Axe found two navigations called *Views* on a page with two strips of tabs, and the boxes of a
  markdown task list with no name. A `Tabs` has no label to give (the API has no field for one, and a field for a landmark's name is a concept for the developer to
  remember), so the name is *Views* and the first three tab labels; two strips with the same first three labels still share a name, which is the cost. The
  box is named *Task* and not *Done* or *To do*, since a reader is told whether it is checked, and the item's text, which follows, is what it is about.

- **Controls are not enlarged to 24px for a pointer where they have the room WCAG 2.5.8 allows instead.** The accessibility audit counted the controls
  under 24px (a row's link, an information icon, the checkboxes, the header links, the splitter) and proposed a hit area for each. Measured with the icon font
  loaded and the script's classes on, axe-core finds only one that fails, a sortable header's link at phone width, 12px wide next to the filter button, and
  that is given a 24px minimum. The rest pass by the spacing exception (no other target within a 24px circle of them), which is conformance and not
  a workaround, and the dense look is the design (the density of the app), so they stay as they are. The cost: it holds only while they are not put
  closer together, so a new control beside one of them has to leave that room, and a touch screen has small targets that the rule allows. An earlier
  count of twenty-two came from running axe on pages whose icon font had not loaded, which shrinks every icon button; the method is to load it.

- **The app answers the visitor's display preferences, and its ordinary look keeps the quiet edge of a control.** There were no rules for `forced-colors`,
  `prefers-contrast` and only the spinners for `prefers-reduced-motion`, found by the accessibility audit (a checked checkbox was a background and vanished
  in Windows high contrast, a focus ring was a shadow with `outline: none`, the active tab and entry were fills). Now a forced-colors block draws what meant
  something with the system's colours or an outline, an outline that was none is a transparent one (drawn there and nowhere else), reduced motion stops
  animations and transitions and dims a busy panel in place of pulsing it, and `prefers-contrast: more` takes the edges and the quiet text up to full strength.
  Text that a reader needs moved from `--text-faint-color` (3.2 to 3.55:1) to `--text-muted-color`, and `--text-faint-color` is for decoration only, so the hierarchy of the greys stays.
  **The edge of a control is not raised by default.** It was tried, as `--control-border-color` at 3:1 for WCAG 1.4.11 (the quiet edge is 1.6:1), and it made the form
  fields hard to look at: the density of the app is its design. So the ordinary edge is the border's, `--control-border-strong-color` is what a visitor who asks for more
  contrast gets, and the ordinary look does not meet 1.4.11 for the edge of an input, a checkbox or the switch, which is the cost; what tells a person where a
  field is, besides its edge, is its label, its fill (`--field-color`, a step from the panel) and its position. A test holds the strong edge to 3:1 and the quiet text
  to 4.5:1 in both themes. Not checkable in the browser pane, and so not tried: forced colors and reduced motion themselves, which a run on Windows would be.

- No cross-document view transition. The shell's regions were named and the page opted in
  (`@view-transition { navigation: auto; }`), which cross-faded the content in 180ms. Its first frames are white, in dark mode too, because the browser shows its own default background while it makes the transition, which no rule of the page reaches: measured in Chrome 155, a white frame in about 3 of 8 navigations, and none with the transition skipped. Styles on the transition were tried, and none changed how often it came. The page that is on screen is held until the next has something to paint, as for any
  navigation, which does not flash, and a shell that is the same on every page does not appear to move. What it
  costs: the 180ms fade of the content, which the design had as the sign that the page moved. A browser that fixes the
  transition's first frames could have it back, with one rule and the names of the regions.

- The sidebar keeps its place when a link in it is followed. It is part of each page, so the next page draws it
  again at the top, and a link far down a long list would send the list back up. `prefs.js`, the script that
  runs before first paint, keeps how far the list was scrolled in `sessionStorage` when a page is left (`pagehide`)
  and puts it back as the sidebar is parsed, each time the parser adds to the document until the list is
  complete, so the first paint has it and a person who scrolls a page that is still arriving is not taken back.
  What it costs: a visitor without script has the list at the top as before (a script is what remembers it), the
  entry that is lit is not scrolled into view (the place is kept, not corrected), and one more value is kept on the
  device, for the life of the tab and no longer.

- The content keeps its place when a link goes to the same page: a tab, a sort, a filter or a page of a table is a
  whole-page navigation to the same path, and it would send a reader who had scrolled back to the top. `prefs.js`
  keeps `{path, top}` in `sessionStorage` when a page is left, and the next page puts `top` back only if its path is
  the same, as the content arrives (the same observer as the sidebar's, which stops at the first wheel, key, touch or
  click so that a page that is still being sent does not fight the reader, and at the end of the document). A link to
  another page starts at its top. What it costs: one more value on the device for the life of the tab, the path
  of the page it is for; and a page that is shorter than it was ends at its own end, as a scroll does.

- **An app has a sidebar when it declares a Navigation, and not otherwise.** The sidebar is drawn when `App.Navigation` has an entry (it was: when any page had a `Nav` entry, a `Label` or `NavEntries`). An app
  whose pages declare none has no list to draw: the page has the width, and the mark of the app leads the top bar (the first crumb is the brand's name, and leads where the sidebar's
  brand did). The theme, which was a labelled switch in the sidebar's foot, is an icon button after Refresh in every top bar, the sun in the dark theme and the moon in the light one: a
  top bar has no room for a labelled switch, and one control in one place is the same whether the app has a sidebar or not (the switch was dropped from the sidebar, and its script with it). It is the declaration that decides, so the author of the app has the choice, as with every other part of the
  design, and not an edge case of an app with one page (the README's first example has one page and an entry, and a sidebar). Dropped: a rule by the number of entries that a
  visitor may open (a page that changes shape with who is looking, and with the data that `NavEntries` returns, so an app would have a sidebar on one request and none on the next);
  a rule by the number of pages declared (a detail page with no entry would count); and a setting on `App` (the answer is a function of the entries, which the app already
  declares, and a flag would let it disagree with them). What it costs: the sidebar's guarantee that the structure of the application never disappears (`design.md`) now has an exception, which
  is the author's; a visitor whom every Guard refuses sees an empty list; the width a visitor chose for the sidebar is kept but does nothing in an app that has no sidebar; and the theme's
  icon says what a press brings and not what is on, which a reader of the switch's state (`aria-checked`) has and a sighted one reads from the page. Not done: the icon of the theme that is on (a
  sun in the light theme reads as "the sun is out" as easily as "press for the sun"), and a visitor's choice of three (light, dark, the system's), which the stored value cannot hold today.

- The sidebar is not narrowed to icons: there is no rail. It was built (a Collapse button in the footer, kept in `localStorage` as `webui.sidebar`, with a dash for each group, every entry of every section drawn whether the section was open or not, and the label's initial for an entry with no icon), and taken out: with a sidebar whose width a visitor drags, from 180px to 480px, and a drawer on a phone, a third width was a second way to do what the first does, with rules of its own in every part of the sidebar. The width is the one thing a visitor changes, and an entry with no icon holds the empty place of one, so that the labels line up. A stored `webui.sidebar` in a browser is left alone and read by nothing.
- **A moment is in UTC, and says so.** The default reading of a `Time` is `2026-10-09 11:27 UTC`: `<time class="moment" datetime="2026-10-09T11:27:00Z">` with the day, the clock and the zone in spans, which are drawn in two tones (the day and the zone in the second, the clock in the first, in figures of one width) and not broken at their spaces, so a column is at least as wide as its moments. A moment that an app words with a `Format` is theirs: it is left as it is, with the moment it stands for in its title, in UTC with its zone. A day alone has no zone to say. Not done: showing a moment in the visitor's zone, which was built (a click on a moment switched every one on the page, and the choice was kept in `localStorage`) and then taken out. A zone cannot be made to reach every moment: the text of a `Format` is made on the server, from a moment in UTC, and script cannot make it again; the filters and the pickers are in UTC, and what a visitor types in one must be what the server reads, and what the export holds must be the same on every machine; a calendar's grid is of days in UTC. A page in which some moments were in the visitor's zone and some in UTC would be worse than one in which all are in UTC, since a reader could not tell which was which, and the moments would no longer be comparable. The server would have to know the zone (a cookie that it reads, a time zone database in the binary, and a `Format` that is handed the visitor's time and not UTC), which is a different design. What it costs: a visitor far from UTC does the sum themselves, as they do for a log, and an app that wants a time in a zone of its own formats it in `Format`, which is handed UTC and may convert it.

- **The sidebar's width is the visitor's to change, with script.** Script adds a handle on the sidebar's edge, a window splitter
  (`role="separator"`, focusable): it is dragged with the pointer, moved 16px by the arrow keys (64px with Shift), set to its
  smallest or largest by Home and End, and reset to 240px by Enter or a double click. It is 180px to 480px, and no more than half the
  window. The width is a browser preference like the theme, in `localStorage` (`webui.sidebar.width`), so it is not in the address
  and not on the server, which has no visitor to keep it for. `prefs.js` puts it in the CSS variable `--sidebar-w` before the body is parsed,
  because every link is a whole page, and a sidebar that was drawn 240px wide and then moved would flash. Not done: a handle that is in the
  markup (it would do nothing without script, and every page's markup would change), a width kept in a cookie (it would ride
  every request), and a width in the address. What it costs: one more value in the browser (the README says so); a visitor without script
  has the width the stylesheet gives; a window that is narrower than the width it was chosen in holds it to what fits, which is not
  stored, so the wide one comes back with the window; and a width is for a browser, and not for a person on two.

- **A panel's head may carry the buttons and links that the app declares for the panel as a whole (`HeadActions`), on every kind of panel.** It reverses "no per-panel menu": what was refused was a menu, an overflow that hides controls and a concept the
  view tree does not have, and this is none of those: it is a declaration of the panel, drawn as written. Before it, a button for a panel as a whole had no place except a Toolbar beside it (a second, frameless panel), and the footers that some panels had (a table's pager, a form's Save)
  were the only controls a panel carried, each written by the kind. The items are those of a `Toolbar`, an `Action` or a `Link` of `None`, since a panel as a whole has no row to be the subject, so that one set of rules (Guard, Confirm, Role, what is posted and how the Guard decides what is drawn) holds for both and no
  third concept was added; a `Form` is not one (a panel's head has no room for values, and a form is a panel); an `Href` is not one either (a toolbar has none). The field is `HeadActions` and not `Actions` because a `Table` already has `Actions` for its rows. The buttons post in a form of their own at the head, as `head:<position>` with the panel's `_view`, before the dispatch on the panel's kind,
  so that every kind has them (a `Document` and a `Diff` take no other post), and a page whose only buttons are in a head takes posts. As any action does, it ends in a redirect and the page is drawn again with its outcome. The head's form is never inside the body's, so a `Form` or a `FileUpload` posts its own and the head's separately. Only the head: the foot is each kind's (the pager, Save, Show more), so an app has one place to look and the kinds keep their conventions. Not done: actions in the foot, a menu or overflow, a `Form` or an `Href` in the head,
  moving the refresh note or the export links into the head, and a head that is the app's own markup. What it costs: a phone's head takes a second row when it has controls, and a panel that has many controls is a Toolbar's work.
- **The navigation is one list on the app, and a page is a route.** `App.Navigation` is the sidebar and `App.Menu` the links behind the top bar's button, each a list of `NavItem`: a `NavPage` (a page whose path has no arguments, with a `Label` and an `Icon`), a `NavPages` (the entries of a page that has arguments, which was `Page.NavEntries`), a `NavURL` (an address, which was `ExternalLink`) and a `NavGroup` (a category, which was a `Section` string). The sidebar was the sum of the pages' `Nav` and of string matches on `Section`, with the icon and the order of a section in a third place (`App.Sections`) and the menu in a fourth (`ExternalLinks`, with its own `Section`); now it is read where it is written, in the order it is written, and a page says only what it is. `Link` and `Href` already name the row controls, and the entries are `Nav`-prefixed; `NavItem` is sealed like the other interfaces, and `NavPage.Page` is a `NavTarget` (a `Page` or a `PageID` of any argument type, refused when its path has arguments) because a page with query arguments only is still one address. A page in no entry lights its nearest ancestor's entry as before (now computed from the list), and a page's words in a breadcrumb, a search and a tab are those of its entry, the sidebar's first and then the menu's. A page is listed once in the sidebar (its highlight and its Guard are by path); it may be in the menu as well. A group holds entries and not groups (a compile error), and a `NavPages` is not allowed in the menu, which has no place for entries that are loaded. Not done: nesting, an ordering field on an entry (the list is the order), a `NavPage` of a page with path arguments, and the entries of a menu that are loaded. What it costs: a breaking change (`Page.Nav`, `Page.NavEntries`, `Nav`, `Nav.Section`, `App.Sections` and `App.ExternalLinks` are gone), and an entry is declared away from its page, so a page that is added needs its entry added to the list.
- **A `NavPages` loads the arguments of its page, and a `Label` names each.** It was `Entries func(ctx) ([]NavEntry[A], error)`, where `NavEntry[A]{Args, Label}` was a record of its own beside the page: the page already says what an address is (`A`), so a list of free-form entries said the same thing twice and let the loader decide, per entry, what an entry is. Now the `NavPages` names a page and `Load` returns that page's addresses (`[]A`), so what it lists is addresses of that page by construction; the words are `Label func(A) string`, required, because the page's `Crumb` is one name for a page and cannot tell apart the entries a query-argument page lists ("All devices", "Stockholm", "Stockholm GPUs"), and an address that `Label` gives no words is left out as an entry without a label was. `Load` returns `Loaded` as every other `Load` does (a failure is `Failed(err)`, which was the error), and a `RefreshAfter` in it is ignored: a sidebar has nothing to ask again. `NavEntry[A]` is removed, not aliased.

- **The library has no view for a page of the program's own, and no stylesheet for one.** `Embed` (a frame of a page the app serves) and `App.Styles` (a classless stylesheet so that page looks like the app) were built and removed before a release had them. A frame is a page of another technology inside this one: the user writes its HTML, CSS and JavaScript, its failures are the browser's and not a `Compile` error, and each refinement it asked for (a height, the theme, a spinner, a failed state, a `postMessage` protocol that would have to be kept) made it more a second framework than a view. A page of one's own is a route of the program beside the app's handler, and a `NavURL` opens it. The reasons, and the three questions a new feature is asked, are in `docs/AGENTS.md`, "Decided against".
- **The design's tokens are named by what they colour, and the stylesheet is made of parts.** `--text-color`, `--text-muted-color`, `--surface-color`, `--accent-color`, `--danger-color`, `--control-height`, and not `--text-2`, `--panel`, `--blue`, `--red`: the accent is blue until an app gives a `Theme`, and a name that says blue is wrong then. They were renamed everywhere (the stylesheets, the theme's declarations, the Monaco theme, the tests) in one change, with no alias. The stylesheet is `tokens.css`, `base.css`, `prose.css` and `app.css`, composed by `make assets`: the prose rules (headings, lists, links, quotes, code) are written once and put under `.md` where a marker in `app.css` is, so the cascade against `.md-code pre` is what it was, and esbuild flattens the nesting so the output is flat css. Markdown was checked pixel for pixel before and after.
- **A select with script is always an editable combobox, and its list is narrowed by what is typed, in the script alone.** The multi-select was a combobox in name: a `<div role=combobox>` that could only jump to the next option that began with the letter, so a list of a dozen tags or a few dozen regions could be scrolled and not searched. It is now a text input after the badges (the ARIA 1.2 editable combobox: `role=combobox`, `aria-autocomplete=list`, `aria-activedescendant`), which has the focus, and the field around it is a box that holds the badges and the input; typing hides the rows whose words do not contain it (in any case), the first of the rest is active, and a line that says so is read when none is. Enter ticks the active row (and takes back what was typed, for the next to be looked for in the whole list), Space is a space, Escape takes back what was typed and then closes, and Backspace on nothing typed takes back the last badge. A column's filter, which is a list of checkboxes, has a box above it that narrows it in the same way (and Enter in the box does not send the form that applies the filter); a checkbox that is hidden is still ticked or not, and sent as it was. It is **always** on, and not over a number of options, since a threshold is a number to choose and a select that is typeable only when it is long behaves two ways in one form, and not a field of `Select`, since every long list wants it and the type is not made larger for what the script can do alone. It is in the field itself and not in a box at the top of the popover, since that is where a person types into a combobox, and the input and the badges wrap together at a phone's width. All the options are already in the page, so nothing is asked of the server and nothing changes in `Select`, `LoadOptions` or the markup that the server draws; without script it is the browser's own `<select>`, which is searched by the browser's own typing. Not done: a value that is not among the options (still `Open`, above), and a search that the server does, for a list too long to put in the page (`LoadOptions` would be told what was typed, and the list asked for as it is typed, which for a field in a form needs somewhere to ask that does not replace the form with its unsaved values: a later change).
- **The things that open slide or fade in, in CSS alone, and close at once.** The sidebar's categories slide (`::details-content` with `interpolate-size`, 160ms), and menus and popovers fade in with a small drop, and dialogs fade in without one (120 to 160ms): a keyframe on the state that shows them, since the browser draws them when they open. It widens the rule that motion says only that something is happening, to "or where a thing that opened came from": a disclosure that snaps open and shut has no sense of what it opened from, and a short entry is the cheapest way to give it one. It costs no script and no markup, a browser that cannot do it draws the thing at once as before, and `prefers-reduced-motion` removes all of it (including the pseudo-elements that `*` does not reach). A dialog does not scale in: it was tried, and the browser suite could not click a button in it with script off (Playwright waits for a box that has stopped moving, and did not see this one stop), which says what a hand pressing it quickly would meet too. A dialog fades out as well as in (`@starting-style` and discrete transitions of `display` and `overlay`, so that it stays in the top layer while it goes), since it is the one thing that covers the page and a vanishing one is a jolt; a browser without them closes it at once. Not done: an exit for a menu, a filter or a description (they are small and under the pointer, and closing them at once is what says that they answered the pointer), an animation of a panel that is replaced in place, and any that plays on first paint. Toasts already rose on entry and fade out.
- **Only one category of the sidebar is open at a time, by the browser's own exclusive accordion.** Every category is a `<details name="nav">`: a name shared by `<details>` makes the browser shut the one that was open when another is opened, so the sidebar is as long as one category and the names of the others, with no script, no radio buttons hidden in the markup and nothing in `enhance.js`. It was first thought of as a hidden radio button for each category, which makes one open too, but a radio cannot be unchecked by a click and would need a "none" choice, a role and `aria-expanded` of its own, where `<details>` is a button to a reader already. The category that holds the page on screen is still open when the page is drawn (a page is listed once in the sidebar, so only one does), and the visitor can still shut the open one. A browser that does not know the attribute (before Chrome 120, Safari 17.2 and Firefox 130) keeps several open, which is what a `<details>` did before, so it costs nothing. Not done: remembering which one the visitor opened (still nothing is kept), and the same for the top bar's menu, whose groups are captions and not disclosures.
- **A section of the sidebar is a category that opens and shuts, with no script and no memory.** A section is a `<details>` (a `NavGroup` in `nav.templ`), whose `<summary>` holds the section's icon, its name and a chevron, and whose entries are under it, with no background of their own. It is open when it holds the entry on screen, and shut otherwise, decided by the server for each page, so what the visitor opens by hand is open until the next page. A disclosure is the page's own: it is a button to a reader, the keys of a button work, it works with script off, and there is nothing in `enhance.js`, nothing in the browser and no row in the README's storage section. The entries of no section stay as they were, drawn first, with no category. An app gives a section an icon and a place in `App.Sections` (a `NavSection` with a `Name` and an `Icon`, checked when it compiles: named, named once, an icon that there is, and in the icon font), and a section that it does not list works as before, without an icon, after the listed ones in the order each is first named. Not done: remembering what the visitor opened (a fifth value in the browser, for a category that is opened to look and shut by the next page), the category that holds the page being kept open (a visitor may shut it), nesting a category in a category, and an icon for a section by the first entry's. What it costs: a visitor who opened a category and followed a link finds it shut again; an app that grouped entries by a caption now has categories that a visitor must open; and the markup of the sidebar is no longer a flat list of links.

- **A form that can be saved is not left with changes without the visitor's say, with script.** A form that the viewer may save (a `Submit` that their Guard does not refuse) carries `data-warn-leave`, and `enhance.js` remembers what it would send when the page opened (`FormData`, without `_view`): if it is not that when the visitor leaves by a link, Back, a reload or a closed tab, the page asks with the browser's own `beforeunload` question, whose words a page cannot choose and which needs no markup, and so no setting, and is said to every kind of reader. A form is changed when what it would send is not what it was sent with, so a field that is changed back is no change, a file that is chosen is one, and a code editor is read from its textarea, which it keeps in step. Saving, and the form's own Cancel and Back, are the visitor leaving of their own accord and do not ask (for a second, in case a link is opened in another tab and leaves nothing). A form that is drawn again after a refusal, with what was typed, carries `data-edited`: what was typed is in that page and nowhere else, so it is a form with changes from the start. A form that the viewer may not save has neither, and a table's filters, the search and a toolbar are not forms in this sense (nothing in them is lost). Not done: a wording of the question (browsers ignore it), a dialog of the library's own for links inside the page (every link is a whole page, so the browser's covers it, and the panels that are fetched again do not leave), warning on a panel that is replaced while the form in it was changed (a form panel that polls is not guarded against its own refresh), and autosave or a draft kept in the browser (storage on the visitor's device, for what is a decision to leave). What it costs: a browser asks only of a visitor who has used the page (a reload with no touch of it leaves without asking, by the browsers' rule); a page with a `beforeunload` listener may not be kept for Back and Forward in some browsers; and a form restored by the browser after a reload with what was typed counts as changed, which is the case that it is for.

- **A column's width is the visitor's to change, with script, by the same handle as the sidebar's.** The header of each column of data (not the selection, and not the row actions) has a splitter at its edge, `role="separator"` and named "Resize <column> column", which is the sidebar's: one function (`splitter` in `enhance.js`) does the drag, the arrows (16px, 64 with Shift), Home and End and the reset (Enter, a double click), and each handle says only what its size is, its range and how it is kept. A column is 48px to 800px. Only the column that is changed changes: when a column has been given a width, every column is fixed at the width it has (measured, so the ones that were not given one follow the window each time the table is laid out) and the table is as wide as they all are, so a table wider than its panel scrolls there, as it always did, and what does not fit a cell is cut. What is kept is the widths that were given and nothing else, as a JSON object in `localStorage` (`webui.columns`), by the table's `data-sizes` (the page's path template and the table's place on it, not the address, so two addresses of a page share them), for the fifty tables set most recently, with the number of columns the table had: a table that has other columns now is not given them. Reset removes a column's width, and a table with none is as the server drew it. It is put back when the table is there, after the page and after a panel is fetched again, and not before the first paint (it is not the shape of the shell), so a table may be seen for a moment as the server drew it. A phone has no handles and keeps no widths: its tables are as wide as they are. Not done: a width in the address (a view preference does not belong in a link that is shared), the neighbour giving up the room (dragging one edge would move another column), and a handle that is in the markup (it would do nothing without script). What it costs: a fourth value in the browser (the README says so); a handle on every header is a tab stop each, so a table of ten columns is ten; and a width is for a browser, and not for a person on two.

- **A label that is wider than the sidebar is cut short with an ellipsis, and its whole is the title.** An entry, a section's caption
  and the brand are one line each (no wrapping, a cut with an ellipsis); the icon, and the initial that holds its place, keep their size. Dropped:
  wrapping, which makes rows of unequal height, so that a list jumps as entries come and go; and a wider sidebar, which is the visitor's
  to choose (see the width, above). The cost: the end of a long label is read only through the tooltip, which needs a pointer or focus, and two labels that
  start alike look alike.
- **A popover is moved back into view by script, and without script opens where the stylesheet puts it.** The popover of a description opens to
  the right of its icon and below it, and the reason of a control that a Guard disabled is centred above the control. When one opens, script
  measures it and moves it left, above or below, inside the window less the 26px status bar and the visible part of each box that scrolls or
  clips and holds it, whose scrollbar is not part of it: what is outside such a box is cut off however much room the window has. A reason that
  has no room above (the first row of a table, whose header is over it, or a toolbar) opens below, and the cell that holds it is raised over
  the next row's buttons. Dropped: a placement in CSS alone (anchor positioning is not in every browser, and cannot see a clipping parent), and a popover in
  the top layer, which needs script to open and so would be script-only. The cost: without script a popover near an edge, or the first row's reason in a
  table, is cut off; and the height of a reason is estimated from its text, not measured.
- **An icon is a value that gives its drawing, and is drawn from a file of the app's own icons.** `Icon: "house"` was a string checked against a list of two thousand names at `Compile`, drawn with a font that the library cut for each app. It is `Icon: fontawesome.House`: `webui` owns the interface (`webui.Icon`, with a `Symbol` of an ID, a box and an outline), and a set of icons is a package whose values implement it (`pkg/icon/fontawesome`, generated from Font Awesome's SVGs). A typo is a compile error in the program; another icon set is another package; an app's own picture is `Brand.Logo`, and not an `Icon`. `Icon` is sealed: its method returns `icon.Symbol` of `internal/icon`, a type that no program outside this module can name, so none can implement it (the way protobuf-go seals its messages), and the interface can change without a break. It was open first, on the ground that an icon gives typed data that `Compile` checks and not HTML or CSS; nobody implemented it, and an open interface is a promise to keep. An opaque struct with a constructor would have sealed it too, but every one of the set's icons would then be a call that runs at start-up and so is linked whether a program names it or not, which is what the values of the set avoid. `Symbol` and `ViewBox` left the public API with it, and the outline is `SVGPath`. The app serves one SVG file with the icons that it names, and each entry refers to its symbol in it by ID: the outline in every page nearly doubled the page's compressed size (+71% to +132%, measured), and the reference costs 50 to 80 bytes (see `docs/AGENTS.md`, "Decided against"). The library's own 19 icons are in the same file (as `webui-` and a name, in the request's context as an `IconSet`), so there is no font: the font, its stylesheet, the vendored font library that cut it and the 150 KB of the whole font in every binary are gone, a page is a few bytes smaller, and first load is one request where it was three. The roles that the library draws are one internal list (`IconName`, 20 roles over 19 glyphs); making them an `App.Icons` is one additive field, and is not done (see `docs/AGENTS.md`, "Decided against").

- **A theme is a few colours, and may be a whole look.** The renderer derives the rest per mode with `color-mix`,
  because one colour cannot be right on both a dark and a light surface. The surfaces and the text were not themeable for that reason (the mode is the
  viewer's choice), which made the library's look the one look: six dashboards in six colours were one dashboard with a stripe. The rule is now narrower, and
  says what it was for: **a colour for the surfaces is one colour, so it is given for the mode it is for**. `Theme` keeps its four colours, which are those of both modes, and gains `Light` and `Dark`, each a
  `ModeColors`: a `Canvas`, the background in that mode, from which the panels, the borders and the text are derived by the same relations the design's own palettes have (`internal/theme`), and an `Accent`, `OK`, `Warning` or `Critical` that wins
  over the shared one in that mode. The viewer still chooses between the modes, with the button and the system's choice as before: an app gives its look in each, and does not take the choice. What it costs: a derived palette is a fixed recipe, so a canvas that the recipe does not suit is refused and is not tuned; the design's own palette is in the stylesheet and in Go (`theme.Base`), which a test keeps equal; a
  mode's own colour is one more place a colour can come from, so a problem names the field that gave it (`Accent`, `Light.Accent`); and **`Compile` now refuses a colour that cannot be read**. An accent
  that cannot carry a white label (`#2f9e8f`, 3.3:1, which the README had as its example) was accepted before and drew a button whose label was out of sight; it is an error that names the
  field, the pair and what to change. Not done: **presets** (built first, as six `Theme` values with a look in each mode, and dropped: each is a look that the library would have to keep readable, and the more it ships the more there is to maintain for accessibility; an app that wants one declares it, and `Compile` holds it to the same numbers), a theme picker for the viewer (the storage the README lists would grow by a value, and the buttons of an app are the app's), **pinning an app to one mode** (it was built first and dropped: it took the choice from the
  viewer, and an app that wants one mode can give a `Canvas` for it and leave the other to the design), a recipe that tunes the colours it is given (the author would not know what was drawn), and any surface token as a field of its own (there are twelve, and they are not independent).

## Assets and transport

- The framework's routes (`/_webui/...`) are a `ServeMux` of their own, and `Handler`
  sends to it what is under that directory and everything else to the pages' mux. On
  one mux, a page such as `/{key}/info` and the asset route `/_webui/{file}` both match
  `/_webui/info` with neither more specific, which `ServeMux` refuses by panicking when
  the app is built, so no page could begin with a placeholder. The directory is
  reserved (no page path may start with it), so a placeholder never captures it: a
  request under `/_webui` is the framework's or a 404, never a page. What it costs: one
  more mux and a prefix check per request. Two pages whose paths cross
  (`/{a}/x` and `/y/{b}`) still conflict, as `ServeMux` defines it, and Compile now
  reports that as an error naming both, instead of the router's panic.
- Every asset is served under a name with a short hash of its contents before the
  extension (`app.410f9909.css`), found by pages through `Renderer.AssetHref`. The
  address changes when, and only when, the file does, so it is cached for a year as
  `immutable` and never revalidated. The icon stylesheet names the font by its
  hashed name, so the font is hashed first. An unversioned address is a 404: pages
  are `no-store`, so no cached page names an old one.
- Text assets are compressed once, with gzip at the best level, when the app is
  built, and served with their own validator (`"<hash>-gzip"`) and `Vary:
  Accept-Encoding`. Pages and the search are built per request, so they are
  compressed by a middleware when the client accepts it, deciding from the content
  type when the status is written. Images and fonts are left alone, as they are
  compressed already. There is no CSRF token in a page, so compressing HTML does not
  expose one.
- A page with a panel that is slow is sent as it is built. The panels of a layout load at the same time, and each
  is a component that waits for its own load when the layout draws it, so a layout draws its markup, then each panel
  in order. A page waits 50 ms (`streamAfter`) for all of them: if they are done, it is drawn into a buffer and sent
  in one piece, exactly as it has always been (the same bytes, a real status if something fails, one write, no
  flush). If one is not, the status and the headers are sent with the sidebar and the panels that are ready, flushed
  through the compression and the writers that wrap the response, and then each panel as it is done, in the order
  the page has them. The sidebar's own inputs (which entries the visitor may not open, where the brand leads, the
  entries that pages list) are asked for at the same time as the panels, so the first byte waits for the slowest of
  them and not for their sum. In order means no placeholders, no template and no script: it works with script off
  and on a first visit, and a layout inside a layout streams with no change to either.
- **What a page that is sent as it is built costs.** A slow panel holds back the ready ones after it, which is no slower than a page that is not sent
  early; the page shifts as panels arrive; the script (`enhance.js`, deferred) runs when the document ends, so the search waits
  for the last panel. A reverse proxy that buffers a response only costs the gain (`X-Accel-Buffering: no` asks nginx not to).
  What the status is, is decided before the first byte, so a Guard that refuses is still a 403; after it a panel that panics or
  cannot be built is drawn as a panel that could not load, and logged, where it would have been a 500. A page whose head depends
  on its panels (an editor, a diff or a Document links its script and stylesheet) and a HEAD request are built whole. The
  `Server-Timing` header says how long the first of the page took; the status bar, drawn last, says how long
  all of it did.

## The status bar

- The bar says how the page came to be: the server's render time, the delivery time after it (the network, the assets and the browser) and, without script only, when the HTML was built, in the HTML of a page, and in the elements that follow a panel's answer (see below), with the standard `Server-Timing` header on every response so the browser's own tools read the same number. There is no header of the framework's for it: a panel that is fetched again ends with a hidden element holding the two elements of the bar that it replaces, each saying which (`data-replaces="[data-build]"`, a selector), and the script that put the panel in its place puts them in theirs, which is all it knows of it. The cost is a few hundred bytes with every panel. The render time is measured from the request's arrival at the app to the moment the document is rendered, so it includes the application's loaders and not the writing of the response.
- **JS off** is a `<noscript>` badge, so it is there exactly when script is off and costs
  nothing otherwise. It says what degrades, in its title.
- **stale page** is a guess, and says so. The badge is hidden unless the page looks stale, and its title says why. A page is built for each request and sent
  `no-store`, so one whose build time is more than 15 seconds before it was opened was
  probably not built for that request: a cache, a proxy or a DNS answer put a copy between
  the server and the viewer. The browser cache is detected from Navigation Timing (a
  transfer of zero bytes that is not a reload), and a page restored from the back-forward
  cache says so. What it costs: the comparison is between the server's clock and the viewer's,
  so a computer whose clock is a minute off shows the badge on every page, and one that is behind is never told; the title of the badge says this. A way to know without trusting
  either clock would need a round trip to ask the server the time, which the bar is not worth.
  The build time is in the page, and not taken from the `Date` header, which the script
  cannot read for the document and which is whole seconds.

## Code editors

- `Editor` and `Diff` are Monaco, the editor of VS Code, which a program imports to have:
  `import _ "github.com/Olian04/webui/pkg/codeeditor"`. The editor was always embedded, on the
  reasoning that about 5 MB of assets is little next to what a Go binary weighs; but it is
  carried by every program that imports the library, whether or not it has an editor or a diff
  (measured: a program of one empty page is 20.6 MB with it and 15.4 MB without, a quarter), and
  a program that does not need it should not pay for it. It is opt-in the way the language services
  already were: the base files are embedded by `pkg/codeeditor`, which registers them from `init`, and
  the services import it, so a program that imports `pkg/codeeditor/json` has the editor and one import
  is enough. An app that has an `Editor` or a `Diff` and no editor is a `Compile` error
  with the import as the fix, and not a plain text box, which is what the page falls back to
  without script: that is for a visitor with no script, and a program that forgot the import
  would not know why its editor never highlights. What it costs: one import line for the
  programs that have an editor or a diff, and a refusal at compile time for those that forgot.
  The build writes the base to `pkg/codeeditor/editor` (it was `internal/render/assets/monaco`).
  A page that has no editor never links the files, so the cost of having them is the binary's and not the page's. Syntax
  highlighting is built for every language Monaco has, and a `Language` constant is
  generated for each, in `pkg/lang` (`lang.Go`, `lang.JSON`; they were in `pkg/codeeditor/lang`, see "`Language` is an integer in `pkg/lang`"), so an unknown language is refused when the app is compiled
  instead of an editor that silently shows plain text.
- The bundle is built from Monaco's ESM package with esbuild, with a chunk for each
  language that is loaded when it is first used, and not from the AMD build: the AMD
  build makes its workers from a `blob:` URL, which a strict content security policy
  refuses. Workers are same-origin files under `_webui/monaco`, so the existing
  policy is enough and nothing is loosened for it. The output is committed so that
  `go get` needs no node.
- A language service is a worker, and Monaco has four: JSON, CSS (and SCSS and
  Less), HTML (and Handlebars and Razor) and TypeScript (and JavaScript). A service
  is an opt-in import of its own package, because TypeScript alone is 6.7 MB.
  Without the import the editor switches that language's features off, and so
  highlights and nothing more: it degrades, it does not fail.
- A service goes only to an editor that can be edited, by the visitor who sees it.
  This is decided on the server from the same Guard that gates the Save button, so
  a viewer never downloads a service, and the page never carries one for text that
  cannot change.
- `Editor.Context` is the one place the service is configured: an `fs.FS` with a
  directory for each language (`typescript/`, `javascript/`, `json/`), read at compile
  time, so a mistake in the folder is a compile error and an option the editor would
  ignore is refused, not accepted and dropped. Decided against a field for each thing
  (`Schema`, `Compiler`, ...): it is an escape hatch for power users and adds nothing to
  what the others see. `tsconfig.json` is the format for the options because people
  already have one; only `compilerOptions` is read, and the enum options are sent as
  TypeScript's numbers, since Monaco's own enums stop at ES2020 and Node module
  resolution. The folder has no size limit: it is the author's own embedded code.
- The context files are **locked assets**. They are served from
  `/_webui/code/<hash>.<ext>?k=<key>` and a page is handed the addresses, with their keys,
  only when the visitor may edit the editor (the same Guard as the Save button). The hash
  names the file, so the browser keeps it as `private, immutable`; the key is
  `HMAC-SHA256(secret, name)`, so one file's key opens no other and nothing is stored for
  keys. A wrong or missing key is a 404, so existence is not confirmed.
- **What locking the context files costs, both ways.** Compared with inline in the page, it gives caching and a response that
  does not carry a library's types on every load, and it gives up: the key is one bearer value for every visitor and for the
  life of the process, so anyone given an address (a pasted link, an access log, since the key is in the query) can fetch that
  file until the process restarts, and a visitor who loses edit rights keeps it until then. Compared with the files being
  public, it keeps types that a person would not publish from being read by anyone who guesses a hash. The secret is random per
  process (`App.Secret` overrides it): with several instances and no shared secret, a page drawn by one hands an address that
  another rejects with a 404, and the editor then runs without its context. The library's own assets, and the logo and favicons,
  stay public: they are needed before any editor page, so a key would be handed to every visitor and protect nothing. The
  handler is written so that another user-supplied asset can be locked the same way.

- An `Editor` is lowered to the same node as a `Form` with one field, so loading,
  rules, the Guard, rejection and echo are the one pipeline and not a second one.
  Its body limit is raised (16 MiB) on pages that have an editor only, since a
  text is the one field that is expected to be large.
- Without script the editor is a `textarea`, the viewer a `pre`, and a `Diff` a
  unified diff that the server makes. The script mounts Monaco over them and keeps
  the `textarea` as the editor has it, so the form posts as it always did.
- The editor is used from the keyboard as well as it can be, and what it cannot be is said. Esc then Tab
  leaves it (Monaco's own Ctrl+M does too, for every editor on the page, and says nothing), and the line
  under it says so, for everyone and not only for those who would look for it. The costs: Esc does not leave
  the editor while a selection, a list of suggestions or the find box could use it, so a reader may press it
  twice; the hint takes a line of height from every editable editor; Cmd+K and Ctrl+K are not the search
  inside an editor, where they are Monaco's (a reader leaves the editor first); and Cmd+S presses the
  form's button, so with no button offered (a Guard) it does nothing, where it used to send the form past it. The
  required message is made in the page, with the textarea hidden, as the required select's is, and the
  server asks as well.

## Document (the Markdown panel, renamed)

- `Document` is a panel (it was `Markdown` until the name was given to the accessor that is read as markdown) that reads one text of a model, with an accessor as `Diff` has
  one, and has no Store: editing a text is an `Editor`'s job. It is rendered on the
  server, by goldmark (CommonMark and GitHub's extensions), so it needs no script and
  its markup is the same on every request.
- The text is data, not markup the application wrote, so it is held to what any
  other text of the model is. Raw HTML is never rendered, which is goldmark's default
  and is not switched off. A link goes only to an http or https address, a mailto, or
  a path in the application; anything else keeps its words and loses its link. Links
  to other sites open in a tab of their own with `noopener`.
- A path in a link, `/device/dev_1`, is an address in the application, and the text
  cannot know where the application is mounted, so the renderer puts `Compile`'s
  prefix in front of it and leaves it in the same tab. This is the only kind of
  relative link there is: `device`, `../x` and `#section` would be read against
  whatever page the text happens to be on, so they are not links. A path is not
  checked against the pages, since the text is only known when it is loaded; one that
  is no page is the application's own not-found page. `//host` and `/\host` are
  other sites to a browser, and are refused.
- An image is a link to the picture, named by its alt text, unless its origin is one
  the author trusts. The content security policy refuses a picture from another site,
  so drawing one would only show a broken icon, and a picture is how a text makes the
  visitor's browser fetch from a server of the text's choosing. `TrustedOrigins` is
  the author's way to say that a server is theirs, or one they answer for.
- A trusted origin is exact: `https://host` with a port only when it is not 443, in
  ASCII, and nothing else. No wildcard (a `*.example.com` trusts every site anyone can
  create there), no path, no user, no `http`. The list goes into a header, so an entry
  with a space, a `;`, a comma or a quote is a compile error, and the renderer writes
  the checked address out again rather than the text it was given. A picture is
  compared as a parsed origin, never as a string prefix: `cdn.example.com.evil.example`,
  `cdn.example.com@evil.example`, a backslash, a protocol-relative address and a
  subdomain are all other origins and stay links.
- The policy is set per page, at compile time, from the origins of the Document panels and of the lists of items (`List`, `Cards`)
  the page declares, tabs that are not selected included. It is not computed while a
  request is served: the header is written before the body is built, and a panel
  refresh is a fetch inside a document that already has its policy. A page whose
  Document names no origin has the library's policy byte for byte, and so has every
  other page. Links get no such treatment: they were never behind a warning page, so
  a trusted origin changes nothing about them, and the library does not have an
  interstitial for untrusted links.
- Code blocks are coloured on the server, by chroma, built in. A fence that names a language
  is drawn with an element for each token, so the colour is in the first paint, needs no
  script, and needs no editor in the program. This replaced colouring in the browser by Monaco,
  which was plain until the script and the editor had loaded (6.4 MB of binary and about 1 MB
  to download, for a colour), and was plain for good in a program that did not import
  the editor. Chosen over keeping Monaco as the one highlighter: the owner wanted colour without script
  and on the first paint. Monaco stays for `Editor` and `Diff`; there is one highlighter for each surface and no fallback
  chain between them.
  - Chroma writes class names only. The colours are tokens in `tokens.css` (`--code-*-color`),
    in the three places a theme is written, and Monaco's own `vs` and `vs-dark` values, with
    the dark comment and regexp of the editor's theme, so a language is nearly the same colour
    here and in the editor. A contrast test holds each at 4.5:1 on the block's field. No chroma
    style is linked (74 styles are 7 ms and 1.9 MB at start-up, for colours that are not used).
  - A language is found by name or alias, ignoring case, in a table built once. Chroma's own
    `lexers.Get` falls back for an unknown name to matching it as a file name against every
    lexer, 8 ms for each such fence; the table makes a miss 7 µs. A fence with no language, or
    one chroma has no lexer for, stays plain. Chroma knows 63 of Monaco's 85 languages by name,
    alias or extension, and the 22 it lacks (`less`, `razor`, `qsharp`, `liquid` and others) are
    not common in a fence; it knows 17 that Monaco does not (`toml`, `diff`, `makefile`, `console`, `tex`, `vue`...).
  - For a visitor who asks for more contrast (`prefers-contrast: more`) the tokens are replaced with the same hues at 7:1 on the block, in `tokens.css`. Monaco's own
    hc-black and hc-light change little in token colours (hc-black's comment is 4.8:1, below the dark palette's 6.9:1), so they are not copied; a test holds 7:1. In forced colours the browser's own colours win.
  - Whitespace is not wrapped in an element of its own, which chroma does and which made a block 2.5 times its size.
  - What it costs, for every app that links the library: about +4.0 MB of binary, about 5 ms and
    2.8 MB at start-up (the lexers are parsed at init), and the first render of a language
    compiles its lexer (11.5 ms for a document of seven blocks, then about 2 ms). There is no
    cache of coloured text. **Revisit when** a Document is on a hot path and a profile shows chroma in it: then a bounded cache by language and text.
  - The text that the copy button holds is the source as written, taken from the block with every tag removed.
  - No language service is ever offered, since the text cannot be edited.
- goldmark is a runtime dependency of the library, beside templ and the Prometheus client. Writing a markdown
  parser would have meant owning its edge cases, and its escaping, in a place where a
  mistake is a cross-site script. It is pure Go, and was already in the module graph
  through the linter, so it adds nothing transitive.

## Figures: Trend

- **A figure with its change and its shape is a kind of value, and not a panel.** The design had no statistic or chart panel on purpose (`design-mapping.md`): a panel
  showed a model, or a list of models, and each panel was a kind of text a model has. A figure is that too, once it is an accessor, so the piece is an accessor first: `Trend` is a
  list of numbers drawn as a line, with a signed percent drawn with an arrow and a colour for whether the direction is good. It works wherever an accessor does:
  a column (a row of markets, with its change and its chart) and a read-only field of a form or a toolbar. A few figures of one model are a `Table` of one row, with a value column and a
  `Trend` column for each. A `Stat` panel that laid them out as tiles was built first and removed: it did nothing that a table of one row and a form do not (a tile's label, value and trend are a header and two
  cells), and it was a panel with its own node, loader, view and registries to keep in step with every other. What it cost to remove it: no tiles side by side, and a one-row table says "1–1 of 1" in its foot and has
  sort and filter links on each column (since removed from the accessor: the Loader decides). What it did not cost: the direction of each figure, since a `Trend` has its own `LowerIsBetter`, so the one row has a latency that is good
  falling and a count that is good rising. The same direction in one column of many rows (a table with a row for each metric) could not say it, and that is what a per-row direction would add, and was left out.
- **One accessor, and not a `Delta` and a `Series`.** They were two accessors that a table had two columns for, when what a reader takes in is one thing: the
  figure, how it moved and the shape that led to it. Two accessors meant two labels, two sets of help and a change that sorted in a column beside a chart that did not. A `Trend` is one column, one
  label and one sort. What it costs: a column that has only a change, or only a chart, gets a `Trend` with the other part absent, and a column is as wide as both.
- **`Load` returns the points and the change, and the change is the app's.** `func(M) ([]float64, *float64)`: either part may be absent for a model, an empty list for no chart and nil for no change. The library does not read a
  change out of the points. A figure is set against whatever the app compares it to (yesterday, the same hour last week, a target), and that is not always a window of the line that is drawn: the figure of a latency is
  the last day's line with the change since yesterday beside it. Computing it from the points (the last against the first of a window, as a dashboard does) was weighed, with `Window` and `Current` fields to say which, and
  dropped, since each field was a way to say what the app can say in a number. What it costs: the change and the line can disagree, and an app that wants them to agree computes the change from its own points.
- **A change is written in three digits, always.** Under 10 it has two decimals (`0.35%`), under 100 one (`35.4%`), from 100 none (`100%`), counting the digits as they are after rounding, so that 99.96 is `100%` and not `100.0%`.
  A column of them has one width, and there is no `Precision` or `Unit` for an app to get wrong: the unit is always a percent. What it costs: no way to write a change of 0.004% (it reads `0%`), or of 1234% in three digits.
- **The change says its direction in text, and its colour says whether it is good.** A colour alone says nothing to a reader who does not see it, and an arrow that is red does not say whether
  a rise is bad or the thing it is of is. The text has the sign (and the minus sign, since a hyphen reads as a dash), the arrow repeats it, and the colour is the field's `LowerIsBetter`: a
  response time that falls is green, a rate of errors that falls is green, and a throughput that falls is red. A reader who does not see the colour is told "(better)" or "(worse)". A change that reads zero
  as it is shown (a rise of 0.001) has no sign, arrow or colour, so that the text and the colour are never two stories.
  Which way is good is a boolean, `LowerIsBetter`, and not a typed direction: there are exactly two, and a boolean cannot hold a value that is not one, where a string type accepts any string and leaves the mistake to `Compile`.
- **A chart is drawn by the server, as an SVG, with its values in words as its name.** HTML is the state: the chart is markup the server made, not data that a script turns into
  markup, so it is there without script and in a screen reader's list. Its name is *what it is, how many values, from where to where, the lowest and the
  highest*, in the same three digits. It has no axes and no scale: it is the shape beside the figure, and a figure that needs a scale is not this. A value that is not a number is left out, and the line marks its last point.
  There are no bars: a row of bars and a line say the same thing in a box this size, and a choice between them was a field for an app to get wrong.
- **A trend sorts and filters by its change, and has no number without one.** A column holds the change as a number (`KindFloat`), so the table's sort and range filter are the ones every number has, and a file of it
  holds that number, and `null` in JSON where there is none, and not the points. A row with no change has nothing to be ordered by: it sorts first, as an empty number does, and a range leaves it out. A trend that never has a
  change sorts as an empty number does. What it costs: a chart with no change sorts as if it were empty, and the points of a line are not in the file.
- **Dropped:** a `Chart` panel with axes, a legend, a time range and several lines (the dashboard the design says it is not, and a place where the app's own panel or a link to the tool that
  does it is the answer); a `Stat` panel of tiles, which drew a value of its own through an accessor and was removed for a table of one row; sparklines made by script from data in an attribute (a second source of markup); a `Stat` taking a list of models for one tile each (the markets pattern is a `Table` with a
  `Trend` column, which sorts, filters and pages); bars, and a choice of a point to mark.
- **What it costs:** an accessor, and a display kind in the cell; an SVG in the
  page, which the content security policy allows as it is inline markup and not a fetch; a table's width, export and search to know about it; a chart that cannot
  be told apart in its detail by anyone who does not read its name (the point); and the "no chart or statistic panel" statement of the design stands, with a sparkline as a kind of value.

## Calendar

- **A calendar is a month of days, and not a scheduler.** It shows what is on each day and where the day leads. It has no events with times, no week or day view, no dragging, no entry of new events: a page that needs those is an app of its own. The
  pressure for them goes to `Open`, which leads to a page that the app writes, and to a `Table`, which has actions.
- **The source is asked for the days the grid shows.** A calendar of a month has days of the weeks at its edges, and a day with something on it should show it whichever month it is looked at from, so `Load` is given a `Span` of whole weeks and not the month. What it costs: a source
  that returns the month alone shows the edge days empty, which is a bug of the source and is visible; and the span is half-open, so that the source need not know the last moment of a day.
- **A day is a day in UTC.** Every moment in the library is shown in UTC, and a calendar that took the visitor's zone would show a different grid to each visitor, and to the server and the browser. An app that keeps another zone reads
  and builds its dates there, and gives the calendar the day at midnight UTC. What it costs: a visitor far from UTC sees an event of late evening on the next day, as every time in the app is.
- **The month is in the address, and nothing is kept.** `<name>.month=2026-10`, as a table keeps its page and a list its limit. Previous, next and today are links, so that the calendar works without script, can be opened in a new tab and is copied as it is.
  The current month is the default and has no month in its address. A month outside 1900 to 2200, or one that is not a month, is the current one: a hand-edited address is not an error, and cannot ask a source for the year 9999.
- **A week begins on Monday, and not on the visitor's language.** The language a browser sends says little of where a person is, and a calendar whose weeks began on different days for two visitors who share a link would be a different calendar. The
  author says `SundayFirst`. Week numbers are ISO 8601, which are of Monday weeks, so asking for both is a compile error and not a guess. Weekday names are English, as the rest of the library's words are.
- **Today is not marked by colour alone, and a day is told in full.** The day that is now has a ring, a bold numeral and `aria-current="date"`; a day with items has a dot and its items are in the words a reader is told ("Thursday 3 September 2026, 2 items").
  A numeral alone says neither.
- **A day's click is `Open`, and it is a `Control`: a `Link`, an `Href`, or an `Action`.** The calendar does not list the items of a day: a page that does is the app's, with the date as its argument. A day with no items leads nowhere, a day whose page refuses the visitor has no link, and a day that is an `Action` is a button that posts the day's date, which the runtime finds again in the grid that the address names (the month is in the address that is posted to), counting the items on it as the page did; an `Action` that its `Guard` refuses leaves the day plain.
- **Dropped:** events with times and durations; week and day views; dragging an event to another day; adding an event; a picker of a month or a year (the arrows and an address are the ways to go, and a year away is twelve links); and the visitor's locale.

## Lists and cards

- **A list of items is not a table with the header taken off.** A `Table` is a list of rows with columns, which sort and filter and page, and have actions on a row and in a selection: every one of them is
  about finding and changing a row. A list is about reading what is new, and has the opposite needs: a headline and a few facts, nothing to find by, nothing to change, and a place where the picture is. Making
  it a presentation of `Table` was weighed (it was the first of the two designs offered for this change, and not the one chosen) and the panel was made instead, so that it has no sort links, filters, bulk
  actions or export to switch off, and no columns to read as a header.
- **It is called `List`, and not `Feed`.** `CursorLoader` (then `Table.Feed`) is a source that pages by a cursor, and a panel with the same name reads as the same thing: a page with `Feed` in two places that mean different things. `List` is what it is, a list of items.
- **`List` and `Cards` are one panel with two drawings.** They have the same source, the same fields, the same Show more and the same view state, so they are one node in the IR (`ir.Items`) with one component,
  and two public types that differ only in that `Cards` has a `Layout`. Duplicated fields are the cost of two types, and the types are kept apart because the name says how it is drawn.
- **The source is a plain list, asked for one more than is shown.** `Load(ctx, limit)`. The library asks for `limit+1` to know that there is more without a count, and trims it. The other sources a table has
  were not offered: a cursor needs a cursor in the address and a way back, and a list that needs one is a table (with a `CursorLoader`); a source that sorts and filters is a table. *Show more* adds to what is
  shown, so it is a limit in the address, and nothing is kept on the server. It is capped at 200, so that a hand-edited address cannot ask a source for a million, and the cap is the panel's and
  not the app's: an app that wants more has a table.
- **Show more is a link.** It is the same page with a larger limit, so it works without script, a copied link shows the same view, and with script it replaces the panel in place as the sort and pager links of a table do.
  What it costs: without script it is a navigation to the same page, which scrolls to the top, and each press asks the source for more than the last, so a long list asks again for what it showed.
- **A headline is text, and where it leads is `Open`, which is a `Control`.** A `Link` to a page of the app, built from the item (left out for an item whose page refuses the visitor), an `Href`, an address, which opens in a tab of its own with the mark that says so (`List.Link func(M) string` was this, and was a second field, so that "an `Open` and a `Link`" was a `Compile` error; it is one field with one type now), or an `Action`. A `URL` accessor was not used for the headline because its text is the same on every row: it is a column of links and not a headline.
  An `Action` there was first refused (an item is read, a link opens in a new tab, and an action is a POST), by a type, `Destination`, that a `Link` and an `Href` were and an `Action` was not. It is accepted now: a list is a form when its click is an action, the headline is a button that reads as the link does (`item-button`) and posts the item's `Key` (a `Key` is required for it, and asked of the items that `Load` returns, which are found again when the action is posted: up to the most a list can show, which is 200), and an item that its `Guard` refuses is text. A POST that names no such item is refused with "That item no longer exists.". `Destination` was removed, since no slot takes one: `List`, `Cards`, `Calendar` and a `Table`'s `RowClick` and `Actions` take a `Control`. A `Confirm` on it is refused, there being no button to ask from, as for a click on a row.
- **A picture is drawn only if the page may fetch it, by the rule that decides it for text.** The address of a picture is data (an RSS item's, a user's avatar), so it is held to what a `Markdown` picture is (`markdown.Picture`): a
  path on this site, or an https address from an origin the author trusted, with the browser's reading of the address checked against the parser's. It is not drawn otherwise, and the item has no picture, as one that has none has
  not: never a broken one. The origins are in the page's content security policy, and in no other page's. A picture is decoration (`alt=""`), in a box of its own size so that it does not move the page, loaded late and without a referrer.
  What it costs: a remote thumbnail needs an origin named, which is a decision the author makes and not a default, and a list of pictures from many hosts is a proxy the app runs.
- **Dropped:** row actions and selection (an item is read); sorting and filtering (a list's order is its source's); a cursor; infinite scroll (script that fetches as the reader scrolls is a second way to page, and not a link); a
  carousel with arrows and dots (a row that scrolls, with the keyboard and the browser's own scroll, is what one is without script); and a picture of the item's own kind (a video player, an embed).

## Conditional bodies: `When`

- **One body, not a repeat.** The first idea was a `Repeat[M]` that would also do conditional rendering as a repeat of 0 or 1. It was not built, because N copies of a body cannot be named: a panel is named by its **position** in the view tree
  (`p.0.1`), and that name is the `X-Webui-View` header, the `_view` field of a post, `data-view`, the ids derived for fields and dialogs, the panel map built once at registration, the script's one element for an id, and, through `assignViewIDs` and
  the argument allowlist, the view-state keys (`devices.sort`). A post finds its panel by position and never by data, so N copies of one template would share all of it. A body that is shown or not has the one position it was declared at, and none of that moves.
- **What N copies would need, so it is not started from scratch:** a `Key func(M) string` for each copy, as `Table.Key` names rows, and never position; view ids qualified by it (`p.0.1~eu-north`) in the header, the post field, `data-view` and every derived DOM id;
  per-copy view-state keys, with an argument allowlist that is data-dependent; refresh and posts that run the list's `Load` again to find the item by its key; the script's one-element-per-id assumption; a cap on copies, as `NavEntries` has (50); a way
  for the child to receive its item (the context, with a runtime assertion like `ArgsOf`'s, since `View` erases the child's model); and nested repeats refused.
- **`Load` and `Show`, in the library's own terms.** `Load` is a data source and an accessor reads the model it loads, so a condition is a `Load` for a model and a `Bool` that reads it. `Show` takes a `BoolLike`, an interface that `Bool` and `OptionalBool` both satisfy (sealed, with no method an app could implement), so that the author does not choose between the plain accessor and the tri-state one, or write a second accessor of a value that already has one; a value that is not set reads as no. `IntLike`, `FloatLike` and `SliderLike` are the same pair and were not added: nothing takes an int, float or slider accessor by kind, and they come the day something does. The accessor is written once and reused: a `Bool` that a form shows is the `Show` of a
  `When`, and the fields it has no use for there are ignored, as `NoSort` is in a form. A bare `func(M) bool` was drafted and dropped for that reason. It needed `Bool` to be a `bool`, which it was not (it loaded a `*bool`); that was fixed first, and the tri-state one is `OptionalBool`.
- **A layout that loads: the one exception.** The IR says layouts only arrange. A `When` loads, for the condition, because a condition is data and the body cannot be told it (it is another model, erased by `View`). It is not a panel: no `data-view`, no entry in the
  panel map, no refresh hint (a `Loaded.RefreshAfter` from its `Load` does nothing), and a request cannot name it. What it costs: its `Load` runs in front of its child's, and again for each refresh or post to a panel under it, and an app whose body needs the same data loads it twice.
- **Hidden means unreachable.** If it were only not drawn, a forged request could still refresh, post to or export a panel that was meant to be shown to some visitors. So a panel under a `When` that does not hold is answered as an unknown one is (a 404 for a refresh, the "not understood" flash
  for a post, an ignored parameter for an export), the condition is asked again for that request, and a failed `Load` counts as not holding. It is a gate that keeps what is drawn and what is allowed in step, as an action's `Guard` does for its button. It is not an authorization of the page, and an
  author who hides a Delete panel with a `When` must still give the action a `Guard`.
- **Nothing is drawn when it does not hold:** no wrapper, so a `Stack` has no gap. A `Columns` cell is a wrapper of its own, so an empty one is hidden by `.col:empty`; a `Tabs` panel is a tab, so one with nothing in it is a blank tab, and the `When` belongs outside it.
  A hidden editor, diff or Document still makes the page one that is built whole and not streamed, because that is decided from the declaration.

## Columns

- **Weights are numbers on a new layout, not a pattern on `Split`.** The first idea was a pattern such as `"25/75"` or `"25/*/25"`. It was not taken because every way to get one wrong is a `Compile` error
  (the syntax, percentages that do not sum to 100, a count that does not match the children), where a weight cannot be wrong: `Column.Weight` is a `uint8`, zero is 1, and 25/75 is `{1, 3}`. It also needed `Split`
  to hold a string, and `Split` is a slice type, so every `webui.Split{a, b}` would have broken. So `Split` is unchanged and `Columns` is a slice of `Column{Weight, View}`: a body can only be a column's where it is
  one, which a wrapper in `Split` could not say. `*` is not a wildcard; the author states the weights, and 25/*/25 with two in the middle is four equal ones.
- **A layout that wraps by width, not by count.** A `Split` used to wrap in twos (four panels were two rows of two), which a weight has no meaning in, so `Columns` was its own thing, and `Split` has since become `Columns` of equal weights (see below): one row, which wraps when the columns do not fit. A column is never
  narrower than 280px; a row that cannot hold its columns at that width moves the last of them to a row below, and each row shares its width by weight in turn. 25/50/25 on a narrow screen is a row of 25/50 above one of 25, then three rows of one.
  It is the stylesheet's to decide, with a flex row that wraps, a column that grows by its weight from nothing and a floor on its width, so there is no script, no breakpoint of its own and no pattern per width.
- **Where it differs from "wrap while a column is too narrow".** A column is too narrow when it is under the floor, and then it is the floor. A row whose columns all fit at the floor stays a row, and a column whose exact share is under the floor takes the floor and the others
  share the rest, so 25/50/25 in 1016px is 280/440/280 and not 254/508/254. Wrapping as soon as any share is under the floor would take the second step of the rule (is the *new* row's share under it?) by measuring, which needs script or a
  breakpoint per weighting; this takes it by the flex algorithm, at the cost that the proportions are held only where the floor allows.
- **The floor is a constant** (`--column-min`, 280px), and not a field. A field would be one more thing to set wrong and to keep readable at every width; 280px holds a table that scrolls, a form, a stat or a list of items, and
  an inline diff, which the editor switches to under 900px, which every column but the widest is. What it costs: an app that wants 25% on a 1100px window gets 280px, and one that wants a narrower column has none.
- **`Split` is `Columns` of equal weights; `Tabs` is a slice.** Two layouts that arrange Views side by side, with two wrap rules (in twos below 1100px, and by the 280px floor), was one concept written twice, and a person had to know which wrapped how. `Split` stays as the short way to write equal columns (its element is `View`, so it cannot be a Go alias of `Columns`), lowers to `Columns` with every weight 1, and has no node, markup or stylesheet of its own. What changes for a page: four panels in a `Split` were two rows of two and are four across wherever they hold at 280px; an app that wants rows of two writes a `Stack` of `Split`s (the demo's landing page does). `Tabs` was `struct{ Panels []Tab }`, the one layout that was not a slice, with a single field; it is `[]Tab`, so `Tabs{{Label: "A", Body: a}}`.
- **A value that is always there is always required; `Required` is only where a type has an empty value of its own.** A number had four states: `Int` or `OptionalInt`, each with or without `Required`. The types already say it: an `Int` has a value, so an empty input is refused (the browser's `required`, the `*`, and "This field is required." from the server, with no flag), and an `OptionalInt` may be absent, so an emptied one is stored as nil. That is two states, and the flag is gone from `Int`, `Float` and every `Optional*`. `Slider` and `Bool` already had none (a range always has a value, and a switch is on or off). `Required` stays where the Go type has an empty value that is a legitimate one, so that the type cannot say whether it is wanted: the `""` of `String`, `Email`, `Phone` and `Website`, no choice in a `Select`, no file in a `File`; it is a field of the accessor and not of `StringRules`, since it is about whether a value is wanted and `Rules` are about the shape of one. The asymmetry (a type for the number, a flag for the text) is Go's: `int` cannot say none, and `string` can. What it costs: a mandatory number or yes/no with no default (an `OptionalInt` that must be answered, a forced `OptionalBool`) cannot be said; a number shows the value `Load` gives, which is `0` for a model that has none, and a forced yes/no is a `Select` of Yes and No that is `Required`. The one rule underneath is that a form fills a field with the accessor's default (the value `Load` gives for one that always has a value, nil for one that may be absent), so a person sees what is stored; an out-of-range default (`Min` 10 over a model holding 0) is shown as it is and is invalid until corrected, with no clamping and no `Default` field, since the form's `Load` owns its defaults. An `Int` or `Float` that was not `Required` and was emptied used to leave the loaded value alone, which the form never said; it is now refused. Not taken: a sibling type for every kind (`X` and `OptionalX`, no flag), which adds about eleven types and still needs `""` as the none of a text; an `Optional` wrapper that takes `Has` and `Clear` functions, which is worse for a pointer model, the common case; and an `Optional` flag with zero as none, which loses "absent is not zero".
- **A moment is a `time.Time`: `Time` and `OptionalTime` replace `Datetime` and `Timestamp`.** `Datetime` held a moment as an ISO 8601 string and `Timestamp` as Unix seconds with 0 for "not set": one concept stored two ways, and neither the type an admin model holds. `Time` loads a `time.Time` and `OptionalTime` a `*time.Time`, as `Int` and `OptionalInt` are, so the Go type says whether a moment may be absent, and the same rule as the numbers decides the rest. The zero time is "not set" (year 1 is not a moment a person can read): a `Time` shows it blank, it sorts first and is in no range, and clearing the picker stores it; because the zero time is an empty value of its own that is a legitimate one, a `Time` has a `Required` flag, as a `String` does, which refuses a cleared picker, and an `OptionalTime` (nil, or the zero time, is none) has none. Shown and picked in UTC, `Store` is handed a UTC time (a day at midnight with `DateOnly`), `Format` is handed the moment in UTC and never an unset one. The IR is unchanged: both lower to the field that `Datetime` and `Timestamp` lowered to. The cost is an adapter for a model that holds a string or Unix seconds (`time.Parse`, `time.Unix` and back, in `Load` and `Store`), which the `Timestamp` docs already asked for with milliseconds; `Datetime` and `Timestamp` were not kept as wrappers, since that is the duplication this removes. Text that is not a moment, which a `Datetime` showed as written, cannot be one now: it is the adapter's to handle.
- **A control of a row is a `Control`: an `Action`, a `Link` or an `Href`.** `RowClick` took a `Link` or an `Action` and `Actions` only an `Action`, so that a row could lead somewhere from its click and not from a button: an "Edit" that opens the row's page was not a thing a table could say. Both take a sealed `Control[M]` now. They are not one thing underneath, and the docs say so (an `Action` is a POST with CSRF, a re-run `Guard`, a `Confirm` and an `Outcome`, and a link is a GET anchor that opens in a tab), but the declaration does not need to know which one it holds: each type says how it is checked in the slot it is in (`validateControl`: a button needs a `Label`, a click on a row has none and an `Action` there has no `Confirm`; an `Action` is refused where a thing is read) and how it is lowered (`lowerControl`), and the code that takes a `Control` has nothing to switch on, which is the shape that `View` already had. A table needs a `Key` for what posts and for nothing else (`posts()`), so a table of links needs none. A row's controls are one `ir.Control` each (an `Action`, a `Link` or an external address, one of the three), and the POST that names a control by its position is refused unless that control is an `Action`. `Label` and `Role` are on `Href` as on `Link`, for the slot where they are a button, and are ignored where the whole row is the control. Still to come: an `Action` where something is read (an item of a list, a day), which needs the POST machinery that a table, a form and a toolbar have: a key for the subject, the `Guard` on the post, and the refresh of the panel.
- **Where rows come from is a `Loader`, and a list takes the same one as a table.** The three kinds of source (`RowsLoader`, `PagedLoader`, `CursorLoader`) were `Table.Rows`, `Table.Load` and `Table.Feed`, and a list had a `Load(ctx, limit)` of its own, which is a fourth shape of "give me the first few". One sealed `Loader[M]`, taken by `Table`, `List` and `Cards`, removes the compile checks for "none" and "more than one" of a table's sources, and a list is given the loader that says what it has: a slice is a `RowsLoader` and the library shows the first of it (the demo's lists no longer slice by a limit themselves), and a source that is asked for a few is a `PagedLoader` that is given the window, an Offset of 0 and a Limit of what is shown plus one, with no sort and no filter. Each kind says how it is checked (`validateLoader`) and how it is loaded (`lowerLoader`), so what takes a `Loader` has nothing to switch on. `Query`, `Window` and `Range`, which were the names of a table's `Load`, are `PagedQuery`, `PagedWindow` and `PagedRange`, the paged loader's own, which also stops them being the generic names of the package. A `Calendar` keeps its `Load(ctx, Span)`, which is not a source of rows to page: its window is a span of time and its control is a month. A one-model `Load(ctx) (M, Loaded)`, of a `Form`, an `Editor` and the rest, is another thing and is not a loader.
- **The language constants and the thumbnail helper were packages of their own.** About ninety `Lang*` constants, one for each language the editor highlights, were a quarter of the exported names of the root package, so that a reader of its documentation scrolled past them to the types; and `Thumbnail` is a pure function of a file's kind and bytes and the standard library's `image`, which nothing in the root package needs. They are `pkg/codeeditor/lang` (`lang.Go`, `lang.JSON`: the prefix `Lang` is the package's name now) and `pkg/thumbnail` (`thumbnail.Make` and `thumbnail.ErrUnavailable`, which has since been removed: see \"The library makes no thumbnail\"). `Language` stays in `webui`, since it is `Editor.Language`'s type, and the constants are typed `webui.Language`, so `pkg/codeeditor/lang` imports `webui` and not the other way: the list of languages that `Compile` checks against stays in `webui`, as an unexported set of the ids (`language_gen.go`), and `tools/monaco` writes both from the one list. A `Language` is a string, so a program may write `webui.Language("go")` and need no import, and a language that Monaco does not highlight is still refused when the app is compiled. What it costs: one import for the program that names a language or makes a thumbnail, which is a program that wants to.
- **The code editor's packages are named for what they do, and the language constants are inside them.** `pkg/monaco` is `pkg/codeeditor`, its language services are `pkg/codeeditor/json`, `css`, `html` and `typescript`, and `pkg/lang` was `pkg/codeeditor/lang` (`lang.Go`, `lang.JSON`), and is `pkg/lang` again now that a language is no longer only Monaco's (see "`Language` is an integer in `pkg/lang`"). A name that says Monaco tells a user which vendor is underneath, which they should not have to know, and it would have left no place for a Markdown editor or a rich-text editor to sit beside it (`pkg/markdowneditor`, `pkg/wysiwygeditor`); the language ids are Monaco's own and mean nothing to anything else, so they live with the editor and not at the top. A Go package name is lower-case with no underscore, so it is `codeeditor` and not `code_editor`. It was one breaking change (an app edits its imports once), in a prerelease, so with no migration guide. The `Editor` and `Diff` panels keep their names, `internal` keeps the vendor's name for the vendor's files, and `tools/monaco` is the build of those files, which is what it is.
- **No breakpoint at 1100px.** `Split` collapses there; `Columns` collapses where it has no room for two columns at the floor (about 570px of content: a window of about 830px with the sidebar), because that is what the rule says at every
  width, and a second rule at 1100px would be a second thing to explain. What it costs: between those widths and 1100px a `Columns` may be a row where a `Split` is a column.

## Metrics

- **An `Observer` is told, and the Prometheus one is its own package.** `App.Metrics` was a `prometheus.Registerer`, which put the Prometheus client (nine of the eleven modules a program that imports the library links) in the signature of the root package, for every program, whether or not it counts. `App.Observers` are `observe.Observer`s, an interface that the app calls as it works with an event for each thing (a request starts and finishes, a `Load` runs, an action is answered, a table is exported, a search runs or fails, a sidebar entry fails: see "An Observer takes one event"). A program that wants more than one counts with each, and `pkg/prom` is the Observer that counts them as Prometheus metrics (`prom.New(registry)`), which a program imports to use. The root package links `templ` and `goldmark` and no more (`test/observer_test.go` checks that `go list -deps` does not name Prometheus). Any other kind of counting is an `Observer` of the program's own, which the interface lets it write, and not a change to the library. It is not a sealed interface: it is for the program to implement, so what it asks of a program is a contract (the page labels are path templates, the kinds and results are the closed sets that the event types name, and `Observe` is called concurrently). What it costs: the names that the metrics were free to change are the interface's now, and the program has one line more (`prom.New` returns an error, where `Compile` used to). The app collects and does not serve: the program's own registry is served by the program, where it serves its other metrics.
  A `/_webui/metrics` was proposed and dropped: what is exposed, at which address and to
  whom are the host's decisions, and the metrics name every page template and how much
  each is used, which should not be public by default. What it costs: one line more for
  the program.
- **Compiling again, or sharing a registry, never fails.** Compiling the app again, or compiling a second app with the same
  registry, works: a metric the registry already has, the same in name, labels and help, is the one that is counted into (the
  `AlreadyRegisteredError` carries it), so a program that replaces its app as it changes keeps its counts, and nothing fails (this is now `prom.New`, which is what takes the registry).
  Failing was the first design, as the safe choice, and was dropped: it made the one common case of a second compile (a program
  that recompiles) an error to work around, in exchange for telling the program about a mistake that is not one. The cost is
  that two *different* apps in one registry add their counts together where a page has the same path template, which is right
  for a replacement and wrong for two apps: the program wraps the registry with `prometheus.WrapRegistererWith` and a label of
  its own for each, to tell them apart. A metric that has the name of one of these and is not the same is still an error, since
  it would be a clash and not a second app.

- Only webui's own metrics, `webui_...`, on a registry the program supplies, so the Go
  runtime and process collectors are the program's to add or not. `prometheus/client_golang`
  is a dependency of the library for this: it was weighed against writing the text format
  by hand, and the standard client won on correctness (histograms, the exposition formats)
  at the price of its own transitive dependencies in every program that imports webui.
- Labels are the page's path template and a few fixed names, never an address, a user, a
  table's row or an error text, so the series are bounded by what the app declared. A
  request no page answered is `unmatched`, and the framework's own routes are `/_webui`.
  Loads are timed where the application's function is called, so a slow source shows up
  as itself and not as a slow page; a load that failed because the visitor left is not
  an error.
- A nil recorder does nothing, so the code that counts does not ask whether metrics are on,
  and an app with no registry pays one nil check.

## Logging

- The app logs to the `*slog.Logger` it is given (`App.Logger`), and to nothing when it is given none.
  It does not fall back to `slog.Default()`: a library that writes to a global that the program never
  handed it is output the program did not ask for, and it cannot be turned off for one app and left on for
  another. What it costs: a program that wants the lines passes `slog.Default()`, one line, and one that
  forgot hears nothing from a panel that could not load, which the page still says in words.
- The logger is reached two ways. The running app holds it, and the request's context carries it for the code that is called with no more than a value, which is a column's `Format`:
  its panic is recovered where the value is turned into text, and it is logged there. A context with no
  logger gives one that says nothing, so the code that logs does not ask whether it is on.
- The compile-failure page has no logger, since there is no app to give it one.

## Compiling and errors

- `Compile(prefix)` replaces a separate validate step and handler constructor. It is the one
  place the mount prefix is stated. `Open` resolves the prefix
  through the runtime, so a `Target`'s address is absolute. The compiled
  form is a separate value, so mutating `App` afterwards has no effect — which
  is the intent.
- `Compile` returns a handler even on failure, serving the error at every path
  under the prefix. The guarantee is therefore not "no handler without a
  passing check" but "no *silently* broken handler". `MustCompile` panics, for
  callers who want the process to refuse to start.
- The compile error page shows type and field names. Fine behind the auth
  middleware an admin panel normally sits behind; worth a conscious decision
  before anyone mounts the prefix publicly.
- `CompileError` carries `Page`, `Args`, `Detail` and `Fix`. Go cannot recover
  the file and line of a struct literal at run time, so a page is identified by
  its `Path` and its argument type name — both must therefore always appear in
  the message, since they are the only coordinates available.
- `Compile` collects every problem instead of stopping at the first. The errors
  are structured rather than parsed from a compiler, so there is no reason to
  report one at a time.
- **`Compile` can be called again, and swapping the handler is the program's.** A program that changes its pages compiles a new `App` and
  replaces the handler that it serves; the metrics that are already registered are counted into (see Metrics). A type of the library's own that
  watches for changes and swaps was dropped: it would own a lifecycle (when to compile, what becomes of the old handler and of the requests that
  are on it), which the library owns nowhere else. The cost: the program writes the swap (an atomic pointer, or a mutex around its handler), and
  nothing tells it which requests ran on the old one.

## Interfaces carry the work

- **An interface that this library defines carries the methods its implementers need, and nothing type-switches over its implementations.** Most of the library's interfaces only limited what could be assigned (a sealed marker), and the code that took one split on the type that was passed: `Accessor[M]` was `label()` and `meta()` and nothing else, and what an accessor *is* lived in two type switches of about twenty cases each (`validateAccessor` and `lowerOne`), a `default` branch that said "unsupported accessor type" with a list of names to keep in step by hand, and three type assertions (`Group`, and `URL` twice). Go wants the other shape, which `View` (`validateView`, `lowerView`), `Control` (`validateControl`, `lowerControl`) and `Loader` (`validateLoader`, `lowerLoader`) already had, and which `Accessor` (`validateAccessor`, `lowerAccessor`) and `ToolbarItem` (`validateToolbarItem`, `lowerToolbarItem`) have now: each type says how it is checked and how it is lowered, so what takes the interface calls a method and the compiler picks the implementation.
- **What it changed.** An accessor is one file's worth: its type, its two methods and the helpers they call, and adding one is that. An accessor that lacks the methods does not compile, so the `default` branch and the list of names are gone (they only caught a type that someone forgot to add to the switch). The case bodies moved into the methods with no line changed, and the existing suite passed with no test edited, which is what showed that they said what they said. `ToolbarItem` was a marker (`toolbarItem(None)`, which is what makes an `Action` or a `Link` with a subject of its own not an item) beside two capability interfaces (`toolbarButton`, `toolbarForm`) and a switch in `validateView` and in `lowerView`; it has the two methods itself now, and the marker stays, since it is the type restriction.
- **What a place needs that a type does not say is in the site.** A list's headline may not be a `Group` or a `URL`, the first column of a table whose rows are links or buttons may not be a `URL`, and a group may not be inside a group: those were assertions in the place (`List`, `Table`, `Group`'s loop). They are the `accessorSite` the accessor is checked in (`headline`, `rowClick` with `first`, `nested`), and `Group` and `URL` read it in their own methods, so the place does not look at which type it was given and the same message is said.
- **The IR is the exception.** `internal/ir` is data, which the runtime and the renderer are passes over and which must not know about them (`docs/AGENTS.md`, "Dependency direction"), so a pass switches on the node it is handed: about a dozen switches in the runtime, the renderer and `assignViewIDs`. That is a switch over a closed set of data and not a split over what an interface means, and giving the nodes the passes' behaviour would make `ir` depend on them. What the passes do share is the shape of the tree, and that is data too: `ir.Node` has `Children()`, which every node implements (a panel returns none), so `ir.Walk` is a loop and a new layout is one method there and no edit in each pass that only needs to reach every node. `conditionsOf` and `assignViewIDs` use it for the recursion and keep their own cases for what a `When` or a `Tabs` means to them; `visible` and `body` do not, since what a layout does with its children is their behaviour and differs per layout. `Stack` and `Columns` hold their children in `Nodes`, as the method has the name `Children`.
- **What stays as it is.** `BoolLike`'s `hasLoad` and `boolLike` are a constraint and a capability, and not a split, so they stay. `Outcome`'s `rejected[M]` assertion is the erasure of a type parameter in a struct that has none, not a split over variants. `PageRef` and `Loaded` have no switch. The accessors' places still compare `site.where` with a string in a few messages (a toolbar, a table): a typed place would be sturdier, and it is not a split.

## Dev tools

- **The linters are a module of their own, and templ is not.** `go.mod` had a `tool` block (templ, golangci-lint, govulncheck), which made the library's `go.mod` list about 230 lines: two hundred modules of a linter that a program that uses the library never builds. The linters are in `tools/go.mod`, a nested module that is never published (no tag), and `make` runs them with `go tool -modfile=tools/go.mod`, which builds the tool from that file and runs it on this module's code as before. templ stays in the library's `go.mod`, as a `tool`: it is a requirement of the library already (its runtime, which the generated files import), so its generator is the same version by being the same requirement, with nothing to keep in step by hand, and the generator is a dozen modules and not two hundred. That makes `go.mod` 35 lines and `go.sum` 64 (it was about 230 and 600), against 224 and 986 for the tools module, and a scanner that reads `go.mod` and not the build graph has nothing of the linter's to report on a program that uses the library (Go's own `govulncheck` does not read it that way, but others do). A nested module is not part of this one, so `go vet ./...` and the like do not look in `tools/`, and the module's zip leaves it (and the node build's sources) out. Tried first, and dropped on the maintainer's word: templ in the tools module too, which cleared a dozen more modules from `go.mod` and made the `templ` version two requirements to keep equal by hand, with CI as the only thing to say when they differed. Not done: a separate repository for the tools, which would be a place that is not next to what it checks.

## Open: Lighthouse

The aim is a score of 100 across the board (Performance, Accessibility, Best Practices, SEO) where possible, on the demo. What to do with a report: fix what the library can fix (markup, headers, contrast, labels, caching, the size of what a page sends: the opt-in editor and the Prometheus split cut the binary, not the page), and for what it cannot (a page that has to be heavy, a rule that is the app's to follow, such as a title or a description that it never gave), say so here, with the reason, rather than bend the library to a number.

**First run** (Lighthouse 13.5, desktop, incognito, 2026-11-05): the landing page, the settings form and the rule editor scored 100 for Performance (the rule editor 95), 100 for Accessibility (the rule editor 96), 100 for Best Practices and 91 for SEO.

- **Contrast in the editor: fixed.** Monaco's line numbers (the tertiary text colour, 3.3:1) and, in the dark theme, its comments, regular expressions and invalid text (4.4:1, and 3.8:1 on the highlighted line) were under 4.5:1. The line numbers are the secondary text colour now, and the three tokens are the same hues lightened to 5:1 on both backgrounds (`tools/monaco/src/code.js`). The light theme passes as it is. Rule editor: Accessibility 100.
- **SEO 91: no `<meta name="description">`: fixed.** The library has nothing to say there, and an invented sentence is worse than none, so it is `App.Description`: one string, the same on every page, and none when it is empty.
- **Performance 95 on a page with an editor: Total Blocking Time, 160 ms.** It is the main thread starting Monaco (parsing about 1 MB of script and creating the editor), which the page asked for by having an editor. Deferring it moves the work and does not remove it, and the editor is opt-in for this reason. Recorded, not chased. A page without an editor is 100.

**What the warnings were, and what was done** (the same run):

- **Minify CSS and JavaScript: done.** The stylesheet and the scripts are served minified (`make assets`, esbuild as a tool of `tools/go.mod`, the output committed in `internal/render/assets/min`, CI holding it to the sources). Gzipped, `app.css` went from 23.6 to 11.2 KB and `enhance.js` from 20.4 to 10.0 KB.
- **Unused CSS, the biggest part of it: done.** The icon stylesheet was 15 KB gzipped of which a page used a few lines (98% unused), and the icon font 120 KB of which it drew a few glyphs. An app's icons are known when it starts (a page's `Nav.Icon` and an `ExternalLink.Icon` are the only ways a name gets in, and `Compile` checks both), so the font is cut to those and the ones the library draws itself, and the stylesheet has a rule for each: 5 KB and 0.7 KB for the demo, one request. No icon is left out for an app that names it (a test names all 2,001 and checks each glyph, and every glyph was compared in Chromium with the whole font's). *Considered and dropped*: shards of 32 icons by code point, loaded by `unicode-range`, which needed no cutting at run time: the demo names 25 icons that fall in 18 of the 44 shards, so a page loaded 19 font files and 70 KB, and on HTTP/1.1 the round trips cost more than the bytes saved.
- **(Superseded: there is no font now.) The font is cut by vendored code, not a dependency.** `github.com/tdewolff/font` does the cutting (CFF subsetting, with a WOFF writer), and it has no release. The decision is to vendor what is needed (`internal/sfnt`, cut down to reading a CFF font and writing a subset, with the license kept and what differs listed in `VENDORED.md`), and not to depend on a module with no version. Vendoring it found and fixed two bugs that a dependency would have left in: offsets of three bytes written wrong, so that a font of more than about 340 icons was one that a browser refused; and a modification time of "now" in the font, so that the same font was different bytes on every start and the address of an asset, which has a hash in it, differed between two instances of one app.
- **Render-blocking on a page with no editor: not caused by HTTP/1.1, and cut.** The three blocking resources (the stylesheet, the icon stylesheet and `prefs.js`) start within about 12 ms of each other, so they already load in parallel, and a stylesheet has to block or the page flashes unstyled. HTTP/2 saves connection set-up on a real network and is the deployer's server to speak (Go's does over TLS); it cannot be shown on a plain-HTTP localhost. What helps is fewer bytes and fewer requests, which is the icon font and the minifying above, and now: `prefs.js`, which sets the stored theme before the first paint, is **inline**, in front of the stylesheets (`early()`), where a file was a request that the first paint waited for. The policy allows it by its hash (`script-src 'self' 'sha256-…'`, `Renderer.ScriptHash`) and no other inline script, which is no looser than the `default-src 'self'` it replaces for scripts. It costs about 0.7 KB gzipped in each page where a cached file cost none, for a request fewer on the first one; it was judged worth it because the page that waits for a file is every first page. The icon font is **preloaded** as the head is read, and no longer waits for the icon stylesheet to be read and found to name it. Measured with Lighthouse on the landing page: the longest leg of the dependency chain from 179 to 44 ms, and `prefs.js` out of the render-blocking list.
- **The editor's chain of files is asked for as the head is read, at low priority.** The entry module imports chunks and they import others (a chunk is found only by reading the one before it, up to six deep), and its stylesheet names the icon font. `tools/monaco` now writes the static import closure and the font into `manifest.json` (`preload`, `fonts`), and a page with an editor links them: the font as `preload`, the modules as `modulepreload`. The longest leg of the chain went from about 1,380 to 720 ms. *The first try asked for the modules at the priority of the stylesheets and was worse*: they are a megabyte and contended with the render-blocking stylesheets, so first paint moved from 0.3 to 1.1 s (variants measured one at a time: the font alone is free, the modules alone cost 0.3 s). A page draws a plain textarea first and the editor replaces it, so the modules are not needed for the first paint, and `fetchpriority="low"` keeps first paint at 0.3 s.
- **Splitting the stylesheet and the script by area: not done, and smaller than it looks.** `app.css` is not organised by area: the rules of one component are in several sections, and about 8 KB (the phone layout) and 7 KB (forced colours, high contrast, display preferences) cut across all of them, so splitting means moving rules between files with the order of the cascade at stake, for a saving of about 3 to 5 KB gzipped on a page. The clean blocks (Markdown, the editor and the diff, upload) are the place to start if it is wanted.
- **Unused JavaScript.** On the landing page it is the visitor's browser extension. With an editor it is Monaco, about 900 KB, which is unused until its features are, and is not reduced without dropping them.
- **The editor page's Largest Contentful Paint (1.2 to 1.4 s) is the editor's load time, and is accepted.** In the trace that scored it the page had text at 119 ms (first paint) and the editor's first line at 286 ms (*observed*): the 1.4 s is Lighthouse's simulation of fetching the editor over a throttled link (10 Mbps and 40 ms of round trip, for the desktop preset). Two candidates compete for it: the server-rendered textarea, which paints about 130 ms after the first byte, and Monaco's first line. When Monaco replaces the textarea the textarea is no longer a candidate (the trace has an `Invalidate` event), and Lighthouse then includes everything that was loaded before the editor's line painted, which is the editor's one megabyte. Whether a run scores 0.4 s or 1.4 s is a race between the two on a fast machine (the same page, the same code: 0.4 to 0.5 s in some runs and 1.3 s in another, depending on whether the script arrived before or after the textarea's paint), and no change here decides it. So the number is bounded by the bytes of the editor, which were measured: 1,038 KB gzipped for the static part (the core is 2.7 MB of that; the editor's features are 1.2 MB, and the largest of them are inline completions, suggestions, find and hover). *Done*: the icon font went out uncompressed, 153 KB for 75 KB, and is gzipped. *Not done, by measurement*: dropping Monaco's LSP client and sixteen features that the editor does not offer a reason to have (inline completions, sticky scroll, the colour picker, code lenses, inlay hints, drop-and-paste, the WebGPU renderer and others) saves 97 KB gzipped, 9%, about 0.1 s of the simulation, and is a removal of features for it; Brotli saves about 20%, and was done afterwards (next entry); Chrome asks for it only over HTTPS, so a run against plain `http://localhost` does not change. A page with an editor draws the text in 0.3 s; the metric is the editor's.
- **Brotli, for everything that is compressed, with `github.com/andybalholm/brotli` as a direct dependency.** A client that takes Brotli (Chrome and the others do over HTTPS, and say so in `Accept-Encoding`) is sent it, and one that takes only gzip is sent gzip: `assetserve.Negotiate` picks by the client's own qualities, Brotli among equals, each coding with its own ETag. *Files* are compressed when they are built, at the best level, which takes seconds for the editor's megabytes: `tools/precompress` writes `name.js.br` beside each text file of the embedded assets and of the editor (the copies are committed, and a test fails when one is stale), and the renderer reads them. A file the app makes when it starts (the icon stylesheet) is compressed the first time it is asked for. *Responses built per request* (pages, the search, exports) are gzip, not Brotli, even for a client that takes both (decided 2026-11-06, after trying level 5, then measuring): on a 64 KB page gzip's default takes 0.9 ms for 11.5 KB, Brotli level 4 takes 1.6 ms for 11.1 KB and level 5 2.5 ms for 10.3 KB, and the page takes about 1 ms to build, so Brotli at a level worth having was more CPU than the page, for a tenth of its bytes. The files are where the bytes are, and they stay Brotli. The streaming flush is as it was. The editor page is 959 KB over the wire in Chromium over HTTPS, from about 1.14 MB with gzip, and the landing page is 10 KB. *The dependency*: Google's own Go binding wraps the C library with cgo, which would put a C toolchain on everyone who imports this library, so it is the pure-Go port. It is versioned (v1.2.6), widely used, and was already in `go.sum` as an indirect requirement; `go.mod` gains no new module. It is the one direct dependency that is not the standard library or a template engine, besides Prometheus and Goldmark. The copies add 2.7 MB to the repository and to a program that imports the editor.

## The page says what it was built with

**Decision:** every page has `<meta name="generator" content="webui">` in its head, and the page script (`enhance.js`) says so in the browser's console, once for a tab, in one `console.info` with a link to the repository. `App.NoConsoleMessage` leaves out both. Decided 2026-11-05.

- **Why**: a developer who opens the console or the source of a site that interests them is the person most likely to want to know what it was built with, and a line there is the cheapest way to reach them. It is a convention (sites say who built them in a console message and a generator meta) and not an advertisement a visitor sees: nothing is drawn.
- **One switch, two marks.** The console line is shown only where the generator meta is, so the meta is the mark and the switch together: an app that sets `NoConsoleMessage` sends neither and nothing says anything. There is no second mechanism to keep in step.
- **An opt-out, because it is a library's words on someone else's site.** A mark that cannot be removed is one that a careful app would patch out of the script or avoid the library for. A flag costs a field, and an app that has a reason (a product that is not to say what it is built with, a page that is an embedded view) has a way to say so.
- **`info`, not `log`, `warn` or `error`.** Lighthouse (and other tools) count `console.error` against a page's Best Practices score, and a warning is read as one, so the line is `info`, which none count. It is the only line the script puts in the console.
- **Once for a tab, not for each page.** A followed link is a new page, and this library's navigation is page loads: a line on each would be a console of nothing else. It is kept in `sessionStorage` (the tab's, so a new tab says it again), and without storage it is said each time.
- **Not the version.** It would be in every page's source, and a version is what an attacker looks up. The line says what, and where to find out more.

## A Guard is asked once for an address in a request

**Decision:** within one request the Guard of a page is run once for an address, whoever asks, and every part of the request is told the same answer. The cache is on the request (`Request.verdicts`, `internal/runtime/verdict.go`), keyed by the page and the values of its own arguments, and it is the one place the Guard is run for an address: `admit` (the request for the page and every in-process request that asks whether a link may be followed), the sidebar's bare check, a navigation entry, and a breadcrumb. The Guards of the sidebar's pages run at the same time, at most eight at once. Decided 2026-11-06.

- **What it found.** The Guard of one address was asked by five unrelated paths at different moments: a table of twelve rows leading to three pages ran the Guard of those pages thirteen times, and the overview of the demo ran the page Guard eighteen times in one request. The sidebar asked the Guard of every page one after the other, and asked again for the page being drawn.
- **The race.** Asked at different moments, a Guard that changed its mind in the middle of a request (a session that ended, a role that was taken away, a flag that flipped) gave a page that disagreed with itself: an entry in the sidebar for a page whose link had been left out, or a link to a page whose entry was hidden. `TestAGuardThatChangesItsMindGivesAPageThatAgreesWithItself` holds it: a Guard that says yes once and no after gives a page that has all nine ways to the page or none. Whoever asks first decides, and the rest agree.
- **Why not a longer cache.** It lives as long as the request and no longer: a Guard is the application's word about this visitor now, and a cache across requests would be a place for a revoked permission to survive. A verdict that came of a visitor who left, or of a deadline that ran out (a breadcrumb has one), is not kept, since it says nothing of the Guard.
- **A panic is a verdict too.** A Guard that panics is run once and the panic is raised again for each part that asks, as when each ran it: the request that is for the page answers 500, and a link to it is left out and logged. `newWorkerPanic` carries it without wrapping it twice.
- **What it is not.** It is not faster in the library: the demo's allocations went up about one per cent, since its Guards are cheap and its links seldom repeat; the saving is the application's, a Guard that reads a store run once and not once per link, and the sidebar that waits for its slowest Guard and not for the sum (six Guards that take 3 s each: 21 s before, 0.03 s with the test's barrier). The in-process request that asks whether a link may be followed (about 7 µs and 22 allocations) is kept: it is the same path a real request takes, so what a link says and what the page says cannot differ, and skipping it was measured at 3 to 9% of a page, not worth a second way to decode an address.
- **Concurrency is now documented.** The sidebar's Guards were asked one at a time; they are asked together now, so a Guard is called from several goroutines. Panels already ran concurrently and their Guards with them, so a Guard had to be safe for it; `Page.Guard` says so.

## The pieces of a page that are on it hundreds of times are Go, not templ components

**Decision:** an icon, a sidebar entry, a table row and a table cell that holds plain text are written by Go functions that return the markup (`Icon`, `NavItem`, `Renderer.tableRow`, `Renderer.cell`), and not by templ components. Everything else stays templ. The `.templ` files are the sources and are edited; `*_templ.go` is regenerated (`go tool templ generate ./...`) and never by hand. Decided 2026-11-06, with the numbers below.

- **Why.** The profile showed about 40% of the objects allocated to make a page to be templ's own plumbing, and not the library's logic. Every component call, even one with no children, costs a closure, a `GetChildren`, and a `ClearChildren`, which is a `context.WithValue`; every `class={ ... }` with expressions builds a slice, runs `RenderCSSItems`, and makes a `cssProcessor`; a cell of plain text went through five components. An icon is on a page dozens of times, a sidebar entry on every page, and a table has a row for each row and a cell for each column of it.
- **What it costs to write one in Go, and why it is safe.** The markup is written by hand, so it can differ from the component's in a byte nobody reads (a space, an escaping, a sanitised address). So each is held to what it replaced: `Icon` and `NavItem` to the output of the templ components they replaced, kept as a table of cases (`leaf_test.go`, with the cases that make a difference: classes that repeat, a title with quotes, an address with a `javascript:` scheme, text with every character that is escaped); `cell` to the components it falls back to, drawn for 1,500 combinations (`cell_test.go`); and the whole of it to `main`, byte for byte, on every page of the demo for an editor and for a viewer (`TestSnapshot`). That last one found a space that templ writes after the cells of a row and that no other test noticed.
- **What stays a component.** Any cell that is more than plain text (a badge, a bar, a link, a moment, a chart, text that keeps its lines, a value that may be empty), a row's buttons, and everything in a form. A cell takes the fast path only when it is plain text, and falls back to the components for the rest, so what is written for a rich cell is what it was. Forms were left as they are: their inputs carry many attributes and a validity attribute spread, and a rewrite was a lot of markup to get wrong for a small saving.
- **An icon is made once.** The icons that the library draws, and the ones that an app names, are bounded, so `Icon` keeps the markup of each by name and class. A title is the application's words and is not kept.
- **Measured** (the demo's nine pages, five runs each, `main` and the branch back to back): allocations -31%, bytes -13%, time -15%; the page of a bare editor -51% allocations and the table of the audit log -58%. `/`, `/device` and `/settings` are -25%, -28% and -24%, a little under the -30% that was aimed at, since their forms and their rich cells still go through components.


## Every error the library returns is a name, and a Compile problem has a kind

**Decision:** an error in this library is a named package-level value or type, or wraps one with `%w`. `errors.New` is only the value of a package-level `var ErrX`; `fmt.Errorf` is only with `%w`; a `panic` carries an error value; nothing decides on an error's words. `test/errors_test.go` reads the source of `pkg/` and `internal/` and fails on a break of it, with no list of exceptions. A `CompileError` has an exported `Kind`, one of nine (`ErrMissing`, `ErrNil`, `ErrDuplicate`, `ErrOutOfRange`, `ErrInvalid`, `ErrConflict`, `ErrMisplaced`, `ErrUnknown`, `ErrUnavailable`), and an unexported cause, and unwraps to both. Decided 2026-12-09.

- **Why.** The review of the ID change found a function that returned a string for a problem, and a message that said nothing. The same was true of about 150 problems that `Compile` reports: four strings and no kind, so a program could only tell one from another by its words, and the cause of one (an ID that is not valid, an origin that is not one) was flattened into text with `%v`. A rule that is only a convention is broken the next time someone is in a hurry, so it is a test.
- **A kind per recurring problem, not an error per message.** About 150 messages fall into nine sorts, and the sort is what a caller can act on; which declaration it is, is `Detail`, and it names a page, a field and a label, which are not values. `viewValidator.add` takes the kind as its first argument, so a problem with no kind does not compile.
- **The cause stays in the chain.** `errors.Is(err, args.ErrIDUpperCase)` and `errors.Is(err, ErrInvalid)` are both true of a tab with an ID that has an upper-case letter. `Error()` is unchanged, so every page that shows the problems and every test that reads them is unchanged.
- **Exported only where a program can receive it.** A kind, `ErrNoApp`, `ErrArgsType` (a panic of `ArgsOf` carries one), `ErrFileTooLarge` (what an action's read of a file fails with, which was matched by its words in the runtime and is now `errors.Is`), `ErrEditorNotInstalled`, and the few that `Compile`, `Outcome` and `SearchRows` return. An error that nothing outside can receive stays unexported. An internal error that an app can receive is re-exported as the same value, so `errors.Is` works with either name.
- **Words are kept where something pins them.** `internal/args` says its errors in the same words with a kind behind them (`argError`), the origins' reasons are the same sentences, and the panic of `ArgsOf` has the same text: only its type changed, so a program that recovers it and compares it with a string is the one that breaks.
- **What is not an error.** What a visitor reads ("Must be at most 5", "Something went wrong") is interface text.

## A name is spelled out, and means one thing

- **`Description`, and `Descending`.** `Desc` was the description of ten panels, the line beneath a search result and, on `PagedQuery`, "sorted descending": one abbreviation for three meanings, and `App` already spelled the first one out as `Description`. Each is its whole word now (`Hit.Description` is still the line beneath the title, and says so in its doc), so a reader never has to know which `Desc` a field is. The `ir` fields follow, so that one thing has one word from the declaration to the IR; the renderer's own props keep theirs, a layer of its own (`terminology.md`).

## A file that a visitor sent is one type

- **`FileHandle`, for a `File` and for a `FileUpload`.** There were two: `Upload` (a `File`'s, held in memory, with `Data`) and `FileHandle` (a `FileUpload`'s, streamed, with `Reader`), both "a file a visitor sent", with `Name`, `ContentType` and `Kind` twice, and a `ContentType` that meant two things under one word (found by reading all of it, or by the first 512 bytes). `Upload` is gone. A `File`'s `Store` takes a `*FileHandle[M]` (nil is still a file that is removed) whose `Reader` reads what the form holds, so a `File` costs the memory that it did; a `FileUpload`'s streams as it did. `Options` is what the visitor chose beside this file, and a `File` has none: its handle is a `FileHandle[struct{}]`, since what is chosen beside a `File` is the form's other fields, which `Store`'s model already holds (the first version gave a `File` a copy of the form's model as its `Options`, which read as options of the file and was not; the review said so). `Path` is "" for a `File`, which offers no folder; `RawName` and `DeclaredType` are filled for both. There is no `Size`: it was `len(Data)`, `MaxSize` is checked before `Store`, and the end of the reader says it. `Kind` is a text kind only for a `File`, which reads the whole of the file to tell; a `FileUpload` refuses those in `Accept`, as before. `thumbnail.Make` takes the kind and a reader.

## An Observer takes one event

`Observer` had seven methods, one for each thing the app tells (`Begin`, `Load`, `Action`, `Export`, `Search`, `SearchFailed`, `NavFailed`), and an interface that a program implements cannot grow: a method added to it is a method that every implementation that was written before is missing, so it no longer builds. A library that is told "a new thing happened" for years, as the metrics of the app grow, could add none without a breaking release.

It is `Observe(Event)` now, and `Event` is a sealed interface of small structs (`RequestStarted`, `RequestFinished`, `LoadFinished`, `ActionFinished`, `ExportFinished`, `SearchFinished`, `SearchFailed`, `NavEntriesFailed`) that only the library makes. An Observer tells them apart with a type switch, and the interface never changes. **What a new kind of event costs an Observer that was written before it:** nothing. It is a new struct that an existing `Observe` meets in the `default` branch, or in no branch: it still builds and does not see the event, so the release notes list what is new; a field added to an event is not a break either, since the library builds events and an app only reads them. An app that lints its type switch for exhaustiveness is warned, and not stopped. What it costs the one who does want the event is one case.

The kind of a load, the result of an action and the format of an export are closed sets, so they are `uint8` with a `String` that says the name a metric labels them by (`observe.LoadKind`, `observe.ActionResult`, `observe.ExportFormat`): a program compares a constant and does not spell a string, and the names that `pkg/prom` labels by are the ones it had. The runtime still tells the plain names, from constants in `internal/ir`, and the root package makes the events of them where the app is lowered, so the runtime does not know the public types; a test checks that every name the runtime can tell has a type, since one that had none would be left out without a word. **An app has a slice of them.** `App.Observers` is a `[]Observer`, each told of every event in the order given, since a program that counts with Prometheus and also keeps an activity log would otherwise write the same fan-out in every app, and since one `Observe` that takes the events it cares about and ignores the rest is what makes several of them cheap. An `Observer` that panics is recovered and logged, and the others are told all the same: what is counted is not a reason for a request to fail. They are called one after another, in the request, so `Observe` must not block, which the docs say. **`Observe` takes no context, and an event carries no visitor.** `Observe(ctx, Event)` was built and dropped. An Observer is often written by someone other than the app's author, and a context hands it everything that the request's middleware put there (the visitor, a session, a token) and whatever is added to it later, which is personal data that the library cannot see and the Observer should not be given by default. The API is locked to what each event says it includes, so an event can be read without wondering what else it leaks, and a field is added to an event only when every Observer should have it. What this does not serve: an audit log that needs to know who did what. That belongs in the app's own `Action.Run`, which has the request's context and knows the visitor; an Observer counts and logs what happened to the app. Putting the identity in the events was weighed and dropped too, since the library would then have to know what a visitor is. A `nil` Observer is an `ErrNil` at `Compile`. **They are called in the request, one after another, and not each in a goroutine of its own behind a channel.** A goroutine and a bounded channel for each would keep a slow Observer from slowing a request, but it needs a policy for a full channel that no one answer suits (dropping is right for a counter and wrong for an audit log), a context that is not cancelled when the request ends, a way to stop and drain them when the program does (the compiled app is an `http.Handler` with no `Close`, so there is none), and tests that wait for events; and a panic is recovered per call whichever way they are called. So an Observer that must not slow a request makes itself asynchronous, with the policy it needs, and the library's calls stay ordered, in the request, and with nothing to shut down. Dropped: an exported `webui.Observers(a, b)` that makes one of several, which is a second name for what a slice field says; and a hook function for each thing (`OnLoad`, `OnAction`), which is the seven methods again, and an interface of them that cannot grow; and an `ObserverFunc`, which is a convenience that the program can write in a line.

**The Observer and its events are a package of their own, `pkg/observe`.** They are about forty exported names (the interface, eight events, three sets and their constants), and most programs never write an Observer: they count with `pkg/prom` or do not count. In the root package they would be a screen of names to scroll past in every reader's documentation, which is what the `Lang*` constants were (see "The language constants and the thumbnail helper were packages of their own"). `pkg/observe` depends on nothing but `internal/correlation`; `webui` takes `[]observe.Observer` in `App.Observers`, and `pkg/prom` no longer imports the root package. There is no alias for `Observer` in the root package, since a name that is spelled two ways is one thing with two names. What it costs: a program that writes an Observer imports one package more, and the root package's own docs point to it.

**Every request has a `CorrelationID`, in its events, its log and the callbacks of the app.** Events of one request (it started, a load ran, an action was answered, it finished) are told separately, and an Observer that keeps a log has nothing to join them by; nor has an app that calls other services anything to hand them as a trace identifier. When the library receives a request (a page, the search, the framework's own routes) it makes a random 128-bit identifier, as 32 lowercase hexadecimal digits (the form of a W3C trace-id), and puts it in the request's context. Every context that the app's own code is handed derives from that one (the runtime makes none of its own, and a test pins that), so `observe.CorrelationID(ctx)` reads it in a `Load`, a `Run`, a `Guard` or a `Format`. Each event carries it in `CorrelationID`. `App.Logger` is wrapped with a handler that adds `correlation_id` to a record that is logged with such a context, and the runtime logs with the request's context (`ErrorContext`), so a line that is about a request says which. It is the one thing that the context gives an Observer, and it is what the library made and not what the program's middleware put there, so the reason for leaving the context out of `Observe` (it would expose whatever is in it) does not apply. Decisions: the library always makes its own and does not take one from a header such as `X-Request-ID` or `traceparent`, since a visitor who chose it could make two requests one or fill a log with a forged value, and a program that joins an upstream trace reads the header in its own middleware and sets it on its calls itself; it is made for every request, with or without an Observer, since it is the app's trace identifier and the log's before it is the Observer's (a 16-byte random read for a request); and it is a string and not a named type, since a program holds it only to print or send it. A line that is not about a request (one made while the app is compiled) has none.

**`observe.Logger` writes the events, and `App.Logger` stays.** An activity log is the first Observer that most programs would write, so `observe.Logger(*slog.Logger)` is one that is made: one structured line for each event, with its `CorrelationID`, at the level the event is worth. `App.Logger` is not replaced by it, since the two say different things. The runtime logs about forty things that are not events: a render that failed, a panic with its stack, a Guard or a Format that panicked, a link that cannot be built, an export that was cut, a Markdown drawn without colour. They are for whoever runs the program, they have no stable shape (a message and what is attached to it), and an Observer is handed to code that others write. Replacing them means either about forty event types that would each have to stay as they are, or one `Diagnostic{Level, Message, Attrs}` event, which is `slog` with a second way in; and a stack or an error text would then be handed to every Observer, which is what leaving the context out of `Observe` was for. An Observer that panics also has to be logged somewhere that is not an Observer. So there is one place for what went wrong inside the app (`App.Logger`) and one for what the app did (`App.Observers`).

**Events are named by one grammar, `<Subject><Outcome>`, and every operation is a Started and an end.** The Subject is one of the app's operations (`Request`, `Load`, `Action`, `Export`, `Search`, `SearchPage` for one page's Search, `NavEntries`; where it is a callback of the app it has that callback's name). The Outcome is one of three words, with one meaning each: **`Started`** (the operation began; it says which one it is: `Page`, `Kind`, `Format`), **`Finished`** (it ran to its end, and what it came to is a field: `Status`, `Result`, and never another name), **`Failed`** (it ended in an error of the app's, and carries the `Err`). A `Started` is ended by exactly one `Finished` or `Failed`, so an Observer can count what is in flight for any operation and not only for requests, and an operation that is cut short has no end that is missing: a visitor who left makes it `Failed` with `context.Canceled`, which an Observer that counts failures leaves out. An action whose `Run` returned an error is an `ActionFailed`, so `ActionResult` is the six results of an action that was answered (`prom` still counts the error under `result="error"`). That gives nineteen events: `Request` (Started, Finished), `Load` (S, Fi, Fa), `Action` (S, Fi, Fa), `Export` (S, Fi, Fa), `Search` (S, Fi), `SearchPage` (S, Fi, Fa), `NavEntries` (S, Fi, Fa). A request and a whole search have no `Failed`: a request is answered whatever its status, and a search is answered with the pages that failed left out of it, which is why a page's part is a subject of its own (`SearchPage`) and the whole search is not mixed with it. `TestEveryEventIsNamedSubjectOutcomeAndHasItsOutcomesFields` refuses an event that is named otherwise, or that lacks the fields of its outcome, or whose `Started` has no end.

**An operation has an `OperationID`, which its Started and its end carry alike, and every event has the request's `CorrelationID`.** The two are for two joins: the `CorrelationID` joins everything that one request did, and the `OperationID` joins a `Started` to the `Finished` or `Failed` that ends it, in a log (`observe.Logger` writes both as `correlation_id` and `operation_id`), without counting or ordering. It is the same name on all three events of a pair, so one filter finds the pair. It is 64 random bits, as 16 hexadecimal digits (the form of a W3C parent-id), made when the operation starts by the adapter that makes the events, so an app with no Observer pays nothing for it. It is named `OperationID` and not `SpanID` on purpose: it is not an OpenTelemetry span, it does not nest and it has no parent, it only joins the events of one operation, and a tracer that is built on the events makes spans of its own. A `Finished` and a `Failed` also carry `Started`, the time that its Started was told, so a duration does not need the Started to be kept. Why not an `ID` on the Started and a `StartedID` on the end: two names for one thing, and a log that is searched for one of them would not find the other. Why random and not a counter: a counter repeats after a restart, and across the instances of a service, and a log that outlives either would join two operations that are not one. Why these forms: a program that wants to trace the request can hand the `CorrelationID` to a tracer as its trace identifier, or send it on in a `traceparent` header, without translating it; whether the library should accept a `traceparent` from the request is not decided here, since a visitor who chose the identifier could make two requests one.

Before this, the names were `PanelLoaded`, `ActionAnswered`, `Exported`, `Searched`, `SearchFailed` and `NavFailed`, each with its own verb, and the outcome of a Load and of an action was a field while that of a search was a name.

**Closed sets are `uint8`, open vocabularies are strings.** `Tone` and `CardLayout` were strings (`"ok"`, `"warn"`, `"bad"`, `"scroll"`), which gave an app a wire format to spell, and a string that no constant names compiled. They are `uint8` with the default as the zero value (`ToneNeutral`, `CardsGrid`), as `Role` and `FileKind` already were, and the names are in the renderer, where a tone is a CSS class. The same type is in three layers (the public one, the IR's and the components'), converted by type, so a test pins that they have the same values; the components' `TonePrimary`, which the public set has not, is the last. `Color` stays a string because a standard supplies it and the library does not know the set; `Language` was a string for the same reason and is an integer now, since the set is known and the library maps it (see "`Language` is an integer in `pkg/lang`"). What it costs: an app that kept a tone as a string (read from its own data) maps it to a constant itself, which is the one place that it spells the names; and a `uint8` can still be out of range, so `Cards.Layout` keeps its `Compile` check. Why no `String` method: nothing prints a tone, and a method is API that has to stay.

**`fontawesome.ByName` finds an icon by its Font Awesome name, in the package that has the icons, and is a function.** An app that reads an icon's name from its configuration (a list of links, each with `"icon": "cloud"`) could not make a `webui.Icon` of it, since each icon is a package-level variable and Go cannot find one by name at run time; the way out was to parse the comments of the generated file, which is not an API. `ByName(name) (SVG, bool)` is generated with the values by `tools/fontawesome` (so it is never stale: `TestByNameFindsEveryFontAwesomeIconByItsName` fails when it is). **Where it lives was decided by measuring, not by the issue's guess** that a separate package was needed to keep it out of the programs that do not use it. A program that names `fontawesome.House` and builds to 7,855,767 bytes is 7,855,767 bytes with `ByName` as a generated `switch` in the same package, and 7,856,610 with it as a package-level map: the linker drops a function that nothing calls, and what only it refers to (a map is dropped too, with a few hundred bytes left). `cmd/demo`, which does not call it, is 39,251,611 bytes with it and 39,251,619 without. A program that calls it grows by about 1.4 MB with the `switch` (9,249,409) and 1.34 MB with the map (9,190,938): that is every icon's outline, which is what a name that is read at run time can be, and the docs say so. It is a `switch` and not a map because it costs nothing when it is not called and builds nothing when it is. A package of its own (`fontawesome/lookup`) would have been a second import and a second name for one thing, for a cost that is not there. **It returns the concrete `SVG`** that every value of the package is, and `false` for a name that has no value: no fallback icon and no panic, since a library that substitutes an icon hides a typo in the app's configuration. **It finds what has a value**: the names of the icons that Font Awesome ships (it ships some of its aliases as icons of their own, `"times"` as well as `"xmark"`, and those are found); a name that it gives only as an alias, with no icon of its own, is not, and the library does not add aliases from the package's metadata, which would be a second name for one thing. **The gap between the two highlighters is settled language by language, and each decision is a table the generator reads (`internal/langs/gen`), so it can be reviewed and reversed by a line.** The owner walked through every language that is not in both and chose, for each group: (1) **A grammar of our own for the editor, only for an established syntax that is stable and very unlikely to change**, since each is ours to maintain: TOML, diff, Makefile, nginx, HTTP, TeX and Haskell (`tools/monaco/src/languages`, one Monarch file each, 0.4 to 1.8 KB, lazy-loaded like Monaco's own, so a client downloads only the one it shows; written for this repository so no licence is carried; highlight only, no folding or completion; `build.mjs` fails if Monaco ever registers one of the ids, so ours is dropped on purpose). The stable ones still unwritten, to be written when someone needs one, are cmake, erlang, fortran, vhdl, matlab/octave and nasm; the ones that are still moving (zig, typst, nix, cue, jsonnet, rego, promql, puppet) are not to be written. (2) **Approximate for the editor with a relative's grammar** (`editedAs`, 71 languages): Terraform as HCL, Vue and the HTML template languages as HTML, the Lisps as Scheme, Elm and Idris as Haskell, the INI-shaped configuration formats as INI, and so on. (3) **Approximate for the server with a relative's lexer** (`servedAs`, 18 Monaco-only languages): `less` as CSS, `mdx` as Markdown, `qsharp` as C#, `apex` as Java, `razor` as HTML. A Monaco-only language with no honest relative (aes, csp, cypher, ecl, flow9, lexon, pla, redis) is refused where the server is asked for it, because a wrong colouring is worse than none. (4) **No constant at all for 66 esoteric, toy or vendor- or game-specific chroma lexers** (`noConstant`: Brainfuck, HolyC, Z80 assembly, MCFunction, SourcePawn, Hexdump...): a constant is a public symbol and a row in every name table, for a language that an app will not put in a column or an editor. A Markdown fence that names one is still coloured, by chroma's own names and aliases (a map lookup, never chroma's file-name fallback), so the cost is only that a future `Code` column cannot show them; adding a constant later is free and removing one is not, which is why the list is short. **An approximation is highlighted as its relative and is right for the syntax the two share, and wrong for what only the language has**; it is never given the relative's language service (`pkg/webui` chooses a service by the constant, so a Vue editor is not an HTML one), but the id the editor is made with is the relative's, so on a page that also has an editable HTML editor, the HTML worker's features reach a Vue editor too. Each fallback is noted where it is declared: in the generator's tables (with what the relative lacks), at the constant in `pkg/lang/lang_gen.go` (`Terraform // the editor highlights it as hcl`), and at the entry in `internal/langs/langs_gen.go`; a test counts them. **What stays refused at `Compile`**: the 94 chroma-only languages that are neither approximated nor removed, for `Editor` and `Diff`, and the 8 Monaco-only ones above for `Code`. Not done: a `Names()` list (the `false` of `ByName` is how an app validates a name, and adding is free later, removing is not) and brand or regular styles (the package is solid only). An app whose configuration may name only a few icons should keep a map of its own, which costs the icons in it and no more; the docs say so.

**`Language` is an integer in `pkg/lang`, with the languages of both highlighters, and `lang.ByName` finds one by its name.** A `Language` was Monaco's id, a string, in `pkg/codeeditor/lang`, with the type in the root package. That was right while one highlighter (the editor) used it. With chroma colouring Markdown on the server, and a `Code` accessor to come that it also colours, a language is a thing the library has two names for: Monaco's id, and chroma's lexer. Neither is the language, so the type is the integer that the two are looked up by (`internal/langs`, generated), and the package that holds it is `pkg/lang`, which depends on nothing and is not named for a vendor (the move to `pkg/codeeditor/lang` was made because the ids were Monaco's own, which is no longer so). `webui.Language` is gone, since the type and its constants are one thing. It is the union of Monaco's languages and chroma's 297 lexers, less 66 that are not worth a constant (below): 257 in all. 66 are in both highlighters; 26 are Monaco's alone (`less`, `razor`, `qsharp`...); and 165 are chroma's alone (`lang.Awk`, `lang.Kotlin`...). **A language that the highlighter of its use lacks is refused at `Compile`**, naming the field and saying which highlighter has it, for `Editor` and `Diff` (Monaco) and, later, `Code` (chroma); an integer that is no language (`lang.Language(9999)`) is refused too. It is not a compile error of Go, because the type system cannot say it with one type, and `docs/AGENTS.md` asks for a `Compile` check only where it cannot; separate types per highlighter would have made the languages that both have satisfy two types. **`ByName(name) (Language, bool)` is `fontawesome.ByName` for languages**: a generated `switch` in the package that has the constants, free when it is not called, `false` for a name with no language and never a fallback. It differs on purpose in finding **aliases and ignoring case**, because a language has no single spelling in a fence or a configuration file (`"golang"`, `"js"`, `"yml"`, `"sh"`), and a lookup that found only `"javascript"` would have left every Markdown fence with a second table of its own; the fence now uses `ByName`, so there is one table of names, and the unknown-name lookup of #256 that cost 8 ms is still a switch. A name that two languages claim goes to the one that has it as its canonical name, then as a name of its own, then as an alias, and two claims of one rank fail the generator, which says which two. **The integers are assigned when `pkg/lang` is generated and change when Monaco or chroma is upgraded**: a program names a language by its constant or by `String()` and `ByName`, and does not store the number (the docs say so); `String()` is the canonical name, which is Monaco's id where the editor has one. Generated by `internal/langs/gen` (`make generate`) from `internal/langs/gen/monaco.json`, which `make monaco` writes from the pinned Monaco, and from the lexers of the chroma the library is built with; a test fails when they are out of date. What it costs: a breaking change (an app edits its import from `pkg/codeeditor/lang` to `pkg/lang`, and a `webui.Language("go")` is `lang.Go` or `lang.ByName("go")`); the root package has no `Language`. Not done: a `Names()` list (adding is free later, removing is not), stable integers, and `Language` for the language services (they stay keyed by the Monaco ids in `pkg/webui`).

**`Split` is the one layout for a row, and a View's share is set by `WithWeight`.** There were two: `Split` (a list of Views, equal) and `Columns` (a list of `Column{Weight, View}`), so that an app that wanted one column wider had to wrap every View in `{View: …}`, and a layout and a table both had "columns" (a table's `Columns` are its accessors). `Columns` and `Column` are gone; `Split` holds `[]Slot`, a `Slot` is a `View` or a View given a weight, and `Split{a, WithWeight(3, b)}` is 25/75, with `Split{a, b}` as it was. The option is `WithWeight` and not `WithWidth`: a weight is a share relative to the others, and the library has no width in pixels or percent (a column is never narrower than 280px whatever its share). It is a function and not a method, with the setting first: a method would be one more name on each of the 14 Views, and each option after it another, and `WithWeight(3, webui.Stack{…})` keeps the number beside the name where `webui.Stack{…}.WithWeight(3)` puts it after the literal. It returns a `Slot`, not a `View`, which is the guard: `Stack{WithWeight(2, v)}`, `Tab{View: …}` and `Page{View: …}` do not compile, and the test pins it by what `WithWeight` returns not being a `View` while every View is a `Slot`. A weight of 0 and a weight set on a weight are `Compile` errors: zero meant 1 only because a field's zero value had to mean something. `Group` was the layout's first name and is the accessor's now, which is why it was not taken back, and `Row` would have been a table's row. Not done: an option for a minimum width, per-tab options, a share for a table's column (its own element type, since `Table.Columns` is `[]Accessor`), and absolute widths. What it costs: a breaking change (`Columns` and `Column` are gone), a one-line sealed method on each View, and the rule that a place that takes options needs an element interface of its own.

## Markdown: a value that is markdown, set as markup by the server

- **`Markdown` is an accessor, and the panel that was called `Markdown` is `Document`.** The panel shows one text of a model; the accessor is a field's text that is read as markdown, as `Code` is one that is read as code. The same word cannot name both, and the accessor is the one that is a kind of value (`String`, `Code`, `Markdown`), so it takes the name and the panel is named for what a reader has in front of them. The rename is a break (pre-1.0), and takes the observer's load kind with it: `observe.LoadDocument`, label `document`.
- **It is read-only, a block, and only where a block fits.** A read-only field of a form and a column of a table (where it is the text, as a multiline `String` is, so that a cell stays a cell). A headline, the facts of `Cards` and a toolbar show one line, so it is refused there at `Compile` and not shown badly; the places that read it as a block in a view of items come with the view that has them. It has no Store: editing a text is an `Editor`'s job.
- **It is rendered by the one renderer, and the origins are named on the accessor only.** The rules are `Document`'s (no raw HTML, a link goes only to http, https, mailto or a path of the app, an image is a link unless its origin is trusted), and `TrustedOrigins` is a field of `Markdown`: the policy of a page lists those of every markdown field it declares, a `Document`'s included, and of every list of items. `Document.TrustedOrigins` is gone; it named the same thing a second time.
- **`Document.Content` is a `Markdown`, and not a `String`.** A `Document` shows one text of a model, and the accessor is what says how the text is written; with a `String` the panel said it is markdown and the accessor said it is text. This is also where another kind of text (LaTeX, HTML, a PDF) would come in: a `Document` of it takes an accessor of that kind, and the panel, which only places and frames it, stays. The cost is that a `Document` whose text is read from a `String` does not compile: the field is declared once as a `Markdown`.

## Code: a value that is code, coloured by the server

- **Code is an accessor, and not an option of `String` and not an `Editor`.** A value drawn in one place, `present()`, by its display, and read everywhere else (sort, filter, search, export) as text: a code cell is a display and a language, so it is an accessor beside `String`, `URL` and `Trend`, and works wherever an accessor does (a table column, a list or card field, a read-only field of a form). An option on `String` was weighed and dropped: a language is a property of the value, and a `String` with a `Language` that does nothing for a form field that is written is two things in one type. An `Editor` was dropped for a cell: it loads Monaco for a value that is read, and a table of 300 rows is 300 editors. `Editor` and `Diff` stay Monaco, for text that is edited or compared. `Code` is writeable in a form when it has a `Store` (below), which is why it is an accessor with a Language and not a cell kind.
- **The server colours it, with chroma, and does not cache.** The colours are in the first paint, so they need no script and are there for a reader who has none. Measured on 300 cells on this machine: bash 33 ms, JSON 24 ms, SQL 96 ms, and lexing dominates it. A cache of the result would pay for a few of those milliseconds and cost memory that grows with the data, so there is none.
- **`Language` has to have a server lexer, or `App.Compile` says so.** Of the languages of `pkg/lang`, the code editor knows more than the server does: eight (aes, csp, cypher, ecl, flow9, lexon, pla, redis) have no lexer of their own and no relative to colour them as, and `Code` refuses them with a hint (use an `Editor`, or a language the server colours). The ones that have a relative are coloured as it (less as CSS), as in a Markdown fence. The zero value is plain text, as in `Editor`.
- **Tokens that have no colour are not written, for Markdown too.** chroma writes a span for every token, and most of them (punctuation, names, operators, spaces) have no colour of their own in the stylesheet, so they were a span of the same colour as the text around it. A token whose class has no colour rule is written as text, and adjacent text is one run. One behaviour in `internal/highlight`, for a fence and for a cell, and not two: the HTML of 300 cells is 19% smaller for bash, 45% for JSON and 58% for SQL, and the time is the same. A test reads the stylesheet and fails when the table of classes that have a rule and the rules differ, so that a colour added to one and not the other is caught.
- **The code is on a backdrop, so a hovered row needs no colours of its own.** The first version drew the code on the page, and in the light scheme a number, a type and an attribute fell below 4.5:1 on the tint of a hovered row (4.12, 4.10, 4.34), and several below 7:1 for a visitor who asks for more contrast, so it had `--code-*-row-color` tokens and a rule for each. A block is on an opaque field (`--field-color`, with a border and the radius of a block's), which is also what shows the area of the code, and the colours are already tested at 4.5:1 and 7:1 on it: so the tokens, the rules and the test that read the hover tint went, and a test that the block's background is the field replaced them. What it costs: a box in every cell. No row is styled as selected in a table, so there is nothing else to measure.
- **A line is not wrapped.** Wrapped code is code whose lines are not the author's, and a wrapped `(` and its `)` can be on lines that say nothing of the structure. An item, a card and a field show all of the code and scroll sideways when a line is wider than they are. A Code in an item's line of facts is a fact of its own line, with no dot to lead it.
- **A table cell is the code when it fits and a summary with a button when it does not, and the cell chooses.** There is no option for it: a short query is the information of its column and should be read there, a script is not and should not fill a row, and which one a value is depends on the value and on the width of the column, which a visitor changes. The server says how big the code is (`--rows`, the lines, and `--cols`, the characters of the longest, a tab as two) and the stylesheet works out from the cell's own width (`container-type: inline-size`, `100cqw`, and `ch`, which is the width of a character of the code font) whether it fits: `--over` is 1 for a line wider than its place or more lines than `--tall-at` (3 in a cell; the Rows of a field, an item or a card). A style query on it draws the code's dialog inline when it fits (a closed `<dialog>` drawn as a block, over the browser's `display: none`) and leaves it closed, with the button visible, when it does not. A browser that has no style queries always draws the button, which works. It needs the container style queries, `sign()` and `@property` of current Chromium and Safari; the button and the dialog are the browser's own `commandfor` invoker, as the picture preview's is.
- **The code is in the dialog, once, a dialog for each cell, and no script is needed.** A dialog of its own in every cell was first dropped because the cell also held the code, so the page held it twice; now the cell does not, so the HTML holds as much as an inline cell did, and a closed dialog is not laid out. The first version had one dialog for the page, filled by script from the cell's code, and a button that script drew; it is gone, and so is the case that a page without script could not open the code. The summary is derived by the library ("3 lines · 84 bytes"): an app-supplied one is a second string that can disagree with the code and that a filter could match without the reader seeing why. What it costs: a dialog in the HTML of each row that has code, `ch` being exact for monospace text only, a cell of three lines or fewer that is not wide enough being a summary, and a first cell whose row is a link or a button (which cannot hold a button) being drawn as the plain code block.
- **A Code with a Store is the code editor inside its field, at the height of `Rows` lines, and not a button that opens a modal.** The owner first proposed a button that opens a modal with the full Monaco editor, and it was weighed and dropped for five reasons. It hides the value where it is reviewed beside the other fields of the form; it is the modal-only mode that was already rejected for the table cell, where it is the better answer only because a table has a row of cells and a form has a field; it saves no Monaco cost, since the script mounts every `[data-code-editor]` of the page when it loads, whether or not a dialog is shown; a `required` control inside a closed dialog cannot be focused, so the browser would refuse the submit with nothing to point at; and saving becomes two steps, with Escape meaning closing the dialog and Monaco's own Escape at once. The inline editor is an ordinary field: it posts as one, a required one is refused in the browser, the code is seen next to what it belongs with, it is a text box without script, and the Monaco script and its committed bundle are unchanged (the height is CSS). What it costs is a Monaco for each such field of a page, and a form of many would want the editor mounted when it is scrolled to, which is a change to the script and a rebuild of the bundle that was not made. An expand button was first left out, and was then asked for and added (next bullet): the inline field stays the default, and full screen is for the long edit.
- **Code that is read has one rule and one drawing, with its modes as flags; the editor is apart.** There were four drawings of code that is read (a cell, a block with a button beside it and a scrollbar, a plain capped block, the editor), each with its own CSS, and the card of a long query showed a scrollbar and pushed its button out. Now `codeView` (`draw.templ`) draws it all, and a `codeMode` (`codecell.go`) says what a place wants: `Dialog` (the id of the dialog, set: the code is the content of a dialog and a summary replaces it when it is over; empty: the code is drawn where it is), `TallAt` (more lines than this is "over") and `Cap` (a plain block's lines). Its three presets are the only place that says what a place is: `cellCode` (3 lines), `blockCode` (a field, an item, a card: `Rows` lines) and `plainCode` (a toolbar value, capped at `Rows` and scrolled). The rule is the table cell's: the code when it fits its place, and the summary ("3 lines · 84 bytes") with a button that opens the cell's dialog (`preview-dialog code-dialog`, the magnifying glass) when a line is wider than the place or there are more than `TallAt` lines; no scrollbar, no button when it fits. **Removed:** the `code-expand` button beside code that is read, `dialog.code-read`, `--code-lines` and the growth of a read block into the room a stretched form has (only the editor takes that room). **The editor** (`codeFull`, `codeEditorBox`) stays its own component, since it is mounted over a textarea by script and is not a way of drawing code that is read; its `code-expand` button (the expand icon) opens its large modal (`code-full`, the window less 16px each side, centred, the page dimmed, the same fade, `closedby="closerequest"`). The dialog is the code, once, drawn in place while closed (`dialog.code-full:not([open])`), so the button is `commandfor`/`command="show-modal"` and needs no script and nothing is moved when it opens: a Monaco editor that script mounted and the textarea in the form are the same elements. **The rules:** a save from the large modal closes it first (one capture listener on `submit` in `enhance.js`), because the form is inert behind a modal; the ways out are `Close` and Escape, and Monaco keeps its own Escape; the editor's button is always drawn (a phone has no hover) and over its corner; a place with no unique id for a dialog (a toolbar value, a first column that is a link) draws the code with no button. **`Rows` is the least height of an editor, and a form that is taller than its fields increases it:** a form in a Stack or a column beside a taller panel stretches (its foot at the bottom) and the height that is left goes to the editor; two code fields share it. Filling the space with no `Rows` was weighed and refused. **The switch's rules are scoped to `.switch`:** Monaco draws its scrollbar thumb as a bare `.slider`, and rules on that class gave it the switch's knob and pill shape (a test holds that no rule selects a bare `.slider`). Not done: the Fullscreen API. The no-script tricks are collected in `no-script-tricks.md`.
- **Monaco's scrollbar is Monaco's.** The theme gave the editor's slider the page's border colour (`scrollbarSlider.background`), which left its hover and active states Monaco's own and the three disagreeing, and gave it a look that is not the editor's. The line is removed, so the slider is drawn by Monaco's theme in each state. This is a change to the committed bundle (`make monaco`: rebuilding from unchanged source first gave byte-identical files, so the diff is this line and the new hash).
- **`Rows` is one option, with one reason for each of its two uses, and its default is an arbitrary placeholder.** For code that is read it is the lines above which the code is a summary and a button (a table cell's is 3); for the editor it is the least height. It first capped what is read and scrolled past it, which gave a scrollbar inside a card and a button that was pushed out, and was replaced by the cell's rule (the owner's choice: one rule, no scrollbars). 0 is 8, and **8 has no reason behind it**: it was chosen because something had to be, and the docs say so. It is to be decided on grounds of use (a follow-up bead holds it). This changed how a read-only Code in a form of the previous release is drawn: a block of more than 8 lines is now a summary and a button.
- **`Context` is on `Code` as it is on `Editor`, and one function checks both.** A language service for JSON, TypeScript and JavaScript is given what the code is checked against (a schema, declarations), and a Code in a form has as much use for it as an Editor does, so it is the same folder, with the same rules, read for the same languages, and a page's TypeScript service is still one program: two fields may not give one file two texts. The check was the method of `Editor` and is a function of both (`validateContext`); a Code with a `Context` and no `Store` is refused, as an Editor with no Store is, since only what is edited loads a service.
- **The language rule follows the use.** A Code that is only read is coloured by the server and needs a server lexer (the eight Monaco-only languages are refused); a Code with a Store is edited in Monaco and needs a language that Monaco highlights, so those eight are valid there and a server-only language such as PromQL is refused with a hint. A Code with a Store that a visitor may not edit is read, so it is shown plain, where the server has no lexer: that is the cost of the rule, and it is the right one, since the other (a language valid for both) would refuse most of the languages of an editor.
- **The editor's markup is drawn by one function for an Editor and a Code field** (`codeEditor` in `draw.templ`), so that what the script is handed cannot differ, and a test holds them to the same textarea. The field sits in a `code-body` wrapper because the Monaco script puts the message of an empty required editor in the nearest `.code-body`, and a field with none would throw on submit; keeping the class avoids a change to the script and a rebuild of the bundle. `minlength` is now written for an Editor too, since a Code can have a `MinLen` and the two draw the same textarea.
- **An `Editor`'s `Content` is a `Code`, and `Editor` has no `Language` or `Context` of its own.** The text, its language and its context were declared three times over (`Editor.Content`, `Editor.Language`, `Editor.Context`, and again on a `Code` that is edited in a form), so a language or a context was said in two places and meant the same thing. The owner chose to have one: `Content` is a `Code[M]`, which carries `Load`, `Store`, `Required`, `Rules`, `Language` and `Context`, and a text of no language is a `Code` with none. Weighed and not chosen: a `StringLike` interface accepted by `Editor` and `Diff` (a new exported value on the namespace, which the owner asked to avoid, and a rule for two `Code`s that name different languages in a `Diff`), and leaving it as it was. `Diff` is unchanged, since it takes two `String`s and a language of its own and nothing is said twice there; `Markdown` has no `Store`, so as the content of an `Editor` it would only read, which a `Document` already does. A `Code` in an `Editor` is checked by the editor's rule, not the server's: its language is one that the code editor highlights, with a `Store` or without, and `Rows` (the panel is as tall as the window) and `Help` (no label to show it beside) are refused. The plain-`String` editor is gone: one has to say `Code`, and leave `Language` out. What is not done is webui-47w, below: the panel, its height and its drawing stay.
- **`Editor` is not written over `Code` in this change.** An Editor is a Form of one String field and a Code field with a Store is nearly that, so an `Editor` could be a `Form` of one `Code`, and would delete its own drawing, its own panel, its own lowering and a field of the IR. It was left for its own change (a follow-up bead): an Editor is a panel with a Title, its own height (the window's, which a field must not have) and a Submit, and the viewer and the Diff share its language rules, so the move changes more than it removes and wants its own review.
- **Dropped:** a language per cell (a `Language` that is a function of the model; the column's language is one, and a value in another is a second column); line numbers and a copy button in a cell (a cell is a value in a row, and an editor is for working with code); colouring in the browser (a second source of markup, and no colours without script).
- **Show more keeps a list as high as it was, by script, and scrolls to what it loaded.** A list of five items that grew to eight pushed the panels below it down the page (the Activity page's Open alerts over the Release calendar). The height of the first items is known to the browser and not to the server (an item is one line or a code block of three), so it is held where it is known: the Show more link has `data-more` besides `data-in-place`, and `refreshView` reads the old scroller's height (`[data-items]`, on a list and on a grid of cards that wraps) and item count before it replaces the panel, sets that height on the new scroller and scrolls the first new item to its top. A grid of cards got the list's cap and `overflow-y: auto`, since it had none and grew without limit. A row of cards that scrolls sideways does not change height and has no marker. **Weighed and not done:** a fixed height from `PageSize` (a guess for items of unlike heights, padded or cut), and CSS only (anchor positioning to the first items' height: too new for one rule). **What it costs:** without script Show more is a page load and the list grows to the window's height, then scrolls, as it did; any later refresh (a poll, a neighbouring panel moving) takes the server's own fragment and the held height is gone; and a list that was extended keeps its foot ("N shown", with no link) when the last items have been loaded, so that the panel does not change height at the end, while a list that shows all it has at first has none.
- **`List` is removed; `Cards` is the view of items, and a Feed is to come.** `List` was a column of items (a headline, a badge, a line of facts, a picture) and `Cards` the same items as boxes: one `itemsSpec`, one `ir.Items`, one renderer, and two public types that differed in a layout flag. The owner asked for a Feed (an actionable, ordered, possibly live list: items with a status, groups, actions) to replace `List`, which is a different thing from a column of read-only items, and for `Cards` to stay its own view, a set that is browsed by how it looks; the findings are in `docs/findings-views-and-feed.md` (on its branch). So `List` is gone now and the Feed is planned later (beads `webui-ixq`, `webui-up6`, `webui-g8u`), rather than keeping a half of it that the Feed would replace. What was removed: `webui.List`, `ir.Items.Cards` (always true), `ir.LoadList` and `observe.LoadList` (a public constant: the metric label `list` is gone, the kind is `cards`), `ul.list` and its CSS, `ExampleList`. What stays: `ir.Items` and the item component, which are the item model that the Feed will share, and `CardsScroll`, which goes with the Cards redesign (`webui-g8u`). What it cost: a prerelease break (every `List` becomes `Cards`, or a `Table` where columns are wanted), and the demo's Activity page was redesigned (the alerts and the releases are tables, with a pager; the people are cards). Show more is unchanged for now; the Table's pager replaces it in `webui-up6`.

- **`CardsScroll` is removed: `Cards` is a grid.** A row that scrolls sideways is a carousel, which is out of place on an admin page (a cut-off card is a thing to hunt for, a row is no shorter to read than a wrap, and a pager cannot page one). It was the one layout that Show more, and so the pager that replaces it (`webui-up6`), had no place in. Removed: `Cards.Layout`, `CardLayout`, `CardsGrid`, `CardsScroll`, `ir.Items.Scroll`, `.cards-scroller`, `.cards-row`. What it cost: a prerelease break (a `Cards` with `Layout` loses the field; `CardsScroll` becomes a grid), and the demo's Dashboards are a grid. Part of `webui-g8u`; its query controls and action bar are separate changes.
- **One pager, for every view that has a Loader; Show more is retired.** `Cards` paged by `<name>.limit` and a Show more link, and a `Table` by `<name>.offset` (or a cursor, for a `CursorLoader`) and a footer with *Previous* and *Next*: two ways to control what is loaded, which a visitor had to learn twice, and a script (`data-more`) that held the height of the list so that what is around it did not move. A page is a fixed number of items, so that height is stable by construction, and it works without script. Now the address, the window and the footer of a page are written once (`runtime/paging.go`: `pageOf`, `pageKeys`; `render/paging.go`: `pageView`, the links, the footer props), and a table and a list of cards both use them; the capability follows the Loader (a `RowsLoader` and a `PagedLoader` have the range and a total, a `CursorLoader` the cursor footer). Removed: `<name>.limit`, `data-more` and the held-height script, `[data-items]`, `.items-count`, `moreHref`, `showMore`, `maxItems`. What it cost: a prerelease break in the address (a copied link of a `Cards` with `.limit` shows its first page), and the last page can be shorter than the others, as a table's is. `webui-up6`.

## What 1.0 promises

- **The promise is what an app could write, save or build on; what a visitor sees is free.** `docs/compatibility.md` says it. After v1.0.0 a break needs a `/v2` module path, so the line is drawn where a compiler, a saved link or a dashboard can tell: the Go API of everything under `pkg/` (one promise, not a core and an experimental rest, which would be harder to explain and would leave the code editor's users with none), what `Compile` accepts and the kind of each problem, the errors a program meets, the address (the paths pages declare, the parameters of their arguments, a panel's state as `<id>.<name>`, and the rule that an ID defaults to the title) and the metrics `pkg/prom` registers. Not promised: the markup, style and scripts, asset addresses, the words of messages and of `Detail` and `Fix`, log fields, the `_view` and `_act` values and the `localStorage` keys, the exact policy header, the demo and `internal/`. The first two are what a person's tooling is built on; the others are the implementation of the no-script round trip and of a look, and freezing them would freeze every improvement to both.
- **v1 stays at the plain module path.** Go gives v0 and v1 no suffix; the tags `v1.0.0-N` and the Release workflow assume it. A `/v1` directory was asked about and declined: it would give every importer `webui/v1` for good, and a module in a subdirectory is tagged with a prefix that the workflow does not write. Whether v2 is a branch or a subdirectory is for when v2 exists.
- **A `Compile` check that refuses what compiled is a break, unless the documentation said it was invalid.** AGENTS.md has said so since it was written; the promise keeps it, so a new check is either for something that could not have run or that the documentation already ruled out, or waits for a major version.
- **A critical bug fix is the one exception to "a break needs a major version".** It was first written as security fixes only; the owner widened it to critical bugs, because a hole in data or access is no different to the people hit by it whether it is called a security fix or not. Critical is a short list (a security hole, lost or exposed data, a visitor let past what the app allowed, a crash or a hang), the fix is the smallest that closes it, and it is announced like any break: `!` in the title, a `Breaking` section, a guide entry. Any other bug that cannot be fixed without a break waits.
- **A fix that makes a feature do what its documentation says is a bug fix, not a break.** The owner's rule. The anchor is the documentation (doc comments, `doc.go`, the README, `docs/`), not what the author remembers meaning: "intended" without one is whatever the fixer prefers, and would swallow the promise. Where the documents disagree the doc comment wins, since it is what an app's author reads in the editor. Where the documentation is silent or vague the owner chose judgement over a fixed rule: a bug fix if the old behaviour is plainly a defect (a crash, a wrong result, a feature that does not do its own purpose), made by the maintainer and said in the PR, and otherwise a break; it is the one soft edge of the promise, and writing the behaviour down is how it is closed. So the code that differs from the words is the bug, and an app that relied on it relied on what was never promised; changing the words is a change to the feature, and is judged as one.

## Feed (webui-ixq)

- **`Feed` is a view of its own, over the item model `Cards` has.** A set that is browsed by how it looks (`Cards`) and a sequence that is read in order and acted on are two ideas, as a `Table` and a list of records are: order and identity matter to a feed, and items relate to each other (an item has its steps). What they share is internal and was already one thing: `itemsSpec` and `ir.Items`, with `Sequence` for the feed's layout, so a loader, the pager, `Key`, `Actions`, a badge and the facts are written once. It was first planned as a second IR node beside `ir.Items`; the owner chose one node with `Sequence` and `Steps`, since the code switches on `*ir.Items` at nine sites and a second type would repeat each of them. It is named for what it is, and not as an AI feature (the owner mused about it): the reference is an AI job log, but the shape is a deploy, a run, an approval queue, and the library names views for what they show; the AI framing is a recipe (`webui-2nd`).
- **The steps of an item are fields of `Feed[M, S]`, not a type of their own.** The owner's shape: the model returns items, and each has a slice of its own, "a list of lists". `Feed` has a second type parameter, `S`, the type of a step: `Steps func(M) []S` gets them from an item, and `StepHeadline`, `StepBadge`, `StepTime`, `StepMeta` and `StepDetail` are accessors of `S` (a Feed that has none names `None` as its `S`, as a page without arguments is a `Page[None]`). This replaced a first version in which a public `Steps[M, E]` struct was held by `Feed.Steps` as a `StepsLike[M]` (as `Cards.Badge` holds a `Select[M, V]` as a `SelectLike[M]`), because a field of a struct literal cannot carry a type parameter that `Feed[M]` does not have. The owner did not want a type that exists only to hold what `Feed` can say itself, and a generalisation of it (`Slice`, then a `List[M, A]` accessor) was weighed and declined: a list accessor needs an IR shape of its own, a block display among inline facts, and sort, filter, export and edit rules that a list has no meaning for, which is what `Group` is already refused in a table for. What it costs, said plainly: every Feed names `S`, and six fields that begin with `Step` sit flat on `Feed` where one struct grouped them. A value list is a different thing and has its own bead (a `Tags` accessor). The steps are called `Steps` and not `Events`, since `observe` has events as another thing. A group ("3 tools in parallel") is an item whose steps are the calls. A step has no steps and no actions of its own: the buttons are the item's, which covers the approval case; both can follow.
- **No live transport: the live tail is the panel refresh that exists.** Live append over server-sent events (a `LiveLoader` whose channel is the stream) was proposed and declined by the owner. What it would have cost: the library's first long-lived connection (a connection per open feed, so a browser's six-per-origin limit with HTTP/1.1 and many tabs; a server's `WriteTimeout`; reverse proxies that buffer), a resume contract (`Follow(after)` and `Last-Event-ID`, since a bare channel loses what happens between the page and the stream), replace-by-`Key` so that an item can change, a new metric and event surface in a promised list, and the stream sitting in the request-duration histogram for minutes. The owner's alternative is the script enhancement over what is there: a `Load` that returns `RefreshAfter` is polled and replaced in place, with the Pause and Resume that every such panel has. A feed adds one thing, in `enhance.js`: when the end of the feed was in view before a poll replaced the panel it is in view after, and a reader who had scrolled away is left alone. What this does not do, and the bead for it says so: it replaces the page on screen and does not append, and it is polling and not push.
- **A poll is not held by focus on its own button.** A panel that is not final is not asked for while focus is in it (a reader or someone typing would lose it), and the Resume button is in it, so a Resume that was clicked held the poll it had just started, for good. Found with the feed's browser test and fixed for every panel that refreshes: focus on the Pause or Resume does not hold the poll, and the button is focused again after the replacement (the panel's title when the panel is final and has none).
- **`CursorLoader` is `FeedLoader` renamed.** The view takes the name, and the loader says how it pages (a cursor, as a continuation token): a prerelease break, mechanical. `ir` and the renderer say `Cursor` where they said `Feed`, so the word is one thing.
- **Order is the loader's.** *(Superseded: see "A feed's Loader gives the latest first, and `NewestAtTop` says which end it grows from", below.)* The library does not say which end of a sequence is the newest: an app that wants it last returns it last, and the pager reads as it does for a table. The first version has no way to load older items above the first page of a live feed; that is a bead.
- **A slot for when (`Feed.Time`, `Feed.StepTime`), and a collapsed `Feed.StepDetail` (second iteration).** Prompted by looking at how others draw a sequence of steps (the AI Elements tool line, assistant-ui's approval card, Tabler's and Primer's timelines, job logs): each item and step says when it happened, and the output of a step is behind a disclosure and not in the way of the log. A `Time` already worked as a fact in `Meta`; the owner chose a slot of its own anyway, drawn at the right of the head before the badge, where the eye goes for a time. The cost, said plainly: a moment now has two places it can be written (`Meta` and `When`), and `Feed.Time` is not sorted or filtered while a `Time` in `Meta` is, since a feed is in the loader's order. `Detail` is an accessor (a `Code`, `Markdown` or `String`) in a `<details>` that is closed, headed by its label, so it works without script; a `Code` that is long already summarises itself with a dialog, which is its own rule. Script keeps what a reader opened open across a poll (`data-keep`, named by the panel, the item's key and the step's position), since the replacement is built closed.
- **Feed semantics stay `ol`/`li`; `role="feed"` waits for the append mechanism.** *(Superseded: the feed is now a box that scrolls and has `role="feed"`; see below.)* The WAI-ARIA feed pattern (`role="feed"`, `article` items with `aria-posinset`/`aria-setsize`, Page Down and Page Up between articles, `aria-busy` while items are added) is for content that loads as a reader scrolls. Ours is a bounded, paged list that a poll replaces in one operation, so claiming the role would promise a keyboard contract it does not keep and lose the list's own "item 3 of 12". Infinite scroll, older items above the first page and an append-only tail are one mechanism (appending or prepending items instead of replacing the panel, which a poll would otherwise undo): a branch of its own, where the role and `aria-busy` earn their place (`webui-e33`, `webui-fcw`).
- **`None` is the one empty type, an alias of `struct{}`.** A Feed that has no steps needed a placeholder for its step type, and `None` already did the same work in more places than its name says: the subject of a toolbar's or a head's `Action` and `Link` is `None` too, and `ToolbarItem`'s marker method takes it. Two names for "a generic parameter with nothing to be about" (`None`, then `NoSteps`) are one idea, so there is one, `None`, and `None` is gone with no alias left behind (before 1.0). Because it is an alias, `Page[struct{}]` is the same type as `Page[None]`, and a toolbar item is exactly an `Action` or a `Link` whose subject is `None`, as it was.
- **A new kind of Load: `observe.LoadFeed`** (`feed`), added at the end of the constants so that the others keep their numbers; the metric label `kind="feed"` is a new value, which the promise counts as additive.
- **A Feed is generalised from a job log to an event feed (alerts, a social feed, a chat).** The owner found it looked like a store inventory and said it should serve an alerts feed or a Twitter-style feed. What was added, each a field of `Feed` and none a new exported value: `Body` (a `Markdown` or a `String`, the text of the item under its head), `Image` (the `Image` of `Cards`, drawn as the avatar), `NewestAtTop` and `DaySeparators`; and the drawing changed from framed boxes with a stripe to an activity thread (a rail, a node for each item that is its picture or the dot of its status, hover tint, the steps as a thread of their own, small inline buttons, a fade for an item that arrives while it is open, unless the reader asked for less motion). `Body` is a `Markdown`, the accessor that came with the rename of the markdown view to `Document` (see "Markdown: a value that is markdown"), so the sanitising and the trusted origins are one mechanism; its origins reach the page's content security policy as those of a form's field do. A `Code` body is refused: a body is prose, and a block of code is a step's detail.
- **A feed's Loader gives the latest first, and `NewestAtTop` says which end it grows from.** This supersedes "Order is the loader's". Two designs were weighed: a flag that declares the order the Loader happens to give (so the library shows what it is given and the Loader decides), and a fixed contract, latest first, with the flag choosing the end the feed grows from. The second won (the owner chose it): a feed of an unknown order cannot have a "Load earlier" whose place is known, and a cursor source pages back in time by nature, so the first page must hold the newest. The costs, said plainly: a Loader of a log that is kept oldest first must reverse it (the demo's job log does, with `slices.Reverse`), and the library reverses what it loaded for display when `NewestAtTop` is not set, which is sound because all the pages that are shown are on screen. The flag is a `bool` with the zero value for a log or a chat (newest at the bottom, in view when the feed opens, "Load earlier" at the head): the owner rejected `NewestFirst` (an oxymoron, and "First" does not say which end) and any new exported value on the `webui` namespace, such as an `Order` type. The button always says "Load earlier", since the older items are earlier whichever end they are at.
- **A feed scrolls in a box and loads earlier items by a link, and infinite scroll was declined.** This supersedes "the page scrolls and the panel is not a box". The owner's design: a scrolling container and a button at the end of the feed that loads earlier events when clicked, which reloads the panel and keeps the scroll position. What it is: the feed is `ol[role=feed]` with `tabindex="0"` and a label, `max-height` as cards have, and `overflow:auto`; "Load earlier" is an `a[data-in-place]` to the same address with `<id>.pages` one more, so the state is in the address (Back, a copied link and a reload all show the same feed) and it works without script. Infinite scroll would have been an append mechanism: a client that fetches and merges pages, dedupes against a poll, and a second source of truth for what is on screen; here the server draws the whole feed every time, and a poll asks for the same address, so there is no merge. The costs: a poll refetches every page shown (a Load per page; a `CursorLoader` is followed from its first page, since a cursor cannot be jumped to), capped at 20 pages, and a nested scroll box, which a phone and a mouse wheel feel. The reader's place is kept by an anchor and not a number: before a replacement, script records the first item in view (`data-key`) and its offset, and after it puts that item back at that offset, so what arrives above (a new alert on top) or below (older ones) does not move it; at the live end it stays at the live end, which is how a log is followed. `role="feed"` is now honest: articles, a label, a stop for the keyboard; `aria-posinset` and `aria-setsize` are left out, since the size is not known.
- **The steps of an item are behind a disclosure, closed unless `Feed.StepsOpen` says so, and look like the items.** The owner asked for the steps to be hideable and for them to look more like the top-level list: a dot for each step in the tone of its status, and a cleaner way to open a step's detail. A closed `<details>` says "3 steps" with a dot for each, so a feed of many items is read at the head of each and the worst result shows without opening it; open, the steps are a thread on a rail of their own, a dot and a headline and a badge, and a detail is a chevron and its label with the output in a quiet box. Closed by default was the owner's choice over open by default and over no flag: a bool field, `StepsOpen`, the zero value being the collapsed one (the demo's job log sets it, since a log is read by its steps). The disclosures work without script; script keeps what a reader opened **or closed** across a replacement (`data-keep`), which matters now that one can be open by default.
- **Day separators are UTC days, computed on the server.** A faded rule with the date, `li[role=separator][data-day]`, before the first item of each day in the order drawn, and so heads its day whichever way the feed grows. An item with no time has none and does not end a day. The days are days in UTC, since `Time` is shown in UTC and the server does not know the reader's zone (the same rule as `Calendar`); an alert at 23:30 UTC is of its day for a reader in Tokyo too. It needs `Time` to be a `Time` or an `OptionalTime` (a compile error otherwise), and it is computed over everything shown, so a day is not ruled twice where two pages meet.

