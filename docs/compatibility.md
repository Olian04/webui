# What 1.0 promises

From v1.0.0 on, an app that compiles and runs against one release of the library compiles and runs against every later release of the same major version, and its saved links and dashboards keep working. A change that would break that needs a new major version, which for Go means a new module path ending in `/v2`. This page says what that covers and what it does not, so that an app knows what it may rely on.

The rule behind the list: **what an app could have written, saved or built on is promised; what a visitor sees is not.** The first can be checked by a compiler, a link or a query; the second has to be free to improve.

## Promised

| What | What it covers |
|---|---|
| **The Go API** | Everything exported from the packages under `pkg/` (`webui`, `observe`, `prom`, `lang`, `icon/fontawesome`, `codeeditor` and its `css`, `html`, `json`, `typescript` and `editor` packages): names, signatures, the types of fields, what the zero value of a field means, and defaults. |
| **What `Compile` accepts** | A declaration that compiled keeps compiling. A check that begins to refuse what an app compiled with is a break, unless the documentation said it was invalid (see "Not a break"). The kind of each problem (`ErrMissing`, `ErrNil`, `ErrDuplicate`, `ErrOutOfRange`, `ErrInvalid`, `ErrConflict`, `ErrMisplaced`, `ErrUnknown`, `ErrUnavailable`) is matched with `errors.Is` and keeps its meaning, and so do the fields of a `CompileError`. |
| **The errors a program meets** | The `Err…` values that a call returns or reports, matched with `errors.Is`, and what `ArgsOf` does when it is misused: it panics with an error that wraps `ErrNoApp` or `ErrArgsType`, and the library answers that request with a 500. |
| **The address** | What a saved link, a bookmark or a test can name: the paths that pages declare and their placeholders, the parameters of a page's own arguments, and the parameters in which a panel keeps its state. A panel's are spelled `<id>.<name>`: `sort`, `desc`, `offset`, `after`, `row`, `back`, `export`, `month` and `tab`, and `filter.<field>`, `min.<field>` and `max.<field>` for a column's filter. `webui.from` remembers where a visitor came from. The `<id>` is the panel's `ID`, or, when it has none, its title in lower case with dashes: **rewording a title moves every address that names it, so set `ID` wherever a link has to outlive the words**. |
| **The metrics** | What `pkg/prom` registers: the `webui` namespace, each metric's name, type and labels (`http_requests_total`, `http_request_duration_seconds`, `http_requests_in_flight`, `load_duration_seconds`, `load_errors_total`, `actions_total`, `exports_total`, `search_duration_seconds`, `search_errors_total`, `nav_entries_errors_total` and `build_info`), since dashboards and alerts are built on them. |

## Not promised

These may change in any release, and a change to one is never a break:

- the HTML that is drawn: its markup, class names, `data-` attributes and ids, and the order of what is in a page;
- the stylesheet, the scripts and what they do, the addresses and hashes of assets, and the sprite of icons;
- the words the library says: messages, toasts, the text of `CompileError.Detail` and `Fix`, the wording of the error page;
- the fields and the text of log lines;
- the values that the no-script round trip posts (`_view`, `_act`), and the keys the browser keeps (`webui.*` in `localStorage`);
- the exact `Content-Security-Policy`;
- the demo, and everything under `internal/`.

An app that reads the HTML to test or to scrape does so knowing that it can change. The library's own tests do that, and do not export how.

## Not a break

A new exported identifier, field, type or kind; a new metric, or a new label value; a new parameter that a panel keeps in the address; and a fix to a markup, a message or a style, accessibility included. Code that switches on the kinds of `CompileError` should have a default, since a kind can be added.

A fix that makes a feature do what its documentation says it does is a bug fix, and not a change to the feature, even when an app notices it. The documentation is the doc comments, `doc.go`, the README and the pages under `docs/` that describe the behaviour: what they say is the intended behaviour, and the code that differs from them is the bug. Where they disagree, the doc comment on the identifier wins, and the rest is corrected to match it. An app that relied on the bug relied on something that was never promised. Where the documentation is silent or vague, a fix is a bug fix only when the old behaviour is plainly a defect: a crash, a wrong result, or a feature that does not do what its own name and purpose say (a sort that does not sort). The maintainer makes that call and writes the reason in the PR; when it is not plain, the fix is a break and waits. Either way the fix is followed by writing the behaviour down, so that the next one is not a judgement call. A change to what the documentation says is not this: that is a change to the feature, and a break if an app could have relied on the old words.

A fix for a critical bug may change behaviour inside one major version when the bug cannot be fixed without it. Critical means the old behaviour is a security hole, loses or exposes data, lets a visitor do what the app did not allow, or crashes or hangs the server. The fix is the smallest one that closes the bug, and the release's notes say what changed and what an app has to do. Any other bug, however wrong the old behaviour, waits for the next major version if fixing it is a break.

## How a break is made

A break needs the next major version: the module path gains `/v2`, the release says what changed and what an app has to do, and a migration guide covers the changes since the last stable release (see "Breaking changes and migration guides" in [`AGENTS.md`](AGENTS.md)). Version 1 keeps the plain module path, `github.com/Olian04/webui`.

An identifier that is marked `// Deprecated:` keeps working for the rest of the major version and is removed only in the next. Nothing is deprecated at 1.0.

## Not decided here

Which Go version the module requires, and whether raising it counts as a break, is still to be decided before 1.0.
