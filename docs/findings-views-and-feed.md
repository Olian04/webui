# Findings: the supported views, and a Feed (beads webui-vif and webui-ixq)

Research only. Nothing here is decided or changed: each section ends with options for the owner. Evidence is from `pkg/webui`, `internal/ir`, `internal/render` and `docs/design-decisions.md` as of `main` after #261.

## 1. What a user writes today, and where the views overlap

| Pair | Evidence | Verdict |
|---|---|---|
| **List and Cards** | One `itemsSpec` lowers both to one `ir.Items` (`Cards`, `Scroll` booleans). `Cards` is `List` plus `Layout`; the other 13 fields are the same, copied in the struct and in its doc (`pkg/webui/list.go`). One renderer, one Show more, one CSS block. | **Redundant as two public types.** One idea (a Loader-fed sequence of items) with a presentation option. |
| **Table, List, Cards** | One sealed `Loader[M]` (`RowsLoader`, `PagedLoader`, `CursorLoader`) feeds all three. | Not redundancy: the shared source is the intended conceptual integrity. The *views* differ in what they let the visitor do (Table: sort, filter, page, export, row and bulk Actions; items: read, Show more, one Open). |
| **Editor and Form of one Code** | `Editor` is a panel of one `String`, with `Language`, `Context`, `Load`, a Submit; a `Code` with a Store in a `Form` is the same editor (#260, same `codeEditor` drawing). Bead webui-47w. `design-decisions.md` ("`Editor` is not written over `Code`") left it for its own change. | **Mergeable.** `Editor` could be sugar over `Form{Code}`, or go. The only real difference is height: an Editor is the window's, a field's is `Rows`. |
| **Editor without a Store, Document, Diff, read-only Code** | An Editor with no Store is a viewer of text; a `Code` that is read in a Form or a Table is the same thing coloured by the server; Markdown is one text as markdown; Diff is two texts. | The **viewer mode of Editor** duplicates read-only `Code`. Markdown and Diff are distinct (different renderings of text). |
| **FileUpload and a Form with a File field** | `File` in a Form is held in memory and is part of a submission; `FileUpload` streams one file of any size through `Receive` (`docs/design-decisions.md`, "A file is held in memory…"). | **Not redundant**: different contract (streaming vs held). Keep. |
| Calendar, Toolbar, Diff, Markdown | No overlap found. | Keep. |

### Options for List and Cards
- **A. One `List` with `Layout` (`ListColumn`, the zero; `CardsGrid`; `CardsScroll`); `Cards` removed.** What an app writes: `webui.Cards[T]{...}` becomes `webui.List[T]{..., Layout: webui.CardsGrid}`. Breaks: every `Cards` use (demo, `test/list_test.go`, `test/split_test.go`, `headactions_test.go`, examples, docs); no IR change (it already holds one node). Removes the duplicated struct and its doc, and a second View in `View`'s list. Costs: `List{Layout: CardsGrid}` reads oddly (a list that is a grid); a better name for the unified view would be `Items` (a rename of the public type, which is itself a break).
- **B. Keep both, share the field set (`Cards` embeds `List`).** Smaller break, keeps the readable name, but two types stay.
- **C. Fold items into `Table` (`Table{Layout: Rows | Cards}`).** The most radical. Not recommended: a Table's columns are the model (sort, filter, export per column), an item's headline, facts and picture are slots; a merge would give one type with half its fields meaningless in each layout.

Recommendation: **A**, with the type named `List` and the layout an option; do it before a release has `Cards`.

## 2. Is a good Feed the replacement for List and Cards? (webui-ixq)

The reference (turnstone's job log) asks for: a chronological, live-updating log; items with a status; nested results; a **group** (parallel steps shown as one); **actions** on an item (approve, deny, always, stop) with keyboard shortcuts; a side panel of related state; an input that queues a message.

### What the library already covers
| Need | Existing | Gap |
|---|---|---|
| Items with headline, badge (status), facts | `List`/`Cards` (`Badge` is a `SelectLike`) | none |
| Actions with Guard, Confirm, Disabled, role | `Table.Actions []Control[M]` (a button per row), `Table.BulkActions`, `RowClick`; `List.Open` is **one** Control, for the headline only | items have no per-item `Actions` |
| A side panel of related state | `Split`, `Stack`, `Tabs` | none |
| An input that queues a message | `Form` with an `Action` under the list | none (it is a view of its own, not part of the feed) |
| Updating | `Loaded.RefreshAfter(d)`: the panel is asked again and **replaced whole** | see below |
| Without script | a page that says how long to wait; a reload | works for state, not for a log |

### What is genuinely new
1. **Per-item Actions** on the items view: reuse `Control[M]`, `Key`, Guard and Disabled exactly as `Table.Actions` does; the machinery exists and the new part is drawing them in an item. Small.
2. **Grouping and nesting.** Not in the IR. A group is "several items shown as one, with a shared header and result"; nesting is a result under an item. Does it belong to the **model** (`Group func(M) string`, `Parent func(M) string`: the app says which items belong together, the view draws them) or to the **view** (a second node type, `Group[M]{Items}`)? The first keeps one type and one source and is what `Table` would also need if it ever grouped; the second makes the app build a tree before the view.
3. **Live append.** The current primitive replaces the whole panel on a timer. For a log that grows at the tail this is the wrong shape: focus, scroll position (item identity), a half-read item and a `role="log"` all lose their place, and a live region that is replaced re-announces everything. The library has two relevant pieces: out-of-band fragments (`data-oob`/`data-replaces` in `enhance.js`, used for streaming pages) and, from PR #262, a held scroller height. Options: (a) keep polling but ask with a cursor (`after=<last key>`) and **append** the new items (a contract with the server: the panel's Load takes the key it has), (b) a stream (SSE) that appends, (c) leave polling as is and accept the loss of place for a short list. (b) is a new transport; the library has none, and docs/AGENTS.md's "Decided against" asks three questions of any new feature that (b) would have to answer.
4. **Accessibility of a live log**: `role="log"` plus `aria-live="polite"` (the shell already has an announce region, `data-announce`), and only the *new* items announced; keyboard shortcuts for actions need an owner decision (no shortcut layer for actions was found in `enhance.js`).

### Does it replace List and Cards?
Partly, and the honest reading is the reverse of "a Feed replaces them": a Feed is **List with three additions** (item Actions, grouping, live append), not a third view. Making a separate `Feed` view beside List and Cards would add a *fourth* spelling of "Loader-fed items" and contradicts section 1. Making List carry all three is feature-piling unless they share one idea; the one idea they do share is **"a sequence of items with identity"** (`Key`): actions name an item by `Key`, live append continues after a `Key`, grouping relates `Key`s. If that is accepted, the unified view is `Items` with `Key` required for anything beyond reading.

Pushback on the framing: item Actions and grouping are not "Feed"-specific (any list of things to acknowledge, such as alerts, wants an Ack button on each item, which `List` cannot draw today). They should land in the unified list **independently** of the live part, which is the expensive, risky one (a new contract or a transport) and may not be wanted at all if polling plus a held place is enough.

### Options for the owner
1. **Merge first, extend later.** Do 1-A now; then item `Actions` (small, reuses `Table`'s); then grouping (model-side `Group`); decide live append separately with a spike. Lowest risk; each step is useful alone.
2. **One big design.** A single `Items` view designed for all of the above at once. Higher risk of building what the turnstone log needs and nothing else; breaks the "design for what a user writes" bias of the other views.
3. **A separate `Feed` view.** Keeps List simple, adds a fourth items type. Not recommended for the reason above.

## 3. Questions that decide the next step
1. **Merge `Cards` into `List` (A), or keep two types (B)?** And is the unified name `List` or `Items`?
2. **Item actions first?** (Recommended: yes, small, and the demo needs it.)
3. **Grouping and nesting: in the model (`Group`, `Parent` funcs) or in the view?**
4. **Live append: wanted at all?** If yes: cursor poll that appends, or a stream?
5. **Editor:** (its `Content` is now a `Code`, with the language and the context on it; the panel stays) express it over `Form{Code}` (webui-47w) and drop its viewer mode, or keep it? (A separate, smaller change.)

## 4. The owner's notes on these findings, and what they change

1. **A Feed (an actionable list) replaces `List`.** This is option 1 of section 2 with the name settled: the items view with per-item actions, a status, grouping and, if wanted, live append *is* the new `List`. The read-only list that exists today is the subset with no actions.
2. **`Cards` stays its own view, a grid only: no carousel.** Reverses option A of section 1 (merge Cards into List). A card has an image, a title, badges, read-only fields and an action bar at the bottom. Consequences: `CardsScroll`, `ir.Items.Scroll`, `.cards-scroller` and `.cards-row` go (the demo's Dashboards cards, and tests, use the row); a card's "read-only fields" are labelled values and not the `Meta` facts of a list item, which is close to a **Form with no Submit** (the library's detail view), so the field drawing should be shared with it and not invented again; and the card's action bar is the same per-item `Control[M]` set as the Feed's, so item actions are built once for both. The action bar is one section holding a set of actions (the owner's correction of "a set of sections"): the same `Actions []Control[M]` as the Feed's.
3. **Standardise sizing** (`Fit`/`Fill`, with `Width`, `Height`, `ItemWidth`, `ItemHeight`). Not analysed yet; see the bead. Observations for the session: the sizing questions of the last weeks were all *what a thing does when its content is more or less than the room*: a code block (`Rows`: summary above N lines), a list (the height cap, and keeping it on Show more), an editor (grows into a stretched form), a Split (`WithWeight`, a share), Cards (a grid that wraps). That is a size policy (fit the content, or fill the container) together with an **overflow behaviour** (grow, scroll, summarise), and the two terms alone say the first and not the second. Counts (`Rows`, `PageSize`) and shares (`WithWeight`) are neither Fit nor Fill and would stay. `ItemWidth` and `ItemHeight` are close to a flex or grid API of the browser, which the library's premise (the user need not know it is web tech) argues against unless they are in the library's own terms.
4. **A joint design session on which visual elements belong in the library.** The criterion the carousel fails is "an admin page needs it". A first rubric to start from: (a) an operator task it serves (monitor, triage, edit, inspect); (b) it is made of typed data and not of markup; (c) it works without script, or says plainly what it loses; (d) it is accessible; (e) it is one idea and not a second spelling of another view. The inventory to go through is the table of section 1 plus Toolbar, Tabs, Split and the accessors' displays.

### Second round of notes

- **No sizing is exposed to the user; the user says what a thing is for, and the library works out how it looks.** This replaces the `Fit`/`Fill` proposal of note 3 (the owner: the same reasoning as the accessors that render differently, an intent and not a recipe; declarative, as Prolog is, and not imperative). It is a stronger position than the one it replaces, and the library already half does it: `Code` in a table cell chooses between the code and a summary from the cell's width, with no option; the one place a size leaked, `Code.Rows`, has a default of 8 that "has no reason behind it" (bead webui-2fo) *because* it is a size and not an intent. What it asks of the design: (a) a **small, closed set of intents** per element, each derivable into a documented rule the library can test (a new intent is a feature), and not a way to spell a size in other words; (b) an answer for the existing sizes: `Rows` (a count of lines), `PageSize` (a count), `WithWeight` (a ratio of two panels). Candidate readings to try in the session, not decisions: the role of a panel on the page (the main thing, or beside it) in place of a weight; how much of a long value is wanted (a glance, or all of it) in place of `Rows`; (c) a way out when the library chooses badly, which is a different intent and not a pixel; (d) the rule is where a user looks when a page looks wrong, so the rules are documented as the table cell's is.
- **Feed and Cards: two views or one?** The owner's analogy (a Table is a structured list, and merging Table and List makes no sense) holds, and it changes my section 1 recommendation. That recommendation (merge `Cards` into `List`) was right while a List was a Cards with another layout. Once the Feed has order, groups, a status and possibly live append, they stop being one idea: a **Feed** is a sequence read in time and acted on (order and identity matter, items relate to each other); **Cards** is a set browsed by how it looks (no order that means anything, a grid, an image first). The test of section 4's rubric, "one idea and not a second spelling", then says two views. What they share is internal and already exists: the Loader, `Key`, per-item `Actions`, a badge, fields, an image and Show more are one item model in the IR, drawn by one renderer, in two containers. Candidate: **two public views over one item model**; the merge stays open for the session if the Feed turns out to have no meaning that Cards lacks.

### Third note: a set that is known ahead of time can be filtered, sorted and searched

The owner: the entries of a Cards list are fully known ahead of time, unlike a Feed's, so Cards can have optional filter, sort and search controls at the top of its panel.

What the code says. This is already a property of the **Loader**, not of the view: a `RowsLoader` (every row) lets the library filter and sort from the accessors (`internal/tablequery`); a `PagedLoader` hands filter and sort to the source, which knows the total; a `CursorLoader` continues one sequence, so it "cannot be sorted or filtered by the library" (`Table` doc). `List` and `Cards` take all three kinds today but ask for the first items only, with no sort and no filter. So: "known ahead of time" = a Rows or Paged source; the Feed = a Feed source (order is the source's, the set grows at the tail). The distinction is real and is checkable at `Compile`: Cards could refuse a `CursorLoader`, and the Feed could be the view that wants one.

Observations, for the session:
- **Reuse, do not add a second spelling.** A card's title, badge and fields are accessors, and an accessor already knows how to be sorted and filtered (the table's header controls, decided by the Loader's lists). The controls should come from the same machinery as `Table`'s, drawn for items (a sort choice, filters, a search box), not a new query system. The design record has the precedent: a table-level `Search` was removed because it was a second way to say what `SearchRows` says (`design-decisions.md`, search); a search box on Cards should be the accessors' own text matching, and declared only if there is a reason it is not.
- **Where this puts Cards against Table.** Cards with a Rows or Paged source, sort, filter, search, per-item actions and a `Key` is a Table drawn as cards. The difference that remains is the *item*: an image first, no columns to compare. By the owner's own test (a Table is a structured list, and merging them makes no sense) that may still be a different view, but the gap is smaller than it was, and the rubric's question "one idea, or a second spelling?" has to be asked of Cards against Table now, and not only against List. Option C of section 1 (`Table{Layout: Cards}`) comes back as a question; the lean here is still no (columns are the model of a Table, slots are the model of a card), but the shared part, the query controls, belongs in one place.
- **Paging.** Table pages with a pager (a window by offset); Cards and List use Show more. A filtered and sorted set has the same choice: pager or Show more. Open.
- **"Fully known" is not always true.** A `PagedLoader` has a total, not the whole set, and the source does the work; Cards over it would filter and sort by the source's query, as a Table does. Only the Feed, with a cursor, cannot.

### Agreed (owner, after the third note)

- Cards and Table stay two views: columns are a Table's model and slots are a card's; close programmatically, different conceptually and semantically (so option C, `Table{Layout: Cards}`, is out).
- A Paged source has a total and not the whole set, and the source does the work; only a Feed source truly cannot be filtered or sorted.
- The query controls of Cards come from the Table's machinery, and **which are enabled depends on what the Loader supports** (as a Table's already do: a Feed has no filters, and its sort is of a page). Open still: pager or Show more for a queried set.

### Fourth note: the Table's pager, extracted and used by every view that has a Loader

The owner: the Table's pager is the more stable one, and can be extracted and reused in every place that has a Loader and has to control what is loaded by hand.

What the code says. There are already two pagers in `internal/render/templates/components/table.templ`: `Pager` (offset windows, with a total) and `CursorPager` (First page, Previous, Next, for a `CursorLoader`, which holds the cursor, the first row's number and the pages before it in the address). So the pager already **adapts to the kind of Loader**; what is Table's is the state around it (`pagerLinks`, `pager` in `render/table.go`, the paging parameters and the window arithmetic in the runtime). The extraction is of that model, so that a `List`/Feed and `Cards` use it too, and `Show more` (`<name>.limit`, accumulating, `data-more`) is retired.

For:
- One way to control what is loaded, in every Loader-backed view (rubric: one idea, not a second spelling). Today a list says "N shown" and Show more, a table says "Showing 1-25 of 140" and pages; a visitor learns two.
- A page is a fixed number of items, so **the panel's height is stable by construction**. That is what PR #262 had to hold by script on Show more (and the foot that had to keep its height); with a pager those two go away where Show more goes. It is also a no-script answer, not a script patch.
- Capability follows the Loader as agreed above: Rows and Paged get the offset pager with a total, a Feed gets the cursor pager.

Against, or open:
- **Show more accumulates; a pager replaces.** For a set that is browsed (Cards) the pager is right. For a Feed that is *read in time* the reader may want to keep what is read and load older entries under it. The cursor pager's Previous/Next is the existing answer for a log source, and an offset pager on a log that gets new items at the head shifts under the reader (rows repeat or skip), which is why the Feed source is cursor-based. Whether a Feed uses the cursor pager, or keeps a "load older" of its own, is the open question; the lean is the cursor pager, so there is one model, and "newer/older" wording for time.
- **Addresses change.** `<name>.limit` goes; `<name>.offset` (and the cursor parameters) are used. Copied links of lists break; it is a prerelease.
- **What else has a Loader.** `Table`, `List`/Feed, `Cards`; the export follows a Loader to its end, and `Calendar` has its own `Load(ctx, Span)` and is not one. A search result list (`Hit`) is not a Loader either.
- **Live append** (ixq) interacts with page 1 only: the first page is the live one.

### Decided (owner, webui-ixq)

- **A `Feed` view of its own**, over the item model of `Cards` (one `ir.Items`, with `Sequence` and `Steps`). Not named as an AI feature.
- **Nested results:** each item has a slice of steps, got by `Feed.Steps` (`Feed[M, S]` has the step type `S` and `Step`-prefixed accessors; first a public `Steps[M, E]` struct, replaced on the owner's say); one level, no actions of their own. The word is `Steps`, not `Events` (`observe` has events).
- **`FeedLoader` is renamed `CursorLoader`.**
- **No SSE and no `LiveLoader`.** The live tail is the existing panel refresh (`Loaded.RefreshAfter`, polled and replaced in place, with Pause and Resume) plus one script behaviour: the end of the feed is followed when it was in view. Push and appending only what is new are left as a bead, to be decided from a real app.
- **Second iteration (owner):** a `Time` slot on a `Feed` and a `StepTime` (named `Time` and not `When`: `webui.When` is the conditional layout) (a time at the right of the head); a `Steps.Detail` accessor, drawn behind a disclosure that is closed; the semantics stay `ol`/`li`. Seen in others: a step is one line with its output collapsed (AI Elements `Tool`), an approval is its own item that becomes a receipt (assistant-ui), a timeline marks each event with a tinted marker and a time (Tabler, Primer), and the ARIA feed pattern is for content that loads as it is scrolled. Infinite scroll, loading older items above, an append-only tail and `role="feed"` are one later piece of work.
- **Third iteration (owner): an event feed.** `Body` (Markdown), `Image`, `NewestAtTop`, `DaySeparators`, and a scrolling box with a "Load earlier" link in place of the pager; infinite scroll was declined by the owner. See design-decisions, "A Feed is generalised".
- Left out of the first version, each its own bead: older history above a live feed's first page, per-step actions, keyboard shortcuts for item actions.

