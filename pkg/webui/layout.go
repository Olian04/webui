package webui

import (
	"context"
	"fmt"
	"maps"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
)

// Stack lays out Views vertically, in a column. Its elements may be any
// [View], including other layouts.
type Stack []View

// Split lays out Views side by side, as equal columns: it is [Columns] with no Weight on any column, and
// is the short way to write it. It wraps as Columns does, by the least width of a column. Its elements may be any [View].
type Split []View

// Column is one column of a [Columns]: a View, and its share of the width.
type Column struct {
	// Weight is the column's share of the row, relative to the others: Columns{{Weight: 25, View: a}, {Weight: 50, View: b}, {Weight: 25, View: c}}
	// is 25/50/25, and a Weight of 1 and one of 3 is 25/75. Zero is 1, so a Column with no Weight is as wide as any other.
	Weight uint8

	// View is what the column shows. It may be any [View], including another layout.
	View View
}

// Columns lays out Views side by side in a row, each as wide as its Weight says: 25/75, 75/25 and 25/50/25 are
// {1, 3}, {3, 1} and {1, 2, 1}. [Split] is Columns of equal weights.
//
// A column is never narrower than 280px. When a row cannot hold all of its columns at that width, the last of them
// move to a row of their own, and each row shares its width by weight in the same way: 25/50/25 on a narrow screen is a
// row of 25/50 above one of 25, and on a narrower one three rows of one. On a screen too narrow for two columns it is
// one column, in the order declared.
type Columns []Column

// When shows its View only while Show says so of what Load reads, and leaves no gap when it does not. Load reads the model the condition is decided from, as a panel's
// Load does, and Show is a [BoolLike] of that model, a [Bool] or an [OptionalBool], the same accessor that a form or a table shows it with; "show when false" is a Bool whose Load returns the negation, and a value that is not set is not shown. The View
// loads its own data: the model is not passed to it, so a View that needs what Load read asks for it too, and an app that cares caches it, as it does for any two panels.
//
// A When is a layout that loads, and loads for the condition alone. It runs Load, then Show, then builds its View, so its Load is in front of the View's: keep it cheap. If Load fails the
// panel says "Could not load", the cause is logged and the View is not shown, since a condition that cannot be decided does not hold. A [Loaded.RefreshAfter] from it does nothing, since a
// layout has nowhere to be refreshed from; the View's own panels refresh themselves.
//
// What a When hides cannot be reached. A refresh, a form post or an export that names a panel under a When that does not hold is answered as it would be for a panel that is not there, and
// a failed Load is as good as a condition that does not hold. The condition is asked again for each such request. That is how a panel that is shown only to some stays out of reach of the others, but
// a When is for what a page shows: the page's Guard is what lets a visitor open it, and an Action's Guard is what lets them act.
//
// Its position is that of one child, so a panel's view id is the same whether it is shown or not. A When in a [Columns] that does not hold leaves an empty column, which is not drawn,
// so the row wraps as if it were not declared; in a [Tabs] it leaves a blank tab, so put it outside.
type When[M any] struct {
	// Load reads what the condition is decided from. It is called on every request that draws the page, and on every request for a panel under it.
	Load func(ctx context.Context) (M, Loaded)

	// Show says whether the View is shown, of the model Load read: a [Bool], or an [OptionalBool], which is not shown when it is not set. Its Label, Store, Help, NoSort and NoFilter do nothing here,
	// as they do nothing where an accessor is only read.
	Show BoolLike[M]

	// View is what is shown. It may be any [View], including another When, which is "and".
	View View
}

// Tab is one panel in Tabs. It is selected in the address by its ID, or by its label in lower
// case with dashes for anything else: the "Raw events" tab is "?tabs.tab=raw-events".
type Tab struct {
	// Label is the text of the tab, and what names it in the address unless an ID does.
	Label string

	// ID is the tab's identity, which outlives its label: a saved link that selects the tab ("?tabs.tab=raw-events") names it by its ID, or by its label in lower case with
	// dashes when there is none. Reword or translate the label and the link still selects the tab if it has an ID. It is lower-case letters, digits and single dashes.
	ID string

	// View is what the tab shows, loaded only while the tab is selected.
	View View
}

