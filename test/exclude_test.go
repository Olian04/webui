package webui_test

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// columnsLeftOut is a table of devices whose columns leave themselves out of what a table does with all of them: the
// ID by nothing, the IP of the sort, the occurrences of the filter, the status of both.
var (
	loID     = webui.String[Device]{Label: "ID", Load: func(d Device) string { return d.Id }}
	loIP     = webui.String[Device]{Label: "IP", NoSort: true, Load: func(d Device) string { return d.Ip }}
	loOcc    = webui.Int[Device]{Label: "Occurrences", NoFilter: true, Load: func(d Device) int { return d.Count }}
	loStatus = webui.Select[Device, string]{
		Label: "Status", NoSort: true, NoFilter: true, Options: []webui.Option[string]{{Value: "up"}, {Value: "down"}},
		Load: func(d Device) []string { return []string{map[bool]string{true: "up", false: "down"}[d.Count%2 == 0]} },
	}
)

func columnsLeftOut() []webui.Accessor[Device] {
	return []webui.Accessor[Device]{loID, loIP, loOcc, loStatus}
}

func leftOutApp(source string) (http.Handler, *webui.PagedQuery) {
	var (
		mu   sync.Mutex
		last webui.PagedQuery
	)
	devices := []Device{{Id: "b", Ip: "10.0.0.2", Count: 1}, {Id: "a", Ip: "10.0.0.1", Count: 2}, {Id: "c", Ip: "10.0.0.3", Count: 3}}
	table := webui.Table[Device]{Title: "Devices", Columns: columnsLeftOut()}
	if source == "rows" {
		table.Loader = webui.RowsLoader[Device]{Load: func(context.Context) ([]Device, webui.Loaded) { return devices, webui.Ready() }}
	} else {
		table.Loader = webui.PagedLoader[Device]{Load: func(_ context.Context, q webui.PagedQuery) (webui.PagedWindow[Device], webui.Loaded) {
			mu.Lock()
			last = q
			mu.Unlock()
			return webui.PagedWindow[Device]{Items: devices, Total: len(devices)}, webui.Ready()
		}, SortBy: []webui.Accessor[Device]{loID, loOcc}, FilterBy: []webui.Accessor[Device]{loID, loIP}}
	}
	return webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/d", View: table}}}.MustCompile("/admin"), &last
}

func TestAColumnThatLeavesItselfOutHasNoSortLinkAndNoFilter(t *testing.T) {
	t.Parallel()

	h, _ := leftOutApp("load")
	p := pageOf(t, h, "/admin/d")
	table := page.One(t, "the table", p.ByRole("table", "Devices"))

	// Sort links: ID and Occurrences. Filters: ID and IP. The status has neither.
	var sorts []string
	for _, l := range table.Links() {
		sorts = append(sorts, l.Name+" "+l.Href)
	}
	assert.DeepEqual(t, sorts, []string{"ID /admin/d?devices.sort=id", "Occurrences /admin/d?devices.sort=occurrences"})

	var filters []string
	for _, b := range table.ByRoleContaining("button", "Filter") {
		filters = append(filters, b.Name())
	}
	assert.DeepEqual(t, filters, []string{"Filter ID", "Filter IP"})
	var asked []string
	for _, f := range p.Fields() {
		if f.Type != "hidden" {
			asked = append(asked, f.Name)
		}
	}
	assert.DeepEqual(t, asked, []string{"devices.filter.id", "devices.filter.ip"})

	// Its header is only its name.
	assert.DeepEqual(t, table.Headers(), []string{"ID", "IP", "Occurrences", "Status"})
}

// The address is the visitor's to edit, so a column that is left out is not a way in: what it asks for never reaches
// the source.
func TestAnAddressCannotAskForWhatAColumnLeftOut(t *testing.T) {
	t.Parallel()

	h, last := leftOutApp("load")

	serve(h, http.MethodGet, "/admin/d?devices.sort=ip&devices.desc=true")
	assert.False(t, last.SortedBy(loIP))
	assert.Equal(t, last.Descending, false)
	serve(h, http.MethodGet, "/admin/d?devices.sort=status")
	assert.False(t, last.SortedBy(loStatus))
	serve(h, http.MethodGet, "/admin/d?devices.sort=occurrences")
	assert.True(t, last.SortedBy(loOcc))

	serve(h, http.MethodGet, "/admin/d?devices.min.occurrences=2&devices.max.occurrences=3&devices.filter.status=up")
	assert.DeepEqual(t, loOcc.Filter(*last), webui.Bounds[int]{})
	assert.Equal(t, len(loStatus.Filter(*last)), 0)
	serve(h, http.MethodGet, "/admin/d?devices.filter.ip=10.0&devices.filter.id=a")
	ip, _ := loIP.Filter(*last)
	id, _ := loID.Filter(*last)
	assert.Equal(t, ip, "10.0")
	assert.Equal(t, id, "a")
}

// A table that holds its rows sorts and filters them itself, and does not for a column that left itself out.
func TestATableThatHoldsItsRowsLeavesOutWhatAColumnLeftOut(t *testing.T) {
	t.Parallel()

	h, _ := leftOutApp("rows")
	rows := func(target string) []string {
		var ids []string
		for _, row := range page.One(t, "the table", pageOf(t, h, target).ByRole("table", "Devices")).Rows() {
			ids = append(ids, row[0])
		}
		return ids
	}

	assert.DeepEqual(t, rows("/admin/d"), []string{"b", "a", "c"})                          // as the source has them
	assert.DeepEqual(t, rows("/admin/d?devices.sort=id"), []string{"a", "b", "c"})          // a column that sorts
	assert.DeepEqual(t, rows("/admin/d?devices.sort=ip"), []string{"b", "a", "c"})          // one that left the sort out: the source's order
	assert.DeepEqual(t, rows("/admin/d?devices.filter.id=a"), []string{"a"})                // a column that filters
	assert.DeepEqual(t, rows("/admin/d?devices.filter.status=up"), []string{"b", "a", "c"}) // one that left the filter out: every row
	assert.DeepEqual(t, rows("/admin/d?devices.min.occurrences=2"), []string{"b", "a", "c"})
}

// In a form there is no sort and no filter to leave out, so the fields say nothing.
func TestLeavingAColumnOutHasNoEffectInAForm(t *testing.T) {
	t.Parallel()

	f := okForm()
	f.Fields = []webui.Accessor[Device]{webui.String[Device]{Label: "IP", NoSort: true, NoFilter: true, Load: func(d Device) string { return d.Ip }, Store: func(d *Device, v string) { d.Ip = v }}}
	ip, _ := pageOf(t, formApp(f), "/admin/device/dev1").Field("f0")
	assert.Equal(t, ip.Type, "text")
	assert.Equal(t, ip.Value, "10.0.0.1")
}
