package webui

import "github.com/Olian04/webui/internal/ir"

// Feed is a panel of items of a model that are read in order, one after the other, and acted on: a job's log, a deploy's stages, a queue of requests to approve, an audit trail. It is the
// view for a sequence, where [Cards] is for a set that is browsed, and a [Table] for records that are compared by their columns.
//
// An item is a headline, a [Badge] beside it for its status, a line of small facts, the steps that belong to it, and the buttons of [Feed.Actions] at its foot. Its steps are the item's
// own list, one level: a job is an item and its calls are its steps, and calls that ran side by side are the steps of an item that says so. An item and its steps are got from the
// same model, so a Loader that returns the jobs is all the source there is. A step is an S and an item an M: [Feed.Steps] returns the steps of an item, and the accessors whose names begin
// with Step read one step, so that a step is shown as an item's headline and facts are, with no markup to write. A Feed that has no steps names [NoSteps] as its S.
//
// It shows one page of what its Loader gives it, in the order the Loader gives it: the library does not decide which end of a sequence is the newest, so a source that wants the newest last
// returns it last. A page is a [PageSize] of items (25 when that is left zero), with the footer of a table, a link to the same page of the app, so that it works without script; with script
// it replaces the panel in place. A [CursorLoader] is the natural source of a log, and the footer reads First page, Previous and Next. The sort and the filters of [Cards] are the same: a
// feed offers them by what it shows, under the same rules as its Loader says.
//
// A Feed is as live as its Load says. A Load that returns [Loaded.RefreshAfter] has the panel asked for again after that time, which with script replaces it in place and puts a Pause and
// Resume in its head, as for any panel that is not final (see "Following a job"). When the end of the feed is in view before the panel is replaced, it is in view after it, so a log that grows
// at its tail is followed; a reader who has scrolled away is left where they are. Without script the panel says how long to wait, and the visitor reloads. It replaces the page on screen: it
// is polling, and not a stream.
//
// Key is required: an action, and a click on a headline, name an item by identity and never by position, and a feed is a sequence of things that stay the same ones. Every field has the
// meaning it has in [Cards], and [Feed.Actions] are the controls of [Table.Actions], with the same rules.
type Feed[M, S any] struct {
	// Title is the panel's heading, and, when it has no ID, names the panel's view state in the address: "job-log" for a Feed titled "Job log", and "feed" when it has none.
	Title string

	// ID names the panel's view state in the address ("job-log.offset"): the title in lower case with dashes when it is empty, so rewording the title moves every
	// address that has its state; set an ID to keep them where they are. It is lower-case letters, digits and single dashes, and no other panel of the page
	// has it (two panels of one Tabs may, as only one is on screen).
	ID string

	// Description is a description, shown in a popover from an information icon beside the title.
	Description string

	// HeadActions are buttons and links in the panel's head, at the right of its title, for the panel as a whole: an [Action] or a [Link] of [NoArgs], as in a
	// [Toolbar], and with the same Guard, Confirm and Role. They are not a menu: each is drawn, and an app that has more than a few has a Toolbar.
	HeadActions []ToolbarItem

	// Loader is where the items come from, in the order they are shown: a [RowsLoader] hands over every item and the library pages them, a [PagedLoader] is asked for the window of the
	// page on screen, and a [CursorLoader] for the page that starts at the cursor. The loader is called on every request that needs the panel's items, and the library keeps nothing
	// between requests: if asking is costly, cache it in your app.
	Loader Loader[M]

	// Headline is the item's title: an accessor for text, such as a [String]. It is required. It is text, and the address it leads to is Open's.
	Headline Accessor[M]

	// Open is what a click on an item's headline does, as for [Cards.Open]: a [Link] to a page of the app, an [Href], or an [Action]. Left nil, no item leads anywhere.
	Open Control[M]

	// Actions render as a control per item, in a row at its foot, with the rules of [Cards.Actions] and [Table.Actions]: an [Action] is a button that posts, a [Link] or an [Href] leads
	// somewhere, an item for whom a Guard returns an error has no button for it, and [Disabled] draws it disabled. They are how a visitor approves, denies, stops or retries what an item
	// stands for.
	Actions []Control[M]

	// Key identifies an item, such as by its ID. It is required: a request names an item by identity and never by position, and is found again among the items that Load returns.
	Key func(M) string

	// Meta are the small facts under the headline, in order, separated by a dot: an item that has no value for one (an empty text) is shown without it.
	Meta []Accessor[M]

	// Badge is a [Select] drawn beside the headline, which is the status of the item: Running, Done, Waiting for approval. Left empty, no item has one.
	Badge SelectLike[M]

	// Time is when the item happened, drawn at the right of its head, before the badge: an accessor for a moment, such as a [Time] or an [OptionalTime], whose Format can say "3 min ago", or a
	// [String]. An item that has no value for it is drawn without. It is shown and not sorted or filtered: a feed is in the order its Loader gives, and what is in Meta is the app's to query.
	Time Accessor[M]

	// Steps returns the steps of an item, all of them, in the order they are shown, drawn under it: the calls that a job made, the stages of a deploy, the checks of a run. A nil or empty
	// slice is an item that has none, and a nil Steps is a Feed that has none, which names [NoSteps] as its S and sets no field that begins with Step. A step is one level: it has no steps of
	// its own, and no buttons; what a visitor can do is done to the item.
	Steps func(M) []S

	// StepHeadline is a step's title: an accessor for text, such as a [String]. It is required when Steps is set.
	StepHeadline Accessor[S]

	// StepBadge is a [Select] drawn beside the step's headline, such as its outcome. Left empty, no step has one.
	StepBadge SelectLike[S]

	// StepTime is when the step happened, drawn at the right of its head before the badge, as [Feed.Time] is for an item: an accessor for a moment, or a [String]. A step with no value is
	// drawn without.
	StepTime Accessor[S]

	// StepMeta are the small facts under the step's headline, in order, separated by a dot; a step that has no value for one (an empty text) is shown without it.
	StepMeta []Accessor[S]

	// StepDetail is what the step produced, such as its output: a [Code], a [Markdown] or a [String]. It is drawn under the step behind a disclosure that is closed, which is headed by the
	// accessor's Label (such as "Output") and works without script; a step with no value for it has none. Script keeps one that a reader has opened open when the panel is replaced by a refresh.
	StepDetail Accessor[S]
}

