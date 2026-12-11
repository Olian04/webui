package runtime

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render"
)

// root serves the prefix itself when no page claims "/". The visitor who types the address
// is sent to the page the brand leads to, see [Program.start]. With none, a page says so, or
// that the app declares no pages at all.
func (p *Program) root(w http.ResponseWriter, r *http.Request) {
	if href := p.start(r.Context(), p.hiddenNav(r.Context())); href != "" {
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, href, http.StatusFound)
		return
	}
	if len(p.App.Pages) > 0 {
		p.write(w, r, http.StatusOK, render.Doc{Content: render.NoStart()})
		return
	}
	p.write(w, r, http.StatusOK, render.Doc{Content: render.NoPages()})
}

// start is the address the brand leads to, and where the root goes: the page at "/" if the
// visitor may open it, else the first sidebar entry they may open, else the first page
// declared whose path has no arguments and whose guard lets them in. hide is the entries they
// may not open. It is "" when there is nowhere to go, and the brand is then not a link.
func (p *Program) start(ctx context.Context, hide map[string]bool) string {
	if page := p.App.ByPath["/"]; page != nil {
		if href := p.render.Href("/"); page.Guard == nil || p.mayOpen(ctx, href) {
			return href
		}
	}
	if href := p.render.FirstEntry(hide); href != "" {
		return href
	}
	for _, page := range p.App.Pages {
		if len(args.Placeholders(page.PathTemplate)) > 0 {
			continue // it has no address until its arguments are filled in
		}
		if href := p.Prefix + args.Href(page.PathTemplate, nil, nil); p.mayOpen(ctx, href) {
			return href
		}
	}
	return ""
}

// notFound is the 404 inside the shell, so the way back is on screen.
func (p *Program) notFound(w http.ResponseWriter, r *http.Request) {
	if _, pattern := p.gate.Handler(r); pattern != "" {
		allow := p.allow[pattern]
		w.Header().Set("Allow", allow)
		open := ""
		if slices.Contains(strings.Split(strings.ReplaceAll(allow, " ", ""), ","), http.MethodGet) {
			open = r.URL.RequestURI()
		}
		p.write(w, r, http.StatusMethodNotAllowed, render.Doc{
			Title: "Not allowed", Crumbs: []render.Crumb{p.render.Home(), {Label: "Not allowed"}}, Content: render.MethodNotAllowed(allow, open),
		})
		return
	}
	p.missing(w, r)
}

// missing is the 404 in the shell, for an address that is nothing of the app's.
func (p *Program) missing(w http.ResponseWriter, r *http.Request) {
	p.write(w, r, http.StatusNotFound, render.Doc{
		Title:   "Not found",
		Crumbs:  []render.Crumb{p.render.Home(), {Label: "Not found"}},
		Content: render.NotFound(),
	})
}

// write renders doc as a full page. Fields every page shares are filled here.
func (p *Program) write(w http.ResponseWriter, r *http.Request, status int, doc render.Doc) {
	p.writeWith(w, r, status, doc, nil)
}

// writeWith is write for a page that has asked for its sidebar's inputs already, beside its panels.
func (p *Program) writeWith(w http.ResponseWriter, r *http.Request, status int, doc render.Doc, shell *shellInputs) {
	doc = p.finish(w, r, doc, shell)
	if err := writeHTML(r.Context(), w, status, p.render.Document(doc)); err != nil {
		p.log.ErrorContext(r.Context(), "webui: render failed", "path", r.URL.Path, "err", err)
		plainFailure(w, r)
	}
}

// finish makes a document ready to be drawn: it waits for the sidebar's inputs (asking for them if the page has not),
// takes the toast that waits for this visitor out of its cookie, and sets the headers that go before any of the body.
func (p *Program) finish(w http.ResponseWriter, r *http.Request, doc render.Doc, shell *shellInputs) render.Doc {
	if doc.Crumbs == nil {
		home := p.render.Home()
		home.Href = ""
		doc.Crumbs = []render.Crumb{home}
	}
	doc.Method, doc.URL = r.Method, r.URL.RequestURI()
	if shell == nil {
		shell = p.startShell(r.Context(), doc.Here, doc.Active)
	}
	shell.wait()
	doc.HideNav, doc.Home, doc.NavLinks = shell.hide, shell.home, shell.links
	if len(doc.Crumbs) > 0 && doc.Crumbs[0].Href != "" {
		// The brand crumb leads where the sidebar's brand does, and is plain text when that is nowhere.
		doc.Crumbs = slices.Clone(doc.Crumbs)
		doc.Crumbs[0].Href = doc.Home
	}
	doc.Toasts = append(p.takeFlash(w, r).toasts, doc.Toasts...)
	w.Header().Set("Cache-Control", "no-store")
	doc.Built, doc.BuildTime = timing(w, r)
	return doc
}

