package main

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

func TestTheJobLogIsAFeedOfJobsWithTheirStepsInTheOrderTheyWereStarted(t *testing.T) {
	h := handler(t)
	p := pageAt(t, h, "/admin/jobs")
	root := panel(t, p, "Job log").Text()
	for _, want := range []string{"Nightly backup", "Snapshot", "41s", "Three site checks at once", "Oslo", "Failed", "Prune events older than 90 days", "Waiting for approval"} {
		assert.Contains(t, root, want)
	}
	body := get(h, "/admin/jobs").Body.String()
	assert.True(t, strings.Index(body, "Nightly backup") < strings.Index(body, "Three site checks") && strings.Index(body, "Three site checks") < strings.Index(body, "Prune events"))
	// A step's output is behind a disclosure, headed by its label, for the steps that printed something; and every job says when it began.
	assert.Contains(t, body, "<summary>Output</summary>")
	assert.Contains(t, body, "12 volumes, 41 GB")
	assert.True(t, strings.Count(body, `class="item-when"`) >= 3)
	assert.False(t, shown(p, "Firmware check")) // nothing has been run yet, and nothing is going on, so the panel is final
	assert.False(t, strings.Contains(body, "data-refresh-after"))
}

func TestAnEditorDecidesAJobThatIsWaitingAndNoOneElseIsOfferedTheButtons(t *testing.T) {
	h := handler(t)
	p := pageAt(t, h, "/admin/jobs")
	posts := map[string]string{}
	for _, b := range p.ByAttr("name", "_act") {
		posts[b.Name()] = b.Attr("value")
	}
	assert.Equal(t, posts["Approve Prune events older than 90 days"], "row:0:job-3") // only the job that waits has them
	assert.Equal(t, posts["Deny Prune events older than 90 days"], "row:1:job-3")
	assert.Equal(t, len(p.ByRoleContaining("button", "Approve")), 1)

	rec := post(h, "/admin/jobs", url.Values{"_view": {"p"}, "_act": {"row:0:job-3"}})
	assert.Equal(t, rec.Code, http.StatusSeeOther)
	after := pageAt(t, h, "/admin/jobs")
	assert.True(t, shown(after, "Delete events"))
	assert.Equal(t, len(after.ByRoleContaining("button", "Approve")), 0) // it is done, so it has nothing to decide

	// A viewer is offered none of it, and cannot do it by hand.
	viewer := handlerAs(t, Viewer)
	assert.Equal(t, len(pageAt(t, viewer, "/admin/jobs").ByRoleContaining("button", "Approve")), 0)
	assert.Equal(t, len(pageAt(t, viewer, "/admin/jobs").ByRoleContaining("button", "Run a check")), 0)
}

func TestARunningJobMakesThePanelAskForItselfAgain(t *testing.T) {
	h := handler(t)
	assert.Equal(t, post(h, "/admin/jobs", url.Values{"_view": {"p"}, "_act": {"head:0"}}).Code, http.StatusSeeOther)
	p := pageAt(t, h, "/admin/jobs")
	assert.True(t, shown(p, "Firmware check, run 4"))
	assert.True(t, shown(p, "Berlin"))
	assert.Equal(t, page.One(t, "the panel", p.Views()).Attr("data-refresh-after"), "2")
}
