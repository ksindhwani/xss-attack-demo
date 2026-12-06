# xss-attack-demo

A deliberately vulnerable hotel-review site used to demo 19 kinds of XSS
(beginner to advanced) and then fix them, live, one at a time. Built to pair
with the companion slide deck ("XSS Attacks: From Click to Fix").

## Stack

- **Backend:** Go (chi router, pgx, JWT auth) -- `backend/`
- **Frontend:** React (Vite) -- `frontend/`
- **Legacy admin tool:** plain jQuery, no framework, no auto-escaping -- `legacy-jquery/` (several intermediate/advanced attacks live here on purpose: React escapes by default, this code doesn't)
- **Database:** Postgres
- **Attacker server:** a separate Go service that stands in for "the attacker's infrastructure" -- `attacker-server/`

Everything talks over HTTP APIs only; the frontend never touches the
database directly.

## Running it

```bash
cp .env.example .env
docker compose up --build
```

| Service | URL |
|---|---|
| Hotel review site (React) | http://localhost:3000 |
| Legacy admin tool (jQuery) | http://localhost:3001 |
| Backend API | http://localhost:8080 |
| Attacker server dashboard | http://localhost:4000 |
| Postgres | localhost:5432 |

### Demo accounts (seeded on first boot)

| Role | Email | Password |
|---|---|---|
| Admin | admin@hotelreviews.test | AdminPass123! |
| User | alice@hotelreviews.test | UserPass123! |
| User | bob@hotelreviews.test | UserPass123! |
| User | carol@hotelreviews.test | UserPass123! |

## The Vulnerable / Fixed switch

Every attack (except Self-XSS, which has no code to fix) has a flag in the
`vuln_flags` table, all **enabled** (vulnerable) by default. Log in as admin
and open **Admin &rarr; Attack Lab** (`/admin/vuln-flags`) to flip them.
Flipping a flag doesn't change any code -- the fixed code path already
exists as a `TODO(you)` stub next to the vulnerable one in most files. Your
job, attack by attack, is to replace that stub with a real fix.

See **[docs/FIX-GUIDE.md](docs/FIX-GUIDE.md)** for exactly where each
attack's code lives and what its fix should do.

## Suggested workflow

One branch per attack, so progress is easy to track and review:

```bash
git switch -c fix/reflected-xss
# implement the fix in frontend/src/pages/SearchPage.jsx
# flip the flag in Admin -> Attack Lab, re-run the exploit, confirm it fails
# confirm the NORMAL flow (a real search) still works
git add -A && git commit -m "Fix reflected XSS (#1)"
git push -u origin fix/reflected-xss
# open a PR into master, merge, then start the next attack's branch
```

## What's demoed where

| # | Attack | Lives in |
|---|---|---|
| 1 | Reflected XSS | React: `SearchPage.jsx` |
| 2 | Stored XSS | React: `ReviewItem.jsx` |
| 3 | DOM-Based XSS | React: `ClientSideDemoPage.jsx` |
| 4 | Self-XSS | React: `SelfXssPage.jsx` (no code fix) |
| 5 | Blind XSS | React: `admin/ModerationPage.jsx` |
| 6 | Attribute-Based XSS | Legacy: `profile.html` |
| 7 | Event-Handler XSS | Legacy: `photo-caption.html` |
| 8 | JavaScript URI XSS | Legacy: `profile.html` |
| 9 | Stored DOM XSS | Legacy: `stored-dom-widget.html` |
| 10 | Reflected DOM XSS | React: `ClientSideDemoPage.jsx` |
| 11 | Second-Order XSS | Backend: `handlers/admin.go` |
| 12 | Client-Side Template Injection | Legacy: `email-preview.html` |
| 13 | Mutation XSS | Legacy: `mxss.html` |
| 14 | DOM Clobbering | Legacy: `dom-clobbering.html` |
| 15 | Prototype Pollution to XSS | Legacy: `prototype-pollution.html` |
| 16 | Dangling Markup Injection | Legacy: `dangling-markup.html` (limited demo) |
| 17 | CSP-Bypass XSS | Backend: `middleware/security_headers.go` + `handlers/csp_demo.go` |
| 18 | Polyglot XSS (bonus) | React: `SearchPage.jsx` |
| 19 | Service Worker / Cache-Poisoned XSS | Legacy: `sw.js` |

Universal XSS, Relative Path Overwrite, and UTF-7 XSS are **not** demoed
live -- see the slide deck and `docs/FIX-GUIDE.md` for why.

## Attacker server

A second, independent service (`attacker-server/`) that any payload can
send stolen data to. `POST /capture` (or a plain `<img>`-style `GET`)
receives data; the dashboard at `/` shows everything captured, live,
auto-refreshing every 3 seconds. Loot persists to a file so a container
restart doesn't lose your captured demo data.
