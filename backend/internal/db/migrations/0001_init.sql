-- Core schema for the hotel review demo app.
-- Nothing in here is attack-specific; vulnerability behaviour lives in application code,
-- gated by the rows in vuln_flags below.

CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
    display_name  TEXT NOT NULL DEFAULT '',
    website       TEXT NOT NULL DEFAULT '',
    bio           TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS hotels (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    city        TEXT NOT NULL,
    country     TEXT NOT NULL DEFAULT 'United Kingdom',
    description TEXT NOT NULL DEFAULT '',
    image_url   TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS reviews (
    id         BIGSERIAL PRIMARY KEY,
    hotel_id   BIGINT NOT NULL REFERENCES hotels(id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rating     INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    title      TEXT NOT NULL DEFAULT '',
    body       TEXT NOT NULL DEFAULT '',
    status     TEXT NOT NULL DEFAULT 'visible' CHECK (status IN ('visible', 'reported')),
    photo_caption TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_reviews_hotel_id ON reviews(hotel_id);
CREATE INDEX IF NOT EXISTS idx_reviews_user_id ON reviews(user_id);
CREATE INDEX IF NOT EXISTS idx_reviews_status ON reviews(status);

-- Vulnerable/Fixed switches. enabled = true means the VULNERABLE code path runs.
-- Flip to false once you've implemented the fix for that attack.
CREATE TABLE IF NOT EXISTS vuln_flags (
    key         TEXT PRIMARY KEY,
    enabled     BOOLEAN NOT NULL DEFAULT true,
    title       TEXT NOT NULL,
    tier        TEXT NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO vuln_flags (key, title, tier) VALUES
    ('reflected_xss',        'Reflected XSS',                      'beginner'),
    ('stored_xss',           'Stored XSS',                         'beginner'),
    ('dom_xss',               'DOM-Based XSS',                      'beginner'),
    ('blind_xss',             'Blind XSS',                          'intermediate'),
    ('attribute_xss',         'Attribute-Based XSS',                'intermediate'),
    ('event_handler_xss',     'Event-Handler XSS',                  'intermediate'),
    ('js_uri_xss',            'JavaScript URI XSS',                 'intermediate'),
    ('stored_dom_xss',        'Stored DOM XSS',                     'intermediate'),
    ('reflected_dom_xss',     'Reflected DOM XSS',                  'intermediate'),
    ('second_order_xss',      'Second-Order XSS',                   'intermediate'),
    ('csti',                  'Client-Side Template Injection',     'intermediate'),
    ('mxss',                  'Mutation XSS',                       'advanced'),
    ('dom_clobbering',        'DOM Clobbering',                     'advanced'),
    ('prototype_pollution',   'Prototype Pollution to XSS',         'advanced'),
    ('dangling_markup',       'Dangling Markup Injection',          'advanced'),
    ('csp_bypass',            'CSP-Bypass XSS',                     'advanced'),
    ('polyglot_xss',          'Polyglot XSS',                       'advanced'),
    ('service_worker_xss',    'Service Worker / Cache-Poisoned XSS','advanced')
ON CONFLICT (key) DO NOTHING;
