package webui

import (
	"fmt"

	"github.com/Olian04/webui/internal/ir"
)

// stepsLike is the steps of a [Feed] of any type of step, which is what the items model holds, so that it is not about the type of a step. Only a stepsSpec is one.
type stepsLike[M any] interface {
	validateSteps(v *viewValidator, at string)
	lowerSteps() *ir.Steps
}

// stepsSpec is what a Feed says about its steps: how to get them from an item, and how one step is drawn, with the accessors that read a step. A step is an S, and an item is an M, so a
// step is shown as a Table's column is, with no markup to write. It is built from the fields of the Feed that name the steps (Steps, StepHeadline, StepBadge, StepTime, StepMeta and
// StepDetail), and those are validated here, named as the Feed has them.
type stepsSpec[M, S any] struct {
	load     func(M) []S
	headline Accessor[S]
	badge    SelectLike[S]
	time     Accessor[S]
	meta     []Accessor[S]
	detail   Accessor[S]
}

// ASSERT: stepsSpec implements stepsLike
var _ stepsLike[struct{}] = stepsSpec[struct{}, struct{}]{}

// validateSteps checks the steps of the Feed that at names (such as "Feed"): the fields are named as the Feed has them.
func (s stepsSpec[M, S]) validateSteps(v *viewValidator, at string) {
	if s.load == nil {
		v.add(ErrMissing, at+".Steps is nil", "Set Steps to func(M) []S, returning the steps of an item, in order, or remove the fields that name its steps.")
	}
	if s.headline == nil {
		v.add(ErrNil, at+".StepHeadline is nil", "A step has a title: set StepHeadline to an accessor for its text, such as a String.")
	} else {
		checkAccessor[S](v, s.headline, at+".StepHeadline", accessorSite{where: at + ".StepHeadline", headline: true}, map[string]bool{})
	}
	validateAccessors(v, s.meta, accessorSite{where: at + ".StepMeta"})
	if s.time != nil {
		checkAccessor[S](v, s.time, at+".StepTime", accessorSite{where: at + ".StepTime"}, map[string]bool{})
	}
	if s.detail != nil {
		checkAccessor[S](v, s.detail, at+".StepDetail", accessorSite{where: at + ".StepDetail"}, map[string]bool{})
	}
	validateBadge[S](v, at+".StepBadge", s.badge)
	// A step is not sorted, filtered or addressed, so its accessors need not differ, but a step shown twice is a mistake that a reader would not see.
	labels := map[string]bool{}
	for _, a := range s.shown() {
		if l := a.label(); l != "" {
			if labels[l] {
				v.add(ErrDuplicate, fmt.Sprintf("%s: the headline, facts, badge, time and detail of a step have the label %q twice", at, l), "Reword one of them, so that a reader can tell them apart.")
			}
			labels[l] = true
		}
	}
}

// shown are the accessors of a step in the order they are drawn.
func (s stepsSpec[M, S]) shown() []Accessor[S] {
	var out []Accessor[S]
	if s.headline != nil {
		out = append(out, s.headline)
	}
	for _, a := range s.meta {
		if a != nil {
			out = append(out, a)
		}
	}
	if s.badge != nil && s.badge.badge().load {
		out = append(out, s.badge)
	}
	if s.time != nil {
		out = append(out, s.time)
	}
	if s.detail != nil {
		out = append(out, s.detail)
	}
	return out
}

func (s stepsSpec[M, S]) lowerSteps() *ir.Steps {
	out := &ir.Steps{
		Get: func(item any) []any {
			steps := s.load(item.(M))
			all := make([]any, len(steps))
			for i, step := range steps {
				all[i] = step
			}
			return all
		},
		Headline: fieldOf[S](s.headline, "sh"),
		Meta:     lowerAccessors(s.meta, "sm"),
	}
	if s.badge != nil && s.badge.badge().load {
		f := fieldOf[S](s.badge, "sb")
		out.Badge = &f
	}
	if s.time != nil {
		f := fieldOf[S](s.time, "sw")
		out.Time = &f
	}
	if s.detail != nil {
		f := fieldOf[S](s.detail, "sd")
		out.Detail = &f
	}
	return out
}

// NoSteps is the type of step of a [Feed] that has none: Feed[Job, NoSteps], as a page that takes no arguments is a Page[NoArgs].
type NoSteps struct{}
