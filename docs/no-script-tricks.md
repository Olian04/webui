# Interactivity without script

Every page of the library works with script off, and script only adds to it (see the "JS off" badge in the status bar). That rule is kept by a small set of tricks, each a few lines of HTML and CSS that the browser does for us. This file lists them, with where each is used, so that the next control is built from them before it is built from script. Add to it when you find another, and say what it costs.

Browser support: the suite and these notes were tested in Chromium only. Each trick says what a browser that lacks it gets; the rule is that it gets the plain version, and never a broken one.

## Opening things

**`commandfor` and `command` (invoker commands) open and close a `<dialog>` with a button.** `<button type="button" commandfor="id" command="show-modal">` opens the dialog with that id as a modal; `command="close"` closes it. No script, and the browser gives the top layer, the focus trap, the inert page behind it, Escape, and the return of focus to the button. Used by: the preview of an uploaded file (`field.templ`), a confirmation (`button.templ`), the code that is read (`codeView`: a table cell, a field, an item and a card), and the editor's large modal (`codeFull`) in `internal/render/draw.templ`. `closedby="closerequest"` or `"any"` says how it may be dismissed (Escape, and a click outside). *Costs:* the button needs the dialog's id, so a place that cannot make a unique one draws no button.

**A dialog that is drawn in place while it is closed.** A `<dialog>` is `display: none` until it is opened, but that is a style, and a rule on `dialog:not([open])` can draw it as an ordinary block (`display: block; position: static; margin: 0; padding: 0; border: 0; background: none; width: auto; max-width: none; opacity: 1; transition: none`). Then **the content is in the page once**: it is read in its place, and the same element is the modal when the button opens it (CSS on `dialog[open]` makes it a large modal with the page around it, as the preview of a picture is). Nothing is moved or copied, so what is inside keeps its state: a Monaco editor that script has mounted over a textarea, and the textarea's place in its form, are as they were when it opens large. Used by `codeFull` (an editor in a form field), by `codeView` (all code that is read: `.code-dialog`, `.hl-state`). *Costs:* every rule the browser has for `dialog` has to be reset when it is closed (the list above), or it is drawn as a card; and a closed dialog that is inline is still in the tab order, which is right for code that is read in place.

**`<details>` is a disclosure with no script.** Used for a column's filter (a `<details>` holding a GET form, so it opens, submits and clears without script) and for the categories of the sidebar. `::details-content` and `interpolate-size: allow-keywords` animate it to and from `auto` height; a browser without them snaps.

**A checkbox and its `<label>` are a toggle.** The drawers of a phone (the sidebar from the left, the actions from the right) are a hidden `input[type=checkbox]` and a `<label for>`, and the CSS sibling and `:has()` selectors draw the open state. A toast's "dismiss" is a checkbox too (`.toast:has(.toast-close input:checked) { display: none }`), and the real button (`toast-close-js`) replaces it when script is on. Script adds only Escape to close a drawer. *Costs:* the state is not in the URL or in memory, so it is lost on a reload, which is right for a drawer and a toast.

**Focus and hover open a popover.** The information icon beside a label (`.tip`) shows its text on hover and on keyboard focus (`tabindex="0"`, `:focus` and `:hover` on the box), so it needs neither a pointer nor script.

## Choosing what to draw by the size it has

**A container's style query chooses between two drawings.** Code that is read (a table cell, a field, an item, a card) is the code when it fits its place and a summary with a button when it does not. The cell is `container-type: inline-size`; a box inside it works out a number in CSS and registers it with `@property --over { syntax: '<number>'; inherits: true; initial-value: 0 }`; then `@container style(--over: 0) { … }` draws one or the other. The number is made from lengths: `sign(calc(var(--cols) * 1ch - 100cqw + 18px))` is whether the longest line (`--cols` characters, set by the server) is wider than the cell (`ch` is the width of a character of the font the box is in, `cqw` is a percent of the container), clamped to 0 or 1, and `max()` joins it with a "more than `--tall-at` lines" test (3 in a cell, `Rows` elsewhere). A column that is resized changes the drawing, with no script. *Costs:* style queries, `sign()` and `@property` are in current Chromium and are the newest things the stylesheet uses; a browser without them is shown the summary and the button, which always works. The server's part is only to put the size in a `style` attribute (`codeSize`).