// plainFailure answers a request whose page could not be drawn at all, which is when no shell can be: with the smallest page of HTML that says so and leads
// on to the same address, and not a line of plain text that leads nowhere.
func plainFailure(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = fmt.Fprintf(w, `<!doctype html><html lang="en"><meta charset="utf-8"><title>Something went wrong</title><main><h1>Something went wrong</h1><p><a href="%s">Try again</a>.</p></main></html>`,
		html.EscapeString(r.URL.RequestURI()))
}

// FailureHandler serves the compile problems at every address and for every
// method: the app did not compile, so there is nothing else to serve.
func FailureHandler(problems []render.Problem) http.Handler {
	return securedFor(csp, ir.Discard(), nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if err := writeHTML(r.Context(), w, http.StatusInternalServerError, render.CompileFailure(problems)); err != nil {
			plainFailure(w, r)
		}
	}))
}

// hiddenNav is the navigation entries this visitor may not open: the pages with a
// Guard that refuses them, asked with no arguments, as a visitor who opened the
// page bare would be. A page without a Guard costs nothing. An entry that cannot
// be decided with no arguments is hidden too, since it could not be opened bare
// either. A Guard that panics is one that cannot decide: its entry is hidden and the cause is
// logged with the page, since this runs for every full page, the server-error page among them,
// and must not be what takes it down. The sidebar leaves these out, and the search, which reads
// the sidebar, with it; the page itself still answers 403 to anyone who types the address.
func (p *Program) hiddenNav(ctx context.Context) map[string]bool {
	var withGuard []*ir.Page
	for _, path := range p.render.NavPaths() {
		if page := p.App.ByPath[path]; page != nil && page.Guard != nil {
			withGuard = append(withGuard, page)
		}
	}
	if len(withGuard) == 0 {
		return nil
	}
	// Each is the Guard of another page, which may read a store, so they are asked at the same time, a few at once, and the sidebar waits for the slowest and not for the sum. A page whose
	// Guard has been asked in this request already (the one being drawn, or one that a link leads to) is not asked again: see verdict.go.
	refused := make([]error, len(withGuard))
	if len(withGuard) == 1 {
		refused[0] = p.bareVerdict(ctx, withGuard[0]) // nothing to wait beside
	} else {
		var wg sync.WaitGroup
		slots := make(chan struct{}, maxNavGuards)
		for i, page := range withGuard {
			wg.Go(func() {
				slots <- struct{}{}
				defer func() { <-slots }()
				refused[i] = p.bareVerdict(ctx, page)
			})
		}
		wg.Wait()
	}

	var hide map[string]bool
	for i, page := range withGuard {
		err := refused[i]
		if err == nil {
			continue
		}
		if ctx.Err() != nil {
			return nil // the visitor went away: nothing to draw for
		}
		if pe := (*panicError)(nil); errors.As(err, &pe) {
			p.log.ErrorContext(ctx, "webui: a page's Guard panicked, so its sidebar entry is hidden", "page", page.PathTemplate, "err", err)
		}
		if hide == nil {
			hide = map[string]bool{}
		}
		hide[page.PathTemplate] = true
	}
	return hide
}

// maxNavGuards bounds how many of the sidebar's Guards run at once: an app with fifty pages and a Guard that takes a connection from a pool does not ask for fifty.
const maxNavGuards = 8

// bareVerdict is what the Guard of page says of the address with no arguments, which is how the sidebar asks. An address that does not decode bare is not one that could
// be opened bare.
func (p *Program) bareVerdict(ctx context.Context, page *ir.Page) error {
	raw := map[string]string{}
	args, err := page.Decode(raw)
	if err != nil {
		return err //nolint:wrapcheck // the page's own decoder
	}
	_, err = guarded("Guard", func() (struct{}, error) {
		return struct{}{}, askVerdict(ctx, page, raw, func() error { return page.Guard(p.reqCtx(ctx, args, raw), args) })
	})
	return err
}

const (
	// maxNavEntries bounds the entries of one page that lists several, so a source of thousands
	// does not make a sidebar of them, nor the page that has them slow to draw.
	maxNavEntries = 50

	// navEntriesTimeout bounds the loading of a page's entries. It is on the way of every full page.
	navEntriesTimeout = 2 * time.Second
)

