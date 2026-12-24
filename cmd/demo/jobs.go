package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/Olian04/webui/pkg/webui"
)

// The job log is what the collector has been told to do, in the order it was told: each job a line with its status, the steps it took, and, for a job that is waiting for a person,
// the buttons that decide it. It is a Feed, since it is read in order and acted on. The newest job is last, which is how the log is drawn (a Feed's Loader gives the latest first, so the Loader reverses what the board keeps), and a job that has not finished says so, so the
// panel is asked for again until every job has.

// JobStep is one thing that a job did: what it was, how it came out, and how long it took ("" for one that is still going).
type JobStep struct {
	Name, Outcome, Took string
	Output              string    // what it printed, "" for nothing
	At                  time.Time // when it ended, the zero time for one that is still going
}

// JobRun is a job as the page shows it: what it is, where it is, and what it did.
type JobRun struct {
	ID, Title, Status string
	Started           time.Time
	Steps             []JobStep
}

const (
	jobRunning = "running"
	jobWaiting = "waiting"
	jobDone    = "done"
	jobFailed  = "failed"
	jobDenied  = "denied"
)

// jobPart is a step of a job that goes on in the background: how long it takes, and whether it comes out well.
type jobPart struct {
	name string
	took time.Duration
	fail bool
}

// jobRecord is a job as the board keeps it. One that is going has parts and a start, and what it shows is worked out from how long it has been going; one that is not has the
// steps it ended with.
type jobRecord struct {
	id, title string
	status    string // "" for a job that is going
	steps     []JobStep
	started   time.Time
	parts     []jobPart
}

// jobBoard is the jobs, oldest first. Nothing in it knows about webui.
type jobBoard struct {
	mu   sync.Mutex
	runs []jobRecord
	n    int
}

var jobs = newJobBoard()

func newJobBoard() *jobBoard {
	t1, t2, t3 := time.Now().Add(-3*time.Hour).Truncate(time.Minute), time.Now().Add(-70*time.Minute).Truncate(time.Minute), time.Now().Add(-20*time.Minute).Truncate(time.Minute)
	return &jobBoard{runs: []jobRecord{
		{id: "job-1", title: "Nightly backup", status: jobDone, started: t1, steps: []JobStep{
			{"Snapshot", "ok", "41s", "12 volumes, 41 GB", t1.Add(41 * time.Second)},
			{"Upload", "ok", "9s", uploadLog, t1.Add(50 * time.Second)},
			{"Verify", "ok", "3s", "", t1.Add(53 * time.Second)}}},
		{id: "job-2", title: "Three site checks at once", status: jobFailed, started: t2, steps: []JobStep{
			{"Berlin", "ok", "2s", "", t2.Add(2 * time.Second)},
			{"Oslo", "failed", "5s", "dial tcp 10.0.3.4:443: i/o timeout\nretried 3 times, giving up", t2.Add(5 * time.Second)},
			{"Lyon", "ok", "3s", "", t2.Add(3 * time.Second)}}},
		{id: "job-3", title: "Prune events older than 90 days", status: jobWaiting, started: t3},
	}, n: 3}
}

// uploadLog is a longer output than fits in a few lines, which a step may well have.
const uploadLog = `uploading 12 parts to the archive
part 1/12 done
part 2/12 done
part 3/12 done
part 4/12 done
part 5/12 done
part 6/12 done
part 7/12 done
part 8/12 done
part 9/12 done
part 10/12 done
part 11/12 done
part 12/12 done`

// view is the job as the page shows it at time now.
func (r jobRecord) view(now time.Time) JobRun {
	if r.status != "" {
		return JobRun{ID: r.id, Title: r.title, Status: r.status, Started: r.started, Steps: r.steps}
	}
	elapsed, finished, failed := now.Sub(r.started), 0, false
	steps := make([]JobStep, len(r.parts))
	for i, p := range r.parts {
		steps[i] = JobStep{Name: p.name, Outcome: jobRunning}
		if elapsed >= p.took {
			steps[i].Outcome, steps[i].Took, steps[i].At = "ok", fmt.Sprintf("%ds", int(p.took.Seconds())), r.started.Add(p.took)
			if p.fail {
				steps[i].Outcome, failed = "failed", true
			}
			finished++
		}
	}
	status := jobRunning
	if finished == len(r.parts) {
		status = jobDone
		if failed {
			status = jobFailed
		}
	}
	return JobRun{ID: r.id, Title: r.title, Status: status, Started: r.started, Steps: steps}
}

// Runs is every job, oldest first.
func (b *jobBoard) Runs() []JobRun {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	out := make([]JobRun, len(b.runs))
	for i, r := range b.runs {
		out[i] = r.view(now)
	}
	return out
}

// Start adds a check of the three sites, which takes about as long as it takes to watch it.
func (b *jobBoard) Start() JobRun {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.n++
	r := jobRecord{
		id: fmt.Sprintf("job-%d", b.n), title: fmt.Sprintf("Firmware check, run %d", b.n), started: time.Now(),
		parts: []jobPart{{"Berlin", 3 * time.Second, false}, {"Oslo", 5 * time.Second, false}, {"Lyon", 7 * time.Second, false}},
	}
	b.runs = append(b.runs, r)
	return r.view(time.Now())
}