func (t Tab) key() string {
	if t.ID != "" {
		return t.ID
	}
	return args.Slug(t.Label)
}

// Tabs is a set of labelled Views, of which one is shown at a time. The selected
// tab is kept in the address as "tabs.tab" ("tabs-2.tab" for a second Tabs on the
// page), so it survives a reload and can be linked to. The library owns that
// parameter. Only the selected panel is loaded, and an empty or unknown value
// selects the first.
type Tabs []Tab

// ASSERT: layouts implement View
var (
	_ View = Stack(nil)
	_ View = Split(nil)
	_ View = Columns(nil)
	_ View = When[struct{}]{}
	_ View = Tabs(nil)
)

func (s Stack) validateView(v *viewValidator) { validateChildren(v, "Stack", s) }

func (s Split) validateView(v *viewValidator) { validateChildren(v, "Split", s) }

func (c Columns) validateView(v *viewValidator) {
	if len(c) == 0 {
		v.add(ErrMissing, "Columns has no Column", "Declare at least one Column, with the View it shows and, if it is not as wide as the others, a Weight.")
	}
	for i, col := range c {
		if col.View == nil {
			v.add(ErrNil, fmt.Sprintf("Columns[%d].View is nil", i), "Set View to "+viewKinds+".")
			continue
		}
		col.View.validateView(v)
	}
}

func (w When[M]) validateView(v *viewValidator) {
	if w.Load == nil {
		v.add(ErrMissing, "a When has no Load", "Set Load to func(ctx) (M, Loaded), reading what the condition is decided from.")
	}
	if w.Show == nil || !w.Show.hasLoad() {
		v.add(ErrMissing, "When.Show has no Load", "Set Show to a Bool, or an OptionalBool, with a Load that says whether the View is shown of the model.")
	}
	if w.View == nil {
		v.add(ErrNil, "When.View is nil", "Set View to "+viewKinds+".")
		return
	}
	w.View.validateView(v)
}

func validateChildren(v *viewValidator, what string, children []View) {
	for i, c := range children {
		if c == nil {
			v.add(ErrNil, fmt.Sprintf("%s[%d] is nil", what, i), "Remove it or declare a view.")
			continue
		}
		c.validateView(v)
	}
}

func (t Tabs) validateView(v *viewValidator) {
	if len(t) == 0 {
		v.add(ErrMissing, "Tabs has no Tab", "Declare at least one Tab.")
	}
	seen := map[string]bool{}
	// The panels of one Tabs are never on screen together, so each starts from the view IDs that were taken before the Tabs, and may repeat another panel's.
	before, all := maps.Clone(v.viewIDs), map[string]bool{}
	for i, p := range t {
		if p.ID != "" {
			if err := args.ValidID(p.ID); err != nil {
				v.addCause(ErrInvalid, err, fmt.Sprintf("Tabs[%d]: the ID %q of the tab %q is not valid: %v", i, p.ID, p.Label, err),
					"An ID is lower-case letters, digits and single dashes, such as \"raw-events\".")
			}
		}
		switch {
		case p.Label == "":
			v.add(ErrMissing, fmt.Sprintf("Tabs[%d] has no Label", i), "Set Label; it is the tab text.")
		case p.key() == "":
			v.add(ErrInvalid, fmt.Sprintf("Tabs[%d]: the label %q has no letters or digits to name the tab by", i, p.Label),
				"Set ID on the tab, such as ID: \"logs\", or use a label with a letter or digit in it.")
		case seen[p.key()]:
			v.add(ErrDuplicate, fmt.Sprintf("Tabs[%d]: the tab %q has the same name, %q, as another", i, p.Label, p.key()),
				"Set ID on one of them (or reword a label): a tab is named by its ID, or by its label in lower case.")
		}
		seen[p.key()] = true
		if p.View == nil {
			v.add(ErrMissing, fmt.Sprintf("Tabs[%d] has no View", i), "Set View to "+viewKinds+".")
			continue
		}
		v.viewIDs = maps.Clone(before)
		p.View.validateView(v)
		maps.Copy(all, v.viewIDs)
	}
	v.viewIDs = all
	if len(all) == 0 {
		v.viewIDs = before
	}
}

