// Package vulnlab is the "Vulnerable / Fixed switch" described in the training deck.
//
// Every attack has a flag here. While a flag is enabled (the default), the
// application deliberately runs the VULNERABLE code path for that attack.
// Once you've implemented the fix for an attack, flip its flag off (via the
// admin "Attack Lab" panel in the frontend, or PUT /api/admin/vuln-flags/:key)
// and re-run the exact same exploit to watch it fail.
package vulnlab

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ksindhwani/xss/backend/internal/models"
)

// Flag keys. Keep these in sync with migrations/0001_init.sql.
const (
	ReflectedXSS       = "reflected_xss"
	StoredXSS          = "stored_xss"
	DOMXSS             = "dom_xss"
	BlindXSS           = "blind_xss"
	AttributeXSS       = "attribute_xss"
	EventHandlerXSS    = "event_handler_xss"
	JSURIXSS           = "js_uri_xss"
	StoredDOMXSS       = "stored_dom_xss"
	ReflectedDOMXSS    = "reflected_dom_xss"
	SecondOrderXSS     = "second_order_xss"
	CSTI               = "csti"
	MXSS               = "mxss"
	DOMClobbering      = "dom_clobbering"
	PrototypePollution = "prototype_pollution"
	DanglingMarkup     = "dangling_markup"
	CSPBypass          = "csp_bypass"
	PolyglotXSS        = "polyglot_xss"
	ServiceWorkerXSS   = "service_worker_xss"
)

type Store struct {
	pool *pgxpool.Pool
	mu   sync.RWMutex
	vals map[string]bool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, vals: make(map[string]bool)}
}

// Load reads every flag from Postgres into the in-memory cache. Call this at
// startup and after every write so reads stay fast and don't hit the DB.
func (s *Store) Load(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT key, enabled FROM vuln_flags`)
	if err != nil {
		return err
	}
	defer rows.Close()

	fresh := make(map[string]bool)
	for rows.Next() {
		var key string
		var enabled bool
		if err := rows.Scan(&key, &enabled); err != nil {
			return err
		}
		fresh[key] = enabled
	}

	s.mu.Lock()
	s.vals = fresh
	s.mu.Unlock()
	return nil
}

// Enabled reports whether the VULNERABLE path for this attack should run.
// Unknown keys default to true (fail open to "vulnerable") so a typo never
// silently looks like it's fixed.
func (s *Store) Enabled(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.vals[key]
	if !ok {
		return true
	}
	return v
}

func (s *Store) All(ctx context.Context) ([]models.VulnFlag, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, enabled, title, tier, updated_at FROM vuln_flags ORDER BY tier, key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.VulnFlag
	for rows.Next() {
		var f models.VulnFlag
		if err := rows.Scan(&f.Key, &f.Enabled, &f.Title, &f.Tier, &f.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

func (s *Store) Set(ctx context.Context, key string, enabled bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE vuln_flags SET enabled = $1, updated_at = now() WHERE key = $2`, enabled, key)
	if err != nil {
		return err
	}
	return s.Load(ctx)
}
