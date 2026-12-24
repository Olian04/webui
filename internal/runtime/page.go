package runtime

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/a-h/templ"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render"
)

// pagePattern is the mux pattern for a page template under the prefix.
func (p *Program) pagePattern(template string) string {
	if template == "/" {
		return p.Prefix + "/{$}"
	}
	return p.Prefix + template
}

// pictureOrigins are the origins the page's Document panels, markdown fields of forms and lists of items trust to serve pictures, once
// each, in the order they are first named. They come from the declaration, so they are the
// same for every request and every tab, selected or not.
func pictureOrigins(body ir.Node) []string {
	var out []string
	add := func(origins []string) {
		for _, o := range origins {
			if !slices.Contains(out, o) {
				out = append(out, o)
			}
		}
	}
	for _, m := range ir.Documents(body) {
		add(m.Content.Origins)
	}
	for _, i := range ir.Itemses(body) {
		add(i.TrustedOrigins)
		if i.Body != nil {
			add(i.Body.Origins)
		}
		if i.Steps != nil && i.Steps.Detail != nil {
			add(i.Steps.Detail.Origins)
		}
	}
	ir.Walk(body, func(n ir.Node) {
		if f, ok := n.(*ir.Form); ok {
			for fld := range ir.Flatten(f.Fields) {
				add(fld.Origins)
			}
		}
	})
	return out
}

// addPage registers a page's routes.
func (p *Program) addPage(page *ir.Page) {
	panels := panelsOf(page.Root)
	conditions := conditionsOf(page.Root)
	h := http.HandlerFunc(p.pageHandler(page, panels, tabsOf(page.Root), conditions))
	patterns := []string{p.pagePattern(page.PathTemplate)}
	if page.PathTemplate == "/" && p.Prefix != "" {
		patterns = append(patterns, p.Prefix) // mounted at "/admin" exactly
	}
	posts := actionable(panels)
	policy := policy(p.pageCSP, pictureOrigins(page.Root))
	for _, pattern := range patterns {
		p.handle(p.mux, http.MethodGet, pattern, page.PathTemplate, policy, h)
		p.gate.Handle(pattern, p.gateHandler(page))
		p.allow[pattern] = "GET, HEAD"
		if posts {
			p.handle(p.mux, http.MethodPost, pattern, page.PathTemplate, policy, p.postHandler(page, panels, conditions))
			p.allow[pattern] = "GET, HEAD, POST"
		}
	}
}

// gateHandler answers whether the visitor may open a page at the address it is
// asked about: 204 when they may, 400 when the address does not decode, 403 when
// the page's Guard refuses. It is the front of pageHandler, run alone, so the
// answer is the one a real request would get.
func (p *Program) gateHandler(page *ir.Page) http.HandlerFunc {
	parser := argParser(page)
	return func(w http.ResponseWriter, r *http.Request) {
		_, _, status, _ := p.admit(r, page, parser)
		w.WriteHeader(cmp.Or(status, http.StatusNoContent))
	}
}

// pageHandler is the request pipeline of one page. The order is the contract:
// decode the arguments, run the page Guard, and only then load anything, so an
// unauthorised page is never read.
func (p *Program) pageHandler(page *ir.Page, panels map[string]ir.Node, tabs map[string]*ir.Tabs, conditions map[string][]*ir.When) func(http.ResponseWriter, *http.Request) {
	parser := argParser(page)
	mayStream := streamable(page.Root)
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", ViewHeader)
		if p.render.NeedsPhone(page) {
			w.Header().Add("Vary", "Accept-Language") // the country a number starts at is the visitor's
		}
		req, ok := p.begin(w, r, page, parser)
		if !ok {
			return
		}
		ctx := r.Context()
		if table, format, bad := exportOf(r, panels); bad {
			p.state(w, r, http.StatusBadRequest, page, req.Raw, render.BadRequest(bareAddress(r)))
			return
		} else if table != nil && p.shown(ctx, page, conditions[render.ViewID(table.At)]) {
			p.export(w, r, page, req, table, format) // a table that is hidden by a When is asked for no export, as one that does not declare it is not
			return
		}
		if id := r.Header.Get(ViewHeader); id != "" {
			// A panel, or a Tabs: a request for one of them loads that and nothing else of the page.
			// What is under a When that does not hold is not there: a Tabs or a panel named for it is answered as one that is not.
			if t, ok := tabs[id]; ok && p.shown(ctx, page, conditions[id]) {
				p.panel(w, r, page, req, t)
				return
			}
			var node ir.Node
			if p.shown(ctx, page, conditions[id]) {
				node = panels[id]
			}
			p.panel(w, r, page, req, node)
			return
		}
		path, query := p.address(page, req)
		req.shell = p.startShell(ctx, render.Here{Page: page.PathTemplate, Path: path, Query: query}, p.render.Active(page))
		req.parts = &partSet{}
		p.writeBuilt(w, r, page, req, p.part(ctx, req, page, page.Root), mayStream)
	}
}