func (s Stack) lowerView(at ir.Pos) ir.Node {
	return &ir.Stack{At: at, Nodes: lowerChildren(at, s)}
}

func (s Split) lowerView(at ir.Pos) ir.Node {
	out := &ir.Columns{At: at, Nodes: lowerChildren(at, s)}
	for range s {
		out.Weights = append(out.Weights, 1)
	}
	return out
}

func (c Columns) lowerView(at ir.Pos) ir.Node {
	out := &ir.Columns{At: at}
	for i, col := range c {
		out.Nodes = append(out.Nodes, col.View.lowerView(childPos(at, i)))
		out.Weights = append(out.Weights, max(int(col.Weight), 1))
	}
	return out
}

func (w When[M]) lowerView(at ir.Pos) ir.Node {
	return &ir.When{At: at, Load: eraseLoad(w.Load), Show: fieldOf[M](w.Show, "w"), Child: w.View.lowerView(childPos(at, 0))}
}

func (t Tabs) lowerView(at ir.Pos) ir.Node {
	out := &ir.Tabs{At: at}
	for i, p := range t {
		out.Tabs = append(out.Tabs, ir.Tab{Key: p.key(), Label: p.Label, Child: p.View.lowerView(childPos(at, i))})
	}
	return out
}

func lowerChildren(at ir.Pos, children []View) []ir.Node {
	out := make([]ir.Node, len(children))
	for i, c := range children {
		out[i] = c.lowerView(childPos(at, i))
	}
	return out
}

// childPos is the only place an Addr grows. It is derived from position and
// nothing the user typed, so a refresh request cannot name anything else.
func childPos(at ir.Pos, i int) ir.Pos {
	return append(append(ir.Pos(nil), at...), i)
}

// assignViewIDs names the view state of every table, list of items, calendar and tabs on a page: the part
// before the dot in "devices.sort", "latest.limit", "releases.month" and "tabs.tab". A table is named by its title,
// spelled as the address spells any label, and a Tabs is "tabs". A name that
// something else on screen already has gets "-2", then "-3". The panels of one Tabs
// are never on screen together, so each starts from the names taken before the Tabs
// and may repeat another panel's: the same table in two panels keeps its sort and
// filters in both.
func assignViewIDs(body ir.Node) {
	var walk func(n ir.Node, taken map[string]bool)
	claim := func(base string, taken map[string]bool) string {
		id := base
		for n := 2; taken[id]; n++ {
			id = fmt.Sprintf("%s-%d", base, n)
		}
		taken[id] = true
		return id
	}
	// The IDs that views were given are kept as they were written, and what is named by a title keeps out of their way, wherever on the page they are.
	taken0 := map[string]bool{}
	var reserve func(n ir.Node)
	reserve = func(n ir.Node) {
		switch n := n.(type) {
		case *ir.Table:
			if n.ID != "" {
				taken0[n.ID] = true
			}
		case *ir.Items:
			if n.ID != "" {
				taken0[n.ID] = true
			}
		case *ir.Calendar:
			if n.ID != "" {
				taken0[n.ID] = true
			}
		}
		if n != nil {
			for _, c := range n.Children() {
				reserve(c)
			}
		}
	}
	reserve(body)
	walk = func(n ir.Node, taken map[string]bool) {
		switch n := n.(type) {
		case *ir.Tabs:
			n.ID = claim("tabs", taken)
			all := maps.Clone(taken)
			for _, body := range n.Children() {
				panel := maps.Clone(taken)
				walk(body, panel)
				maps.Copy(all, panel)
			}
			maps.Copy(taken, all)
		case *ir.Table:
			if n.ID == "" {
				base := args.Slug(n.Title)
				if base == "" {
					base = "table"
				}
				n.ID = claim(base, taken)
			}
		case *ir.Items:
			if n.ID == "" {
				n.ID = claim(itemsViewID(n), taken)
			}
		case *ir.Calendar:
			if n.ID == "" {
				n.ID = claim(calendarViewID(n), taken)
			}
		default: // a layout: what it holds is named among what is around it
			if n != nil {
				for _, c := range n.Children() {
					walk(c, taken)
				}
			}
		}
	}
	walk(body, taken0)
}
