# Fix Guide

One entry per attack: where the vulnerable code lives, what the fix should
do, and where the `TODO(you)` marker is waiting for you. Toggle the matching
switch on the **Admin &rarr; Attack Lab** page (`/admin/vuln-flags`) once
you've implemented a fix, then re-run the same exploit to watch it fail.

Suggested workflow (per the branching plan): `git switch -c fix/<attack-key>`,
implement, test both the exploit and the normal flow still work, push, open a
PR into `master`, merge, repeat for the next attack.

Legend: **App** = where the vulnerable code runs. React app is
`http://localhost:3000`, legacy jQuery tool is `http://localhost:3001`,
backend API is `http://localhost:8080`, attacker server dashboard is
`http://localhost:4000`.

---

## Beginner

### 1. Reflected XSS -- `reflected_xss`
- **App:** React, `frontend/src/pages/SearchPage.jsx`
- **Fix:** replace the `dangerouslySetInnerHTML` heading with plain JSX text (`{echoed}`).

### 2. Stored XSS -- `stored_xss`
- **App:** React, `frontend/src/components/ReviewItem.jsx`
- **Fix:** in the fixed branch, render `{review.title}` / `{review.body}` as plain JSX instead of `dangerouslySetInnerHTML`.

### 3. DOM-Based XSS -- `dom_xss`
- **App:** React, `frontend/src/pages/ClientSideDemoPage.jsx` (hash box)
- **Fix:** use `hashBoxRef.current.textContent = ...` instead of `.innerHTML`.

### 4. Self-XSS -- no flag
- **App:** React, `frontend/src/pages/SelfXssPage.jsx`
- **Fix:** none -- there's no code vulnerability. The only "fix" is user education; mention this is why Chrome shows its own console paste warning.

---

## Intermediate

### 5. Blind XSS -- `blind_xss`
- **App:** React, `frontend/src/pages/admin/ModerationPage.jsx` (via `ReviewItem`)
- **Fix:** same remedy as #2 (`ReviewItem.jsx`'s fixed branch) -- once that component is fixed, it's fixed everywhere it's used, including here.

### 6. Attribute-Based XSS -- `attribute_xss`
- **App:** legacy jQuery, `legacy-jquery/profile.html` (`renderAttributeDemo`)
- **Fix:** use `.val(user.displayName)` to set the DOM property instead of concatenating into the `value="..."` string, or HTML-attribute-encode the value first.

### 7. Event-Handler XSS -- `event_handler_xss`
- **App:** legacy jQuery, `legacy-jquery/photo-caption.html`
- **Fix:** HTML-encode `review.photoCaption` (`<`, `>`, `"`, `'`, `&`) before splicing it into the string, or build the caption as a text node instead of raw HTML.

### 8. JavaScript URI XSS -- `js_uri_xss`
- **App:** legacy jQuery, `legacy-jquery/profile.html` (`renderHrefDemo`)
- **Fix:** validate the scheme -- only allow values starting with `http://` or `https://` before using them in `href`; otherwise render as plain text.

### 9. Stored DOM XSS -- `stored_dom_xss`
- **App:** legacy jQuery, `legacy-jquery/stored-dom-widget.html`
- **Fix:** use `.text()` instead of `.html()` when inserting `review.title` / `review.body`.

### 10. Reflected DOM XSS -- `reflected_dom_xss`
- **App:** React, `frontend/src/pages/ClientSideDemoPage.jsx` (sort box)
- **Fix:** use `sortBoxRef.current.textContent = ...` instead of `.innerHTML`.

### 11. Second-Order XSS -- `second_order_xss`
- **App:** Go backend, `backend/internal/handlers/admin.go` (`ExportHTML`)
- **Fix:** already implemented for you as the "fixed" branch -- it uses `html/template`, which auto-escapes. Flipping the flag off IS the fix here; there's nothing left to write, but read the two branches side by side to see why one is safe.

### 12. Client-Side Template Injection -- `csti`
- **App:** legacy jQuery, `legacy-jquery/email-preview.html`
- **Fix:** stop treating the user's text as a template. Don't run it through the `{{ }}` evaluator at all -- just display it as plain text inside a fixed, developer-authored template string.

---

## Advanced

### 13. Mutation XSS -- `mxss`
- **App:** legacy jQuery, `legacy-jquery/mxss.html`
- **Fix:** re-sanitize immediately before the SECOND insertion point too (don't trust a previously-sanitized string that's been re-serialized), or avoid the round-trip by keeping the original text as the source of truth instead of re-reading `.innerHTML`.
- Verified payload (this one genuinely mutates in Chromium):
  `<svg><style><style/><img src=x onerror=...></svg>`

### 14. DOM Clobbering -- `dom_clobbering`
- **App:** legacy jQuery, `legacy-jquery/dom-clobbering.html`
- **Fix:** don't read configuration from a bare global (`window.pageConfig`) that HTML elements can shadow. Use a `const` object defined in your own script, never assigned from a global that page content could reach.

### 15. Prototype Pollution to XSS -- `prototype_pollution`
- **App:** legacy jQuery, `legacy-jquery/prototype-pollution.html` (`fixedMerge`)
- **Fix:** skip `__proto__`, `constructor`, and `prototype` keys while merging, or build the target object with `Object.create(null)`.
- **Reminder:** pollution persists for the life of the browser tab -- reload the page before re-testing after a fix.

### 16. Dangling Markup Injection -- `dangling_markup`
- **App:** legacy jQuery, `legacy-jquery/dangling-markup.html`
- **Fix:** HTML-encode the comment (there's an `escapeHtml()` helper already written in the file) before inserting it, or just use `.text()`.

### 17. CSP-Bypass XSS -- `csp_bypass`
- **App:** Go backend, two files:
  - `backend/internal/middleware/security_headers.go` -- the fixed CSP (nonce-based, no `unsafe-inline`, no wildcard origins) is already written; flipping the flag activates it.
  - `backend/internal/handlers/csp_demo.go` (`JSONP`) -- the fixed branch already validates `callback` is a safe identifier.
- Flipping the flag enables BOTH fixes together -- a good discussion point on defence in depth: either one alone would have stopped this specific exploit.

### 18. Polyglot XSS (bonus) -- `polyglot_xss`
- **App:** React, `frontend/src/pages/SearchPage.jsx` (bottom section)
- **Fix:** same as #1 -- context-aware output encoding, not keyword filtering. Fixing #1's render function the right way closes this one too.

### 19. Service Worker / Cache-Poisoned XSS -- `service_worker_xss`
- **App:** legacy jQuery, `legacy-jquery/sw.js`
- **Fix:** add a version/ETag check inside the `fetch` handler so a real content change on the server actually invalidates what the worker serves, and narrow the worker's registration scope. This one is more about policy than a single line of code -- talk through it rather than expecting a one-line diff.

---

## Not demoed live (see the deck for why)

- **Universal XSS (UXSS)** -- a browser-engine bug, not an app bug.
- **Relative Path Overwrite (RPO)** -- depends on legacy IE path parsing modern browsers closed off.
- **UTF-7 / Encoding-Differential XSS** -- relied on UTF-7 auto-detection every current browser removed.

No flags exist for these three -- there's nothing in this app to toggle.