// navLinks loads the entries of every page that lists several in the navigation, for the visitor
// this response is for. They are asked for each time a full page is drawn, a page at a time and
// each within a deadline; one that fails, panics or is too slow is left out, and the page is
// drawn as if it had none, since a sidebar must not be what takes a page down. An entry the page's
// Guard would refuse, with the entry's own arguments, is left out, and the first maxNavEntries
// are kept.
func (p *Program) navLinks(ctx context.Context, here render.Here, active string) map[string][]render.NavLink {
	var out map[string][]render.NavLink
	for _, page := range p.App.Pages {
		if page.NavEntries == nil {
			continue
		}
		links := p.pageNavLinks(ctx, page, here, active)
		if len(links) == 0 {
			continue
		}
		if out == nil {
			out = map[string][]render.NavLink{}
		}
		out[page.PathTemplate] = links
	}
	return out
}

func (p *Program) pageNavLinks(ctx context.Context, page *ir.Page, here render.Here, active string) []render.NavLink {
	ctx, cancel := context.WithTimeout(ctx, navEntriesTimeout)
	defer cancel()
	raw := map[string]string{}
	zero, err := page.Decode(raw)
	if err != nil {
		return nil
	}
	done := p.m.NavEntries(ctx, page.PathTemplate)
	entries, err := guarded("NavEntries", func() ([]ir.NavEntry, error) { return page.NavEntries(p.reqCtx(ctx, zero, raw)) })
	if err != nil {
		done(partFailure(ctx, err))
		if ctx.Err() == nil || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			p.log.ErrorContext(ctx, "webui: a page's navigation entries failed, so it has none", "page", page.PathTemplate, "err", err)
		}
		return nil
	}
	done(nil)
	if len(entries) > maxNavEntries {
		p.log.WarnContext(ctx, "webui: a page has more navigation entries than are shown", "page", page.PathTemplate, "entries", len(entries), "shown", maxNavEntries)
		entries = entries[:maxNavEntries]
	}

	var links []render.NavLink
	best := -1
	for _, e := range entries {
		if e.Label == "" {
			continue
		}
		path, query, err := page.Encode(e.Args)
		if err != nil {
			p.log.ErrorContext(ctx, "webui: a sidebar entry is dropped: its address cannot be built", "page", page.PathTemplate, "label", e.Label, "err", err)
			continue
		}
		// The Guard of the address the entry leads to, which a link or the page itself may have asked already in this request: see verdict.go.
		if page.Guard != nil && askVerdict(ctx, page, rawOf(path, query), func() error { return page.Guard(p.reqCtx(ctx, e.Args, raw), e.Args) }) != nil {
			continue // the visitor could not open it
		}
		link := render.NavLink{Label: e.Label, Href: p.Prefix + args.Href(page.PathTemplate, path, query)}
		if score := entryScore(page, here, active, path, query); score >= 0 {
			// The entries that fit the address best are the one on screen, so a general entry is not
			// lit beside a more particular one that is.
			if score > best {
				best = score
				for i := range links {
					links[i].Active = false
				}
			}
			link.Active = score == best
		}
		links = append(links, link)
	}
	return links
}

// entryScore is how well an entry of page fits the address on screen, or -1 when it does not: its
// page is the one lit (the page itself, or the one that borrows its place), and every argument it
// has, in the path and in the query, is the one in the address. An argument the address does not
// have is not the entry's, so on a page that borrows the place an entry with query arguments that
// the page does not carry is not lit, and the general one is. Table and tab state in the address is
// not an argument and does not count against it. More arguments that agree is a better fit.
func entryScore(page *ir.Page, here render.Here, active string, path, query map[string]string) int {
	if active != page.PathTemplate {
		return -1
	}
	score := 0
	for name, value := range path {
		if here.Path[name] != value {
			return -1
		}
		score++
	}
	for name, value := range query {
		if here.Query[name] != value {
			return -1
		}
		score++
	}
	return score
}

// writeHTML renders comp into a buffer first, so a template failure can still produce a clean 500 instead of
// a half-written page, then writes it with the given status.
func writeHTML(ctx context.Context, w http.ResponseWriter, status int, comp templ.Component) error {
	var buf bytes.Buffer
	if err := comp.Render(ctx, &buf); err != nil {
		return fmt.Errorf("render: %w", err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := w.Write(buf.Bytes())
	return err
}
