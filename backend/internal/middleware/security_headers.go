package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/ksindhwani/xss/backend/internal/vulnlab"
)

type cspCtxKey string

const nonceKey cspCtxKey = "cspNonce"

func newNonce() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Nonce returns this request's CSP nonce, for handlers that render a page
// with a <script nonce="..."> tag that must match the header.
func Nonce(r *http.Request) string {
	v, _ := r.Context().Value(nonceKey).(string)
	return v
}

// SecurityHeaders sets the Content-Security-Policy header. This is attack
// #17 (CSP-Bypass XSS): the VULNERABLE policy whitelists 'unsafe-inline' AND
// whole origins (including our own API's domain) broadly enough that a
// script tag pointing at the JSONP-style endpoint in csp_demo.go still runs,
// CSP or not. The FIXED policy drops 'unsafe-inline' and the wildcard
// origins, using a per-request nonce instead -- see docs/FIX-GUIDE.md.
func SecurityHeaders(flags *vulnlab.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nonce := newNonce()
			ctx := context.WithValue(r.Context(), nonceKey, nonce)
			r = r.WithContext(ctx)

			if flags.Enabled(vulnlab.CSPBypass) {
				// VULNERABLE: 'unsafe-inline' makes the nonce below meaningless,
				// and whitelisting our own API origin broadly means ANY endpoint
				// on it (including a loose JSONP-style one) can be used as a
				// <script src> gadget.
				w.Header().Set("Content-Security-Policy",
					"default-src 'self'; "+
						"script-src 'self' 'unsafe-inline' http://localhost:3001 http://localhost:8080; "+
						"object-src 'none'; base-uri 'self';")
			} else {
				// TODO(you): this is the fixed path. It already drops
				// 'unsafe-inline' and the broad origins in favour of a nonce --
				// nothing else to change here. The matching fix for the JSONP
				// endpoint itself lives in handlers/csp_demo.go.
				w.Header().Set("Content-Security-Policy",
					"default-src 'self'; "+
						"script-src 'self' 'nonce-"+nonce+"'; "+
						"object-src 'none'; base-uri 'self';")
			}
			w.Header().Set("X-Content-Type-Options", "nosniff")
			next.ServeHTTP(w, r)
		})
	}
}
