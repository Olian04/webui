package webui

import (
	"fmt"

	"github.com/Olian04/webui/internal/ir"
)

// Steps are the things that belong to one item of a [Feed], in order, drawn under it: the calls that a job made, the stages of a deploy, the checks of a run. A step is read as an
// item is: a headline, a badge beside it and a line of small facts, each shown as its accessor says. A step is an E, and an item is an M: Load returns an item's steps, and the
// accessors read one step, so a step is shown as a Table's column is, with no markup to write.
//
// An item whose steps run side by side is the group of them: the item's headline says what they are (such as "3 tools in parallel"), and its steps are the parts. A step has no
// steps of its own, and no actions; what a visitor can do is done to the item. An item with no steps is drawn as it is, and the steps are not part of what a Feed is sorted or
// filtered by.
//
//	Steps: webui.Steps[Job, Call]{
//		Load:     func(j Job) []Call { return j.Calls },
//		Headline: webui.String[Call]{Label: "Call", Load: func(c Call) string { return c.Name }},
//		Badge:    callStatus,
//	},
type Steps[M, E any] struct {
	// Load returns the steps of an item: all of them, in the order they are shown. A nil or empty slice is an item that has none.
	Load func(M) []E

	// Headline is a step's title: an accessor for text, such as a [String]. It is required.
	Headline Accessor[E]

	// Badge is a [Select] drawn beside the step's headline, such as its outcome. Left empty, no step has one.
	Badge SelectLike[E]

	// Meta are the small facts under the step's headline, in order, separated by a dot; a step that has no value for one (an empty text) is shown without it.
	Meta []Accessor[E]

	// Time is when the step happened, drawn at the right of its head, before the badge, as [Feed.Time] is for an item: an accessor for a moment, or a [String]. A step with no value is drawn without.
	Time Accessor[E]

	// Detail is what the step produced, such as its output: a [Code], a [Markdown] or a [String]. It is drawn under the step behind a disclosure that is closed, which is headed by the accessor's Label
	// (such as "Output") and works without script; a step with no value for it has none. Script keeps one that a reader has opened open when the panel is replaced by a refresh.
	Detail Accessor[E]
}

// StepsLike is [Steps] of any type of step, which is what a [Feed] is given when it is not about the type of its steps. Only a Steps is one.
type StepsLike[M any] interface {
	validateSteps(v *viewValidator, at string)
	lowerSteps() *ir.Steps
}

// ASSERT: Steps implements StepsLike
var _ StepsLike[struct{}] = Steps[struct{}, struct{}]{}

func (s Steps[M, E]) validateSteps(v *viewValidator, at string) {
	if s.Load == nil {
		v.add(ErrMissing, at+" has no Load", "Set Load to func(M) []E, returning the steps of an item, in order.")
	}
	if s.Headline == nil {
		v.add(ErrNil, at+".Headline is nil", "A step has a title: set Headline to an accessor for its text, such as a String.")
	} else {
		checkAccessor[E](v, s.Headline, at+".Headline", accessorSite{where: at + ".Headline", headline: true}, map[string]bool{})
	}
	validateAccessors(v, s.Meta, accessorSite{where: at + ".Meta"})
	if s.Time != nil {
		checkAccessor[E](v, s.Time, at+".Time", accessorSite{where: at + ".Time"}, map[string]bool{})
	}
	if s.Detail != nil {
		checkAccessor[E](v, s.Detail, at+".Detail", accessorSite{where: at + ".Detail"}, map[string]bool{})
	}
	validateBadge[E](v, at+".Badge", s.Badge)
	// A step is not sorted, filtered or addressed, so its accessors need not differ, but a step shown twice is a mistake that a reader would not see.
	labels := map[string]bool{}
	for _, a := range s.shown() {
		if l := a.label(); l != "" {
			if labels[l] {
				v.add(ErrDuplicate, fmt.Sprintf("%s: the headline, facts and badge of a step have the label %q twice", at, l), "Reword one of them, so that a reader can tell them apart.")
			}
			labels[l] = true
		}
	}
}

// shown are the accessors of a step in the order they are drawn.
func (s Steps[M, E]) shown() []Accessor[E] {
	var out []Accessor[E]
	if s.Headline != nil {
		out = append(out, s.Headline)
	}
	for _, a := range s.Meta {
		if a != nil {
			out = append(out, a)
		}
	}
	if s.Badge != nil && s.Badge.badge().load {
		out = append(out, s.Badge)
	}
	if s.Time != nil {
		out = append(out, s.Time)
	}
	if s.Detail != nil {
		out = append(out, s.Detail)
	}
	return out
}

func (s Steps[M, E]) lowerSteps() *ir.Steps {
	out := &ir.Steps{
		Get: func(item any) []any {
			steps := s.Load(item.(M))
			all := make([]any, len(steps))
			for i, step := range steps {
				all[i] = step
			}
			return all
		},
		Headline: fieldOf[E](s.Headline, "sh"),
		Meta:     lowerAccessors(s.Meta, "sm"),
	}
	if s.Badge != nil && s.Badge.badge().load {
		f := fieldOf[E](s.Badge, "sb")
		out.Badge = &f
	}
	if s.Time != nil {
		f := fieldOf[E](s.Time, "sw")
		out.Time = &f
	}
	if s.Detail != nil {
		f := fieldOf[E](s.Detail, "sd")
		out.Detail = &f
	}
	return out
}
