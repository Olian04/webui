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

// A table of devices whose columns are all of kinds that sort and filter: the Loader decides which of them do.
var (
	loID  = webui.String[Device]{Label: "ID", Load: func(d Device) string { return d.Id }}
	loIP  = webui.String[Device]{Label: "IP", Load: func(d Device) string { return d.Ip }}
	loOcc = webui.Int[Device]{Label: "Occurrences", Load: func(d Device) int { return d.Count }}
)

func columnsOfDevices() []webui.Accessor[Device] {
	return []webui.Accessor[Device]{loID, loIP, loOcc}
}

func loaderApp(source string) (http.Handler, *webui.PagedQuery) {
	var (
		mu   sync.Mutex
		last webui.PagedQuery
	)
	devices := []Device{{Id: "b", Ip: "10.0.0.2", Count: 1}, {Id: "a", Ip: "10.0.0.1", Count: 2}, {Id: "c", Ip: "10.0.0.3", Count: 3}}
	table := webui.Table[Device]{Title: "Devices", Columns: columnsOfDevices()}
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

// A PagedLoader's lists decide: a column it does not list has no sort link and no filter, and what the address asks of it never reaches the source.
func TestAPagedLoaderListsDecideWhatASourceIsAskedToSortAndFilter(t *testing.T) {
	t.Parallel()

	h, last := loaderApp("load")
	p := pageOf(t, h, "/admin/d")
	table := page.One(t, "the table", p.ByRole("table", "Devices"))

	// Sort links: ID and Occurrences. Filters: ID and IP.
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
	assert.DeepEqual(t, table.Headers(), []string{"ID", "IP", "Occurrences"})

	// The address is the visitor's to edit, so a column that is not listed is not a way in.
	serve(h, http.MethodGet, "/admin/d?devices.sort=ip&devices.desc=true")
	assert.False(t, last.SortedBy(loIP))
	assert.Equal(t, last.Descending, false)
	serve(h, http.MethodGet, "/admin/d?devices.sort=occurrences")
	assert.True(t, last.SortedBy(loOcc))
	serve(h, http.MethodGet, "/admin/d?devices.min.occurrences=2&devices.max.occurrences=3")
	assert.DeepEqual(t, loOcc.Filter(*last), webui.Bounds[int]{})
	serve(h, http.MethodGet, "/admin/d?devices.filter.ip=10.0&devices.filter.id=a")
	ip, _ := loIP.Filter(*last)
	id, _ := loID.Filter(*last)
	assert.Equal(t, ip, "10.0")
	assert.Equal(t, id, "a")
}

// A table that holds its rows sorts and filters every column itself: the RowsLoader has no lists to say otherwise.
func TestARowsLoaderSortsAndFiltersEveryColumn(t *testing.T) {
	t.Parallel()

	h, _ := loaderApp("rows")
	table := page.One(t, "the table", pageOf(t, h, "/admin/d").ByRole("table", "Devices"))
	var sorts []string
	for _, l := range table.Links() {
		sorts = append(sorts, l.Name)
	}
	assert.DeepEqual(t, sorts, []string{"ID", "IP", "Occurrences"})
	var filters []string
	for _, b := range table.ByRoleContaining("button", "Filter") {
		filters = append(filters, b.Name())
	}
	assert.DeepEqual(t, filters, []string{"Filter ID", "Filter IP", "Filter Occurrences"})

	rows := func(target string) []string {
		var ids []string
		for _, row := range page.One(t, "the table", pageOf(t, h, target).ByRole("table", "Devices")).Rows() {
			ids = append(ids, row[0])
		}
		return ids
	}
	assert.DeepEqual(t, rows("/admin/d"), []string{"b", "a", "c"})                 // as the source has them
	assert.DeepEqual(t, rows("/admin/d?devices.sort=id"), []string{"a", "b", "c"}) // a column sorts
	assert.DeepEqual(t, rows("/admin/d?devices.sort=ip"), []string{"a", "b", "c"}) // so does every other
	assert.DeepEqual(t, rows("/admin/d?devices.filter.id=a"), []string{"a"})       // a column filters
	assert.DeepEqual(t, rows("/admin/d?devices.min.occurrences=2"), []string{"a", "c"})
}

// A form has no sort and no filter, so a field in it says nothing of them.
func TestAFormFieldHasNoSortOrFilter(t *testing.T) {
	t.Parallel()

	f := okForm()
	f.Fields = []webui.Accessor[Device]{webui.String[Device]{Label: "IP", Load: func(d Device) string { return d.Ip }, Store: func(d *Device, v string) { d.Ip = v }}}
	ip, _ := pageOf(t, formApp(f), "/admin/device/dev1").Field("f0")
	assert.Equal(t, ip.Type, "text")
	assert.Equal(t, ip.Value, "10.0.0.1")
}
