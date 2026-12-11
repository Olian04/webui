package runtime

import (
	"net/http"

	"github.com/Olian04/webui/internal/render"
)

// wantsFragment is whether a request is a POST that script made, which names the panel that it is for, as a request for that panel's HTML does (see ViewHeader). It is
// answered with the HTML of what happened, a fragment that script puts in the page, and not with a flash and a redirect, which a page that is navigated to shows: the
// server answers script with HTML, never with data that script has to read (see docs/AGENTS.md).
func wantsFragment(r *http.Request) bool {
	return r.Method == http.MethodPost && r.Header.Get(ViewHeader) != ""
}

// writeResult answers a script-made POST with the result as a list item: the tone and the text of what the toast would have said, and, when the outcome goes somewhere
// else, a link to it, which is the next action that the response offers. The status says how it went, as HTTP does: 200 for what was accepted, 422 for what was
// understood and refused, 403 for what the visitor may not do, and 500 for what failed, so that a script that sends a request need read no more than the status to
// know whether to go on.
func (p *Program) writeResult(w http.ResponseWriter, r *http.Request, status int, tone render.ToastTone, text, next string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := render.Result(tone, text, next).Render(r.Context(), w); err != nil {
		p.log.ErrorContext(r.Context(), "webui: a result could not be written", "path", r.URL.Path, "err", err)
	}
}