// admit reads a request's arguments and runs the page's Guard, which is the front of every request to a
// page and all of asking whether a visitor may open one. It installs the request in r's context, so the
// Guard and everything after it can reach it. When the request must not go on it says why: status is 400
// for an address that does not decode, and for a Guard that refuses 403, or the status of the [ir.Refusal] it
// returns, with its error.
func (p *Program) admit(r *http.Request, page *ir.Page, parser args.ArgParser) (req *Request, raw map[string]string, status int, refusal error) {
	raw, err := parser.Parse(r)
	if err != nil {
		return nil, nil, http.StatusBadRequest, nil
	}
	decoded, err := page.Decode(raw)
	if err != nil {
		return nil, raw, http.StatusBadRequest, nil
	}
	req = &Request{program: p, Args: decoded, Raw: raw, Address: r.URL.RequestURI(), From: p.local(raw[args.FromKey]), Languages: r.Header.Get("Accept-Language"), conditions: &conditionCache{}, verdicts: verdictsOf(r.Context())}
	*r = *r.WithContext(With(r.Context(), req))
	if page.Guard != nil {
		ctx := r.Context()
		// Asked once for this address in the request, whoever asks: the request for the page, the sidebar, a breadcrumb, a link that leads here (see verdict.go).
		if err := req.verdicts.ask(ctx, verdictKey(page, raw), func() error { return page.Guard(ctx, decoded) }); err != nil {
			if ref, ok := errors.AsType[*ir.Refusal](err); ok {
				return req, raw, ref.Status, err // its own: not found, not signed in, or not permitted
			}
			return req, raw, http.StatusForbidden, err
		}
	}
	return req, raw, 0, nil
}

// begin decodes the request and runs the page Guard. It writes the response
// and returns false when the request must not go on.
func (p *Program) begin(w http.ResponseWriter, r *http.Request, page *ir.Page, parser args.ArgParser) (*Request, bool) {
	req, raw, status, refusal := p.admit(r, page, parser)
	switch {
	case status != 0 && r.Method == http.MethodPost:
		// A POST is answered with a redirect, to the page, which answers the same request with the 400 or the 403. A POST that script made, for a
		// panel, is answered with the refusal itself, as a fragment, since a redirect would give it the whole of the page.
		if r.Context().Err() == nil {
			if wantsFragment(r) {
				text, next := "That request was not understood.", ""
				var ref *ir.Refusal
				switch {
				case errors.As(refusal, &ref):
					text, next = ref.Message, ref.Href // what the Guard said, and where it leads on
				case status == http.StatusForbidden && refusal != nil:
					text = refusal.Error()
				}
				p.writeResult(w, r, status, render.ToastError, text, next)
			} else {
				p.again(w, r)
			}
		}
	case status == http.StatusBadRequest:
		p.state(w, r, status, page, raw, render.BadRequest(bareAddress(r)))
	case status != 0 && r.Context().Err() == nil: // a visitor who has gone is answered nothing
		if ref, ok := errors.AsType[*ir.Refusal](refusal); ok {
			p.state(w, r, status, page, raw, render.Refused(ref))
			return req, false
		}
		p.state(w, r, status, page, raw, render.Forbidden(refusal.Error()))
	}
	return req, status == 0
}

