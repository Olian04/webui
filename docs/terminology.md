# Terminology

The words of the library, and the words of its insides, kept apart. A **library term** is one that a person using the library reads or writes: an exported identifier, a field, godoc, `doc.go`, the README, `skills/webui/SKILL.md`, a compile error, a name on the wire (a form field, a header, a data attribute, an address parameter). An **internal term** is one that only the code behind it needs: `internal/`, unexported names, and the comments there.

Two rules follow, and a test holds the first (`TestThePublicDocsSayNoInternalWord` in `pkg/webui`):

1. A library term never carries an internal word. Text a user can read does not say IR, node, lower, walk, gate, verdict, leaf, chrome or navbar.
2. One word means one thing in one layer, and one thing has one word in a layer. When a new word is needed, it goes in this file first, in the right half.

This file says what the words are. [`design-decisions.md`](design-decisions.md) says why the API is shaped as it is.

## Library terms

### What a page shows

| Term | Means | Where | Not |
| --- | --- | --- | --- |
| **View** | Anything a page shows, and the unit that a page, a tab and a `When` each hold. A tree: a layout holds Views. | `webui.View`, `Page.View`, `Tab.View`, `When.View` | PageBody, Body, "body", "bodies", "child" |
| **layout** | A View that arranges other Views and shows no data of its own: `Stack`, `Split`, `Tabs`, and `When`, which loads for its condition alone. | the four types; "a layout" | `Cards.Layout` is how cards are laid out, and says so |
| **markdown** (accessor) | A value that is markdown, set as markup where it is read in a block: a read-only field of a form, and as text in a table cell. | `Markdown[M]` | the panel of that name (it is `Document`), Rich, Prose |
| **panel** | A View that loads its own data and refreshes on its own: `Table`, `Form`, `Editor`, `Diff`, `Document`, `Cards`, `Feed`, `Calendar`, `Toolbar`, `FileUpload`. Drawn in a frame, but for a `Toolbar`, which has none. | the eleven types; "a panel's `Load`", "the panel says Could not load" | leaf |
| **slot**, **weight** | What a `Split` holds: a View, or a View given a share of the row by `WithWeight`. A weight is that share, relative to the others (1 and 3 is 25/75), and not a width. | `webui.Slot`, `webui.WithWeight`. A `With…` function sets one option, for the one place that gives it meaning. | Not "part", "column" or "width" |
| **view id** | A View's position in the page: `p` for the page's View, `p.0` for the first in a `Stack`, `p.1.0` for the first in the second. Stable. | the form field `_view`, the header `X-Webui-View`, `data-view`, element ids that start with it | `_leaf`, `X-Webui-Leaf`, `data-leaf`, "leaf address" |
| **view state** | What a View keeps in the address: a table's sort, filters and offset, a list's limit, a calendar's month, the selected tab. Named by the View's `ID`, or by its title as a slug when it has none, then `.sort`, `.limit`, `.month`, `.tab`. | `devices.sort=name`, `tabs.tab=raw-events` | |

A panel's `Title` is its heading and its `Description` is the text in the popover beside it. A sort's direction is `Descending`. No exported name is `Desc`.

A page's View is a panel or a layout. There is no other kind, so a new kind of View is one or the other.

### What a View holds

