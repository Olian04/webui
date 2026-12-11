// Package prom is what an app counts and times, as Prometheus metrics, and nothing else: no Go runtime or process metrics, which the host application has its own
// for. It is a [observe.Observer], and is given to an app in its App.Observers:
//
//	reg := prometheus.NewRegistry()
//	observer, err := prom.New(reg)
//	if err != nil {
//		log.Fatal(err)
//	}
//	handler := webui.App{Observers: []observe.Observer{observer}, Pages: pages}.MustCompile("/admin")
//	http.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
//
// It only collects. It serves nothing: the application registers the metrics with its own registry and serves them beside the rest of its own, so what is exposed, where,
// and to whom stay its decisions. It is its own package so that an application that does not count with Prometheus does not link the Prometheus client.
//
// Every label is a low-cardinality value the application declared: the path template of a page ("/device/{id}") and never the address that was asked for, a method,
// a status, and a small fixed set of kinds. The metrics are all named webui_..., and are about what the app does: the requests each page answers and how long they take,
// how long the application's Load functions take and how often they fail, what actions come to, searches, exports, and the sidebar entries of pages that list several.
package prom

import (
	"context"
	"errors"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/Olian04/webui/pkg/observe"
)

// Namespace prefixes every metric.
const Namespace = "webui"

// Observer holds the metrics, and is a [observe.Observer]. The methods are safe for concurrent use.
type Observer struct {
	requests    *prometheus.CounterVec
	duration    *prometheus.HistogramVec
	inFlight    prometheus.Gauge
	loads       *prometheus.HistogramVec
	loadErrors  *prometheus.CounterVec
	actions     *prometheus.CounterVec
	exports     *prometheus.CounterVec
	search      prometheus.Histogram
	searchFails *prometheus.CounterVec
	navFails    *prometheus.CounterVec
}

// New makes the metrics and registers them with reg. A metric that reg already has, the same
// in name, labels and help, is the one that is counted into: an app compiled again, or another
// app given the same registry, adds to the counts that are there, and none of them fails. Wrap
// reg with prometheus.WrapRegistererWith, with a label of its own, to keep apps apart. It fails
// only for a metric that has the name of one of these and is not the same, which is a clash.
func New(reg prometheus.Registerer) (*Observer, error) {
	r := &Observer{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: Namespace, Name: "http_requests_total",
			Help: "Requests the app answered, by the page that answered, the method, and the status.",
		}, []string{"page", "method", "code"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: Namespace, Name: "http_request_duration_seconds",
			Help:    "Time to answer a request, from its arrival to the end of the handler.",
			Buckets: prometheus.DefBuckets,
		}, []string{"page", "method"}),
		inFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: Namespace, Name: "http_requests_in_flight",
			Help: "Requests being answered now.",
		}),
		loads: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: Namespace, Name: "load_duration_seconds",
			Help:    "Time the application's own Load functions took, by the page and the kind of panel.",
			Buckets: prometheus.DefBuckets,
		}, []string{"page", "kind"}),
		loadErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: Namespace, Name: "load_errors_total",
			Help: "Loads that failed, by the page and the kind of panel. The panel says so and the page stays.",
		}, []string{"page", "kind"}),
		actions: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: Namespace, Name: "actions_total",
			Help: "Actions run, by the page and what came of them: success, warning, failure, reject, error (Run returned an error) or denied (a Guard refused).",
		}, []string{"page", "result"}),
		exports: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: Namespace, Name: "exports_total",
			Help: "Table exports, by the page and the format.",
		}, []string{"page", "format"}),
		search: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: Namespace, Name: "search_duration_seconds",
			Help:    "Time to answer a search, across every page that is searched.",
			Buckets: prometheus.DefBuckets,
		}),
		searchFails: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: Namespace, Name: "search_errors_total",
			Help: "Pages whose Search failed or timed out, and were left out of the results.",
		}, []string{"page"}),
		navFails: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: Namespace, Name: "nav_entries_errors_total",
			Help: "Pages whose NavEntries failed or timed out, and were left out of the sidebar.",
		}, []string{"page"}),
	}
	info := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: Namespace, Name: "build_info",
		Help: "The version of the webui library the program was built with, always 1.",
	}, []string{"version"})
	info.WithLabelValues(version()).Set(1)

	a := adopter{reg: reg}
	r.requests, r.duration, r.inFlight = adopt(&a, r.requests), adopt(&a, r.duration), adopt(&a, r.inFlight)
	r.loads, r.loadErrors, r.actions, r.exports = adopt(&a, r.loads), adopt(&a, r.loadErrors), adopt(&a, r.actions), adopt(&a, r.exports)
	r.search, r.searchFails, r.navFails = adopt(&a, r.search), adopt(&a, r.searchFails), adopt(&a, r.navFails)
	adopt(&a, info)
	if a.err != nil {
		return nil, a.err
	}
	return r, nil
}

