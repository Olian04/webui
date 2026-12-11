package runtime

import "context"

// noObserver is the Observer of an app that was given none: it is told, and does nothing.
type noObserver struct{}

func (noObserver) Begin(context.Context, string, string) func(int)    { return func(int) {} }
func (noObserver) Load(context.Context, string, string) func(error)   { return func(error) {} }
func (noObserver) Action(context.Context, string) func(string, error) { return func(string, error) {} }
func (noObserver) Export(context.Context, string, string) func(error) { return func(error) {} }
func (noObserver) Search(context.Context) func()                      { return func() {} }
func (noObserver) SearchPage(context.Context, string) func(error)     { return func(error) {} }
func (noObserver) NavEntries(context.Context, string) func(error)     { return func(error) {} }