| Term | Means | Notes |
| --- | --- | --- |
| **model** (`M`) | The value a panel's `Load` returns and its accessors read. | One per panel. A `When`'s `Load` reads one for its condition. |
| **row**, **item**, **day** | A model as a `Table`, `Cards` or `Feed`, or a `Calendar` shows it. | Use the word of the panel; `model` where it is the same for all. |
| **file** | A file a visitor sent is a `FileHandle` (to a `File` and to a `FileUpload`); a file the app holds is a `FileInfo`. | `File`, `FileUpload`, `FileHandle`, `FileInfo`, `FileKind` | Upload |
| **step** | What belongs to one item of a `Feed`, in order, drawn under it: a job's call, a deploy's stage. One level. | `Feed.Steps`, `Feed.StepHeadline` and the other `Step…` fields, `None`, `ir.Steps` | Event (that is `observe`'s), child, group |
| **steps open** | Whether the steps of an item of a `Feed` are drawn open; closed they are behind a disclosure that counts them. | `Feed.StepsOpen`, `ir.Items.StepsOpen` | Expanded, collapsed (as a field name), ShowSteps |
| **step detail** | What a step produced, behind a disclosure that is closed under it. | `Feed.StepDetail`, `ir.Steps.Detail` | Output (that is its usual label), log |
| **body** (of an item) | The text of an item of a `Feed`, a block under its head: a `Markdown` or a `String`. | `Feed.Body`, `ir.Items.Body` | Text, content, description, message |
| **newest at top** | Which end a `Feed` grows from: set, the newest item is on top and older ones are loaded below; unset (a log, a chat), the newest is last. The Loader gives the latest first either way. | `Feed.NewestAtTop` | NewestFirst, Order, Reverse, Descending |
| **day separator** | The faded rule with the day in it between two days of a `Feed`, in UTC. | `Feed.DaySeparators`, `li[role=separator]` | Divider, day header, date rule |
| **load earlier** | The link at the old end of a `Feed` that shows one page more, in the address as `<id>.pages`. | `<id>.pages`, `feedEarlier` | Load more, Show more, Load later, infinite scroll |
| **time** (of an item) | When an item or a step of a `Feed` happened: a slot at the far end of its head, after the badge. | `Feed.Time`, `Feed.StepTime`, `ir.Items.Time` | When (that is the conditional layout), date |
| **none** | The type for a generic parameter that has nothing to be about: a page without arguments, a control without a model, a Feed without steps. An alias of `struct{}`. | `None` | None, NoSteps (they were one idea under two names), Empty, Nothing |
| **subject** | What an action acts on: the row, the selected rows, the model, or the `FileHandle`. | `Action[S]`. A toolbar's action has none (`None`). |
| **accessor** | The one description of a value: how it is read, shown, edited and checked. | A **column** where a `Table` shows it, a **field** or **input** where a `Form` does. |
| **Loader**, **Loaded** | Where a table's rows come from; how a `Load` ended (`Ready`, `Failed`, `RefreshAfter`). | |
| **control** | An `Action`, a `Link` or an `Href`: what a row, an item or a day does when it is used. | `Control` is the interface. |
| **toolbar item** | What a `Toolbar` holds: an `Action`, a `Link` or a `Form`. | `ToolbarItem`. A `Form` here shows values and has no inputs. |

### Pages, addresses and visitors

| Term | Means | Notes |
| --- | --- | --- |
| **address** | A URL of the app: the path and the query. | Not a position (a **view id**), not a picture's source (its **URL**), not a link's target when that is a web address (a **web address**). |
| **path**, **argument**, **`Args`** | The part of an address that names a page, and the typed value that a path and a query make. | A `Page[A]`'s `A` is its arguments. |
| **Guard** | A function that says whether a visitor may open a page or use a control. It **refuses**. | A `Refusal` is what a visitor may be told (`NotFound`, `Unauthorized`, `Forbidden`). |
| **Outcome** | How an action ended: `Success`, `Warning`, `Failure`, `Reject`. | An outcome **rejects** when the input was wrong; a Guard **refuses**. They are not the same word on purpose. |
| **visitor** | The person using the app. | Not "viewer", not "user" (the user is the developer who writes the declaration). |
| **sidebar**, **entry** | The list of pages at the side, and one line in it. `App.Navigation` is the list, a `NavPage`, `NavURL` or `NavPages` is an entry, a `NavGroup` is a category of them, and a `NavPages` lists one for each address of its page, which its `Load` returns as the page's arguments. | Not "navbar", "navigation" or "menu". |
| **top bar**, **status bar**, **breadcrumb**, **crumb** | The strip with search, Refresh and the theme; the bar that says how old the page is; the trail of parents and one step in it. | Not "chrome". The three of them around a page's content are the **shell** to the code and the design documents; text that a user reads says which one it means. |

## Internal terms

These do not appear in anything a user reads. Each is one thing in one layer.

| Term | Means | Where |
| --- | --- | --- |
| **IR** | The data that `Compile` makes of the declaration, and that the runtime and the renderer read. No transport, no generics. | `internal/ir` |
| **node** | An IR value for one View: `ir.Node`, with `Pos()` and `Children()`. A pass loops over `Children()` and does not list the layouts. | `internal/ir` |
| **pos** | A node's position: the path of child indices from the page's root, which the **view id** writes down. A position is not an address. | `ir.Pos` (was `ir.Addr`) |
| **lower** | Turn a declared View, accessor, control or loader into its IR. `Compile` is the public word for the whole of it. | `lowerView`, `lowerAccessor`, `lowerControl`, `lowerLoader` |
| **walk** | Visit every node, a parent before its children. | `ir.Walk` |
| **part** | What the runtime builds for one View: concurrently, and sent in order. A part is made for a layout too. | `internal/runtime` (was `panel`) |
| **loaded** | A node with its loaded data, which a template draws. | `render.LoadedTable` and the others (were `TableView`...) |
| **frame** | The bordered region with a header that a panel is drawn in. | `components.PanelProps` |
| **gate** | The in-process handler that says whether an address may be opened, by running its page's Guard. It is asked through `mayOpen`, `mayFollow` and `mayLead`. | `Program.gate` |
| **verdict** | One Guard's answer for one address, kept for the length of a request. | `verdictCache` |
| **access** | A control as it is drawn for a visitor: hidden, or disabled and why. Made of a Guard's answer. | `render.Access` (was `render.Gate`) |
| **condition** | A `When`'s test, and the map from a node to the `When`s above it. | `conditionsOf` (was `gatesOf`) |
| **shell** | The sidebar, the top bar and the status bar around a page's content. Text that a user reads says which one it means. | `templates/shell.templ`, `docs/design*.md` |
| **shell inputs** | What the sidebar and the brand need and the runtime fetches beside the panels. | `internal/runtime/shell.go` |
| **facts**, **view validator** | What `Compile` knows across pages, and the state of checking one page's View. | `pkg/webui/validate.go` |

## How the layers name one thing

| In the declaration (library) | In the IR | In the runtime | In the renderer |
| --- | --- | --- | --- |
| a View | a node | a part | a component |
| a panel | a node that loads | a part that loads | a frame, and `LoadedTable` |
| an accessor | `ir.Field` | | a cell or an input |
| `Split` | `ir.Columns`, each with its weight | | |
| `Cards`, `Feed` | `ir.Items` (`Sequence` for a `Feed`) | | |
| `Editor` | `ir.Form` with an editor | | |

## Words kept as they are, on purpose

- **body** means an HTTP body (`maxBody`, "a multipart body") and nothing else. A View is never a body.
- **`args.ViewKey`**, "view state": the state of a **View** in the address. A `Tabs` is a View with state too, so this is the word for all of them.
- **"Views:"**, the label a tab strip gives to assistive technology: a tab holds a View.
- **view transition**, the CSS feature. It is the browser's.
- **`.panel`** in the stylesheet is the frame of a panel.