// Decide answers a job that is waiting: it is done, with what it did, or it is denied. A job that is not waiting is left as it is, and said so.
func (b *jobBoard) Decide(id string, approve bool) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := range b.runs {
		if b.runs[i].id != id {
			continue
		}
		if b.runs[i].status != jobWaiting {
			return errors.New("it is not waiting for anyone")
		}
		if approve {
			b.runs[i].status, b.runs[i].steps = jobDone, []JobStep{{"Delete events", "ok", "6s", "deleted 18204 events", time.Now()}}
		} else {
			b.runs[i].status = jobDenied
		}
		return nil
	}
	return errors.New("there is no such job")
}

var (
	JobTitle  = webui.String[JobRun]{Label: "Job", Load: func(j JobRun) string { return j.Title }}
	JobStatus = webui.Select[JobRun, string]{
		Label: "Status",
		Load:  func(j JobRun) []string { return []string{j.Status} },
		Options: []webui.Option[string]{
			{Value: jobRunning, Label: "Running"}, {Value: jobWaiting, Label: "Waiting for approval", Tone: webui.ToneWarning},
			{Value: jobDone, Label: "Done", Tone: webui.ToneOK}, {Value: jobFailed, Label: "Failed", Tone: webui.ToneCritical}, {Value: jobDenied, Label: "Denied"},
		},
	}
	// Moments are shown as a time of day, in UTC, as the moment's own title says.
	JobStarted  = webui.Time[JobRun]{Label: "Started", Load: func(j JobRun) time.Time { return j.Started }, Format: clock}
	StepEnded   = webui.Time[JobStep]{Label: "Ended", Load: func(s JobStep) time.Time { return s.At }, Format: clock}
	StepOutput  = webui.Code[JobStep]{Label: "Output", Load: func(s JobStep) string { return s.Output }}
	StepName    = webui.String[JobStep]{Label: "Step", Load: func(s JobStep) string { return s.Name }}
	StepTook    = webui.String[JobStep]{Label: "Took", Load: func(s JobStep) string { return s.Took }}
	StepOutcome = webui.Select[JobStep, string]{
		Label: "Outcome",
		Load:  func(s JobStep) []string { return []string{s.Outcome} },
		Options: []webui.Option[string]{
			{Value: jobRunning, Label: "Running"}, {Value: "ok", Label: "OK", Tone: webui.ToneOK}, {Value: "failed", Label: "Failed", Tone: webui.ToneCritical},
		},
	}
)

func clock(t time.Time) string { return t.Format("15:04:05") }

// jobDecision is the button that answers a job that is waiting: it is there for an editor, and only for a job that is waiting, which is a Guard that says no with a plain error, so that
// the button is left out of every other job.
func jobDecision(label string, role webui.Role, approve bool) webui.Action[JobRun] {
	return webui.Action[JobRun]{
		Label: label, Role: role,
		Guard: func(ctx context.Context, j JobRun) error {
			if err := canEdit(ctx, j); err != nil {
				return err
			}
			if j.Status != jobWaiting {
				return errors.New("not waiting")
			}
			return nil
		},
		Run: func(_ context.Context, j JobRun) (webui.Outcome, error) {
			if err := jobs.Decide(j.ID, approve); err != nil {
				return webui.Warning(err.Error()), nil
			}
			return webui.Success(label + "d " + j.Title), nil
		},
	}
}

// JobLog is the page of the job log. Its job is to run a check, which starts a job that goes on in the background and which the panel follows.
var JobLog = webui.Page[webui.None]{
	Path: "/jobs",
	View: webui.Feed[JobRun, JobStep]{
		Title:       "Job log",
		Description: "A Feed: the jobs in the order they were started, each with its status, the steps it took, and the buttons that act on it. While a job goes on the panel asks for itself again, and Pause stops that.",
		HeadActions: []webui.ToolbarItem{webui.Action[webui.None]{
			Label: "Run a check", Role: webui.RolePrimary, Guard: canEdit[webui.None],
			Run: func(context.Context, webui.None) (webui.Outcome, error) {
				j := jobs.Start()
				return webui.Success("Started " + j.Title), nil
			},
		}},
		Loader: webui.RowsLoader[JobRun]{Load: func(context.Context) ([]JobRun, webui.Loaded) {
			runs := jobs.Runs()
			slices.Reverse(runs) // a Feed's Loader gives the latest first, and the log, which grows at its foot, is drawn the other way round
			for _, r := range runs {
				if r.Status == jobRunning {
					return runs, webui.Ready().RefreshAfter(2 * time.Second) // not final: asked for again until none is running
				}
			}
			return runs, webui.Ready()
		}},
		Headline:     JobTitle,
		Badge:        JobStatus,
		Time:         JobStarted,
		Key:          func(j JobRun) string { return j.ID },
		Steps:        func(j JobRun) []JobStep { return j.Steps },
		StepsOpen:    true, // a log is read by its steps, so they are open; the release timeline leaves them behind a disclosure
		StepHeadline: StepName,
		StepBadge:    StepOutcome,
		StepTime:     StepEnded,
		StepMeta:     []webui.Accessor[JobStep]{StepTook},
		StepDetail:   StepOutput,
		Actions:      []webui.Control[JobRun]{jobDecision("Approve", webui.RolePrimary, true), jobDecision("Deny", webui.RoleDestructive, false)},
	},
}