// adopter registers collectors with a registry and keeps the first error, so that a list of them is not a list of checks.
type adopter struct {
	reg prometheus.Registerer
	err error
}

// adopt registers c, or when the registry already has one the same, says that one is to be used: what it counts is what
// the first app counted too.
func adopt[C prometheus.Collector](a *adopter, c C) C {
	err := a.reg.Register(c)
	if already, ok := errors.AsType[prometheus.AlreadyRegisteredError](err); ok {
		if existing, ok := already.ExistingCollector.(C); ok {
			return existing
		}
	}
	if err != nil && a.err == nil {
		a.err = err
	}
	return c
}

// version is the library's version as the program that uses it was built, or "unknown".
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	for _, dep := range info.Deps {
		if dep.Path == "github.com/Olian04/webui" {
			return dep.Version
		}
	}
	if info.Main.Path == "github.com/Olian04/webui" && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}

// Observe counts what the app did: a request as in flight while it is answered and, when it has been, by the page, the method and the status; an application's Load, by the page
// and the kind of panel, with how long it took and whether it failed; an action by what came of it; a table export; a search; and the pages whose Search or NavEntries failed (a visitor who left is not counted). An event
// of a kind that a later version of the library adds, and that this one does not know, is not counted.
func (r *Observer) Observe(e observe.Event) {
	switch e := e.(type) {
	case observe.RequestStarted:
		r.inFlight.Inc()
	case observe.RequestFinished:
		r.inFlight.Dec()
		r.requests.WithLabelValues(e.Page, e.Method, strconv.Itoa(e.Status)).Inc()
		r.duration.WithLabelValues(e.Page, e.Method).Observe(time.Since(e.Started).Seconds())
	case observe.LoadFinished:
		r.loads.WithLabelValues(e.Page, e.Kind.String()).Observe(time.Since(e.Started).Seconds())
	case observe.LoadFailed:
		kind := e.Kind.String()
		r.loads.WithLabelValues(e.Page, kind).Observe(time.Since(e.Started).Seconds())
		if !errors.Is(e.Err, context.Canceled) { // a visitor who left did not break the Load
			r.loadErrors.WithLabelValues(e.Page, kind).Inc()
		}
	case observe.ActionFinished:
		r.actions.WithLabelValues(e.Page, e.Result.String()).Inc()
	case observe.ActionFailed:
		r.actions.WithLabelValues(e.Page, "error").Inc()
	case observe.ExportFinished:
		r.exports.WithLabelValues(e.Page, e.Format.String()).Inc()
	case observe.SearchFinished:
		r.search.Observe(time.Since(e.Started).Seconds())
	case observe.SearchPageFailed:
		if !errors.Is(e.Err, context.Canceled) {
			r.searchFails.WithLabelValues(e.Page).Inc()
		}
	case observe.NavEntriesFailed:
		if !errors.Is(e.Err, context.Canceled) {
			r.navFails.WithLabelValues(e.Page).Inc()
		}
	}
}