// argParser reads the page's arguments, and the view state its tables and tabs
// keep in the address. Any other parameter is ignored, so an address cannot
// smuggle state into a panel the page does not have.
func argParser(page *ir.Page) args.ArgParser {
	var parser args.ArgParser
	var lists []string
	for _, a := range page.Args {
		if a.InPath {
			parser.PathKeys = append(parser.PathKeys, a.Name)
		} else {
			parser.QueryKeys = append(parser.QueryKeys, a.Name)
			if a.List {
				lists = append(lists, a.Name) // a parameter that repeats keeps every value it is given
			}
		}
	}
	view, viewLists := viewKeys(page.Root)
	lists = append(lists, viewLists...)
	parser.QueryKeys = append(parser.QueryKeys, args.FromKey)
	parser.QueryKeys = append(parser.QueryKeys, view...)
	parser.ListKeys = lists
	return parser
}

// pageKeys are the address parameters that a page of a view with a Loader is kept in, and which of them may repeat: its offset, or, for a cursor source, its cursor, the row it starts at and
// the way back. A table and a list of cards keep their page in the same ones.
func pageKeys(id string, cursor bool) (keys, lists []string) {
	if cursor {
		return []string{args.ViewKey(id, "after"), args.RowKey(id), args.BackKey(id)}, []string{args.BackKey(id)}
	}
	return []string{args.ViewKey(id, "offset")}, nil
}

// viewKeys lists the address parameters the view's panels keep state in, and
// which of them may repeat: a multi-select filter is one parameter per chosen
// option. They are the tables that page or sort, and every Tabs.
func viewKeys(n ir.Node) (keys, lists []string) {
	ir.Walk(n, func(node ir.Node) {
		switch node := node.(type) {
		case *ir.Tabs:
			keys = append(keys, args.ViewKey(node.ID, "tab"))
		case *ir.Items:
			k, l := queryKeys(node.ID, node.Cursor, node.Queryable())
			keys, lists = append(keys, k...), append(lists, l...)
			if node.Sequence {
				keys = append(keys, args.ViewKey(node.ID, "pages")) // how many pages of a feed are shown
			}
		case *ir.Calendar:
			keys = append(keys, args.ViewKey(node.ID, "month"))
		case *ir.Table:
			k, l := queryKeys(node.ID, node.Cursor, node.Columns)
			keys, lists = append(keys, k...), append(lists, l...)
		}
	})
	return keys, lists
}

// queryKeys are the address parameters that a table or a panel of cards named id keeps its state in, and which of them may repeat: where it is in its pages, and, for each of the
// fields that it is sorted or filtered by, the sort and the filters.
func queryKeys(id string, cursor bool, fields []ir.Field) (keys, lists []string) {
	keys, lists = pageKeys(id, cursor)
	if slices.ContainsFunc(fields, func(col ir.Field) bool { return col.Key != "" && !col.NoSort }) {
		keys = append(keys, args.ViewKey(id, "sort"), args.ViewKey(id, "desc"))
	}
	if cursor {
		return keys, lists // one sequence: nothing to filter
	}
	for _, col := range fields {
		if col.Key == "" || col.NoFilter {
			continue
		}
		if col.Ranged() {
			lo, hi := args.RangeKeys(id, col.Key)
			keys = append(keys, lo, hi)
			continue
		}
		key := args.FilterKey(id, col.Key)
		keys = append(keys, key)
		if col.Options != nil || col.OpenSet {
			lists = append(lists, key)
		}
	}
	return keys, lists
}

