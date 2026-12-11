package runtime

import (
	"context"
	"time"
)

// noObserver is the Observer of an app that was given none: it is told, and does nothing.
type noObserver struct{}

func (noObserver) Begin(context.Context) func(string, string, int, time.Time) {
	return func(string, string, int, time.Time) {}
}
func (noObserver) Load(context.Context, string, string, time.Time, error) {}
func (noObserver) Action(context.Context, string, string)                 {}
func (noObserver) Export(context.Context, string, string)                 {}
func (noObserver) Search(context.Context, time.Time)                      {}
func (noObserver) SearchFailed(context.Context, string)                   {}
func (noObserver) NavEntriesFailed(context.Context, string)               {}
