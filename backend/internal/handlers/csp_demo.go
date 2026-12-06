package handlers

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/ksindhwani/xss/backend/internal/middleware"
	"github.com/ksindhwani/xss/backend/internal/vulnlab"
)

type CSPDemoHandler struct {
	Flags *vulnlab.Store
}

// Page serves a minimal HTML page carrying a legitimate <script nonce="...">
// tag, so you can see the CSP header and the matching nonce work together.
// Attack #17's payload is injected separately, via a <script src="..."> that
// points at JSONP below -- the legacy-jquery csp-bypass.html page builds
// that injection.
func (h *CSPDemoHandler) Page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	nonce := middleware.Nonce(r)
	// `comment` stands in for a stored review/comment rendered on a trusted
	// page -- inserted RAW, on purpose, so this page's only line of defence
	// against it is the CSP header this same response carries.
	comment := r.URL.Query().Get("comment")
	fmt.Fprintf(w, `<!doctype html>
<html><body>
<div id="trusted-output">(trusted script hasn't run yet)</div>
<div id="comment-area">%s</div>
<script nonce="%s">
document.getElementById('trusted-output').textContent = 'Trusted inline script ran fine.';
</script>
</body></html>`, comment, nonce)
}

var safeIdentifier = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

// JSONP is a stand-in for the kind of old, half-forgotten endpoint that
// exists on almost every real API: it wraps a response in a caller-supplied
// function name. attack #17 uses it as a "script gadget": because the
// VULNERABLE CSP policy whitelists this whole origin for script-src, a
// <script src="/api/csp-demo/jsonp?callback=...."> tag is allowed to load
// and run -- and if `callback` isn't validated, it isn't limited to being a
// function NAME at all.
func (h *CSPDemoHandler) JSONP(w http.ResponseWriter, r *http.Request) {
	callback := r.URL.Query().Get("callback")
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")

	if h.Flags.Enabled(vulnlab.CSPBypass) {
		// VULNERABLE: callback is trusted verbatim. It doesn't need to be a
		// function name -- it can be an entire JavaScript statement.
		fmt.Fprintf(w, "%s({\"ok\":true});", callback)
		return
	}

	// TODO(you): this is the fixed path. It's already validating that
	// `callback` is a plain JS identifier -- nothing else to change here.
	// (The CSP header itself is fixed in middleware/security_headers.go.)
	if !safeIdentifier.MatchString(callback) {
		http.Error(w, "invalid callback name", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "%s({\"ok\":true});", callback)
}