// body loads and builds the page's content. Layouts only arrange; panels are
// built where they load.
func (p *Program) body(ctx context.Context, req *Request, page *ir.Page, n ir.Node) (templ.Component, error) {
	switch n := n.(type) {
	case *ir.Stack:
		kids, err := p.children(ctx, req, page, n.Nodes)
		return render.Stack(kids), err
	case *ir.Columns:
		kids, err := p.children(ctx, req, page, n.Nodes)
		return render.Columns(kids, n.Weights), err
	case *ir.When:
		shown, ok := req.conditionShown(ctx, p, page, n)
		if !ok {
			return render.PanelFailed(""), nil // the condition could not be decided, and a condition that cannot be decided does not hold
		}
		if !shown {
			return templ.NopComponent, nil
		}
		return p.body(ctx, req, page, n.Child)
	case *ir.Tabs:
		return p.tabs(ctx, req, page, n)
	case *ir.Table:
		return p.headed(ctx, req, page, n, refreshing(ctx, func(ctx context.Context) templ.Component { return p.table(ctx, req, page, n) })), nil
	case *ir.Diff:
		return p.headed(ctx, req, page, n, refreshing(ctx, func(ctx context.Context) templ.Component { return p.diff(ctx, req, page, n) })), nil
	case *ir.Document:
		return p.headed(ctx, req, page, n, refreshing(ctx, func(ctx context.Context) templ.Component { return p.document(ctx, req, page, n) })), nil
	case *ir.Items:
		return p.headed(ctx, req, page, n, refreshing(ctx, func(ctx context.Context) templ.Component { return p.items(ctx, req, page, n) })), nil
	case *ir.Calendar:
		return p.headed(ctx, req, page, n, refreshing(ctx, func(ctx context.Context) templ.Component { return p.calendar(ctx, req, page, n) })), nil
	case *ir.Toolbar:
		return refreshing(ctx, func(ctx context.Context) templ.Component { return p.toolbar(ctx, req, page, n) }), nil
	case *ir.FileUpload:
		return p.headed(ctx, req, page, n, refreshing(ctx, func(ctx context.Context) templ.Component { return p.fileUpload(ctx, req, page, n) })), nil
	case *ir.Form:
		var sub *submission
		if req.sub != nil && req.subView == render.ViewID(n.At) {
			sub = req.sub
		}
		return p.headed(ctx, req, page, n, refreshing(ctx, func(ctx context.Context) templ.Component { return p.form(ctx, req, page, n, sub) })), nil
	default:
		return nil, errNodeNotServed
	}
}

// children builds the parts of a layout all at once, and not one after the other: a page is then as slow
// as its slowest part, and not as the sum of them. Each is a [part], drawn by waiting for it. When the page
// keeps every part it starts (req.parts), whoever draws the page waits for them; otherwise they are waited for here,
// before the layout is drawn.
func (p *Program) children(ctx context.Context, req *Request, page *ir.Page, nodes []ir.Node) ([]templ.Component, error) {
	out := make([]templ.Component, len(nodes))
	var mine partSet
	for i, n := range nodes {
		pt := p.part(ctx, req, page, n)
		out[i] = pt
		if req.parts == nil {
			mine.add(pt)
		}
	}
	if req.parts != nil {
		return out, nil
	}
	return out, mine.wait(&req.code)
}

// pageDoc is the shell fields every response for a page shares.
func (p *Program) pageDoc(ctx context.Context, page *ir.Page, req *Request, content templ.Component) render.Doc {
	pathVals, query := p.address(page, req)
	crumbs := p.render.Crumbs(page, pathVals, p.crumbLabels(ctx, page, req, pathVals))
	for i := 1; i < len(crumbs); i++ {
		// A parent that the visitor may not open is its words and no link, as a link to a page that refuses them is left out of a toolbar: it would
		// lead them to a 403 that nothing on the page had told them of.
		if crumbs[i].Href != "" && !p.mayLead(ctx, page, crumbs[i].Href) {
			crumbs = slices.Clone(crumbs)
			crumbs[i].Href = ""
		}
	}
	doc := render.Doc{
		Title:   render.Title(crumbs),
		Crumbs:  crumbs,
		Active:  p.render.Active(page),
		Here:    render.Here{Page: page.PathTemplate, Path: pathVals, Query: query},
		Content: content,
	}
	doc.Phone, doc.File, doc.Upload = p.render.NeedsPhone(page), p.render.NeedsFile(page), p.render.NeedsUpload(page)
	if req != nil {
		doc.Code = req.code
		if req.sub != nil {
			doc.Refused = len(req.sub.errs)
		}
	}
	return doc
}