**`lh` and `ch` units size a box by its text.** A plain block of code (a toolbar value) at most N lines high is `max-height: calc(var(--code-rows) * 1lh + 10px)` with `overflow: auto`: it is as tall as its text up to N lines and then it scrolls, and the line height is the block's own. The server says N in a custom property (`--code-rows`); the stylesheet does the rest.

**`:has()` lets a parent know about a child.** The own line of a code block among an item's facts (`.item-fact:has(.hl)`), the bar of actions that exists only once a row is ticked (`form:not(:has(input[name='_sel']:checked)) .actionbar { display: none }`), and the loading marker at the end of a streamed page (`.arriving:not(:has(~ .arrived))`: shown until the page's last element has arrived) are all a parent that reacts to its content. Each is inside `@supports selector(:has(*))` where a browser without it would be left worse off: the bar is shown, and the marker is not.

## Making it look like it moved

**`@starting-style` and discrete transitions animate a dialog.** A dialog fades in from nothing (`@starting-style`) and out (a transition of `display` and `overlay`, which are discrete, held for the length of the fade), so that it is drawn while it goes. A browser that cannot do it closes the dialog at once.

**`scroll-snap`** keeps a row of cards at a card's width (`scroll-snap-type: x mandatory`, `scroll-snap-align: start`).

## Forms

**A form that does what it says with no script.** A filter, a sort and a search are GET forms and links, so the address is the state and a reload, a bookmark and the back button keep it; a filter form that cannot be inside another form is outside it and its controls name it with `form="id"`. A save is a POST that is answered with a redirect (post, redirect, get), and a refused one is answered with the page and the text as it was typed. Script only makes these a fetch that replaces a panel.

**The browser's own validation says what the server says.** A rule is written as an attribute (`required`, `maxlength`, `pattern`) and the server checks it again. Script gives the browser the library's words for it: `data-msg-value-missing`, `data-msg-too-long` and the rest (a `data-msg-` and the name of the property of the control's `ValidityState` in kebab case) are what `setCustomValidity` is given, so both say the same thing, and `title` is what a browser says after its own words when script is off.

**An editor is a textarea until script makes it one.** The code editor is `<div data-code-editor><textarea name=…>` (or `<pre>` when it is only read). The textarea is the field: it posts with the form, it has the rules, and it is the whole of the editor with script off. Script mounts Monaco over it, hides it, and keeps its value in step. The same is done for a diff (a unified diff is the page, and Monaco replaces it) and for a select, a phone number and a range (the control that posts is real HTML, and script draws the nicer one beside it).

## Layout

**A stretched link, and what has to be above it.** A clickable row is one anchor whose `::after` covers the row. A control that must stay reachable inside it (a button, a code block) is `position: relative; z-index: 1`, as `.hl-box` and `.code-wrap` are. A size container has no width of its own in a flex row (`.static`, `.item-fact`), so it is given `flex: 1 1 auto; min-width: 0` there.

**The classes that say whether script is there.** `html.js` is set by a script in the head, and `.js-only` is drawn only then; `<noscript>` holds what is for no script. A rule that is only true with script is scoped to them, and the status bar's "JS off" badge says which a page is in.

**`@supports` guards.** A rule that needs a newer feature is inside `@supports` where the version without it is a better fallback than the version with the rule half applied.

## When a trick is the wrong tool

- If the state has to survive a reload or be shared, it belongs in the address (a GET form or a link), not in a checkbox.
- If an id cannot be made for a thing, a trick that needs an id (an invoker command, `for`, `form=`) cannot be used for it: draw the plain version.
- If what has to happen is a calculation on the data (sorting, filtering, a diff), it is the server's, and script only fetches it.
- A trick that works in one browser is not yet a trick of the library: it is noted here with what the others get, and has a test in `tools/e2e` (Chromium).