// ASSERT: Feed implements View
var _ View = Feed[struct{}, struct{}]{}

func (f Feed[M, S]) spec() itemsSpec[M] {
	spec := itemsSpec[M]{
		what: "Feed", title: f.Title, id: f.ID, desc: f.Description, head: f.HeadActions, loader: f.Loader,
		headline: f.Headline, open: f.Open, actions: f.Actions, key: f.Key, meta: f.Meta, badge: f.Badge,
		sequence: true, time: f.Time,
	}
	if f.Steps != nil {
		spec.steps = stepsSpec[M, S]{load: f.Steps, headline: f.StepHeadline, badge: f.StepBadge, time: f.StepTime, meta: f.StepMeta, detail: f.StepDetail}
	}
	return spec
}

func (f Feed[M, S]) validateView(v *viewValidator) {
	// What names a step has nothing to be about when there are no steps: it is left out by mistake, or the Steps is.
	if f.Steps == nil {
		for _, step := range []struct {
			name string
			set  bool
		}{
			{"StepHeadline", f.StepHeadline != nil}, {"StepBadge", f.StepBadge != nil}, {"StepTime", f.StepTime != nil}, {"StepMeta", len(f.StepMeta) > 0}, {"StepDetail", f.StepDetail != nil},
		} {
			if step.set {
				v.add(ErrConflict, "Feed."+step.name+" is set but Feed has no Steps", "Set Steps to func(M) []S, returning the steps of an item, or remove the fields that name its steps.")
			}
		}
	}
	f.spec().validate(v)
}

func (f Feed[M, S]) slot() placed { return placed{view: f} }

func (f Feed[M, S]) lowerView(at ir.Pos) ir.Node { return f.spec().lower(at) }