func (p *Program) writePage(w http.ResponseWriter, r *http.Request, status int, page *ir.Page, req *Request, content templ.Component, toasts ...render.Toast) {
	doc := p.pageDoc(r.Context(), page, req, content)
	doc.Toasts = toasts
	var shell *shellInputs
	if req != nil {
		shell = req.shell
	}
	p.writeWith(w, r, status, doc, shell)
}

// address is the page's path arguments and query as the address has them, which are empty for a request that
// never decoded.
func (p *Program) address(page *ir.Page, req *Request) (path, query map[string]string) {
	if req == nil {
		return map[string]string{}, map[string]string{}
	}
	return req.encode(page)
}

// state answers with a full-page state inside the shell. raw may be nil when
// the arguments never decoded, in which case the breadcrumb falls back to the
// template's own segments.
func (p *Program) state(w http.ResponseWriter, r *http.Request, status int, page *ir.Page, raw map[string]string, content templ.Component) {
	var req *Request
	if raw != nil {
		if decoded, err := page.Decode(raw); err == nil {
			req = &Request{program: p, Args: decoded, Raw: raw}
		}
	}
	p.write(w, r, status, p.pageDoc(r.Context(), page, req, content))
}

// bareAddress is the request's address without its query, to lead on to when an argument in it could not be read: "" when there was no query to drop.
func bareAddress(r *http.Request) string {
	if r.URL.RawQuery == "" {
		return ""
	}
	return r.URL.Path
}

// fail is a load or render failure: the cause is logged and never shown.
func (p *Program) fail(w http.ResponseWriter, r *http.Request, page *ir.Page, req *Request, err error) {
	if r.Context().Err() != nil {
		return
	}
	p.log.ErrorContext(r.Context(), "webui: request failed", "page", page.PathTemplate, "err", err)
	if r.Method == http.MethodPost {
		if wantsFragment(r) {
			p.writeResult(w, r, http.StatusInternalServerError, render.ToastError, "Something went wrong. The cause was logged on the server.", "")
			return
		}
		p.refuse(w, r, "Something went wrong. The cause was logged on the server.") // a POST is answered with a redirect
		return
	}
	p.writePage(w, r, http.StatusInternalServerError, page, req, render.ServerError(r.URL.RequestURI()))
}

// crumbTimeout bounds the Crumb funcs of one page, all of them together: they are on the way of every full page.
const crumbTimeout = 2 * time.Second

// crumbLabels asks the pages that are crumbs of this one, and have a Crumb, what theirs say: the page itself
// with the arguments it was opened with, a parent with the arguments the path gives it. A Crumb that fails, panics,
// is too slow or says nothing leaves the segment's own words, since a breadcrumb must not be what takes a page
// down. A parent whose Guard would refuse the visitor says nothing either: what a Crumb knows is not for them.
// It is nil when no page of the app has a Crumb.
func (p *Program) crumbLabels(ctx context.Context, page *ir.Page, req *Request, path map[string]string) func(prefix string) string {
	if !p.hasCrumbs {
		return nil
	}
	deadline := time.Now().Add(crumbTimeout)
	return func(prefix string) string {
		target := p.App.ByPath[prefix]
		if target == nil || target.Crumb == nil {
			return ""
		}
		var (
			a   any
			raw = path
		)
		if target == page && req != nil {
			a, raw = req.Args, req.Raw
		} else {
			decoded, err := target.Decode(path)
			if err != nil {
				return ""
			}
			a = decoded
		}
		ctx, cancel := context.WithDeadline(ctx, deadline)
		defer cancel()
		rc := p.reqCtx(ctx, a, raw)
		if target.Guard != nil && askVerdict(ctx, target, raw, func() error { return target.Guard(rc, a) }) != nil {
			return ""
		}
		label, err := guarded("Crumb", func() (string, error) { return target.Crumb(rc, a), nil })
		if err != nil {
			p.log.ErrorContext(ctx, "webui: a page's Crumb failed, so its crumb says what its path does", "page", target.PathTemplate, "err", err)
		}
		return label
	}
}

// errNodeNotServed is a node of a kind that a page has no way to serve on its own.
var errNodeNotServed = errors.New("runtime: node kind not served")
