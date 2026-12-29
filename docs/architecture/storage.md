# SQLite storage and migrations

[Development](../../DEVELOPMENT.md) · [Architecture index](overview.md)

Last reviewed: 2026-12-28

## Data model

```sql
CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT    NOT NULL UNIQUE,              -- 1-20 characters
    password_hash TEXT    NOT NULL,                     -- Argon2id PHC string
    role          TEXT    NOT NULL DEFAULT 'user',      -- 'user' | 'admin'
    created_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,                             -- gateway_domain, upstream_host,
    value TEXT NOT NULL                                 -- upstream_insecure, theme
);

CREATE TABLE gate (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT    NOT NULL,                        -- display name, e.g. 日历
    "from"     TEXT    NOT NULL,                        -- 10.0.0.1:1234 or https://10.0.0.1:443
    to_prefix  TEXT    NOT NULL,                        -- subdomain label or '*'
    pass_csp   INTEGER NOT NULL DEFAULT 0,
    to_suffix  TEXT    NOT NULL DEFAULT '',             -- path prefix, stripped when forwarding
    user_id    INTEGER REFERENCES users (id) ON DELETE CASCADE,  -- NULL = global
    created_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    UNIQUE (to_prefix, to_suffix)                       -- per scope, see migrations
);

CREATE TABLE sessions (
    token_hash TEXT PRIMARY KEY,                        -- SHA-256 of the token
    username   TEXT NOT NULL,
    role       TEXT NOT NULL,
    scope      TEXT NOT NULL DEFAULT 'admin',           -- 'admin' | 'gateway'
    kind       TEXT NOT NULL DEFAULT 'access',          -- 'access' | 'refresh'
    family     TEXT NOT NULL DEFAULT '',                -- one login = one family
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    expires_at TEXT NOT NULL
);
```

For gates, partial unique indexes enforce unique `(to_prefix, to_suffix, user_id)` for scoped rows and unique `(to_prefix, to_suffix)` for global rows. The SQL above is a simplified schema; the migration source is authoritative.

Migrations live in `internal/store/migrations.go` and are applied in order, with
the last applied version stored in `PRAGMA user_version`; an existing database
upgrades in place on the next start.

| Version | Change |
| ------- | ------ |
| 1 | `users` |
| 2 | `settings`, per-user `gateway_rules` |
| 3 | `gate` table, drops `gateway_rules` |
| 4 | `gate.user_id` (scope) |
| 5 | `sessions`; gate routes unique per scope |
| 6 | `sessions.scope` |
| 7 | `sessions.kind` and `sessions.family` (refresh tokens, revocation) |
| 8 | `gate.pass_csp` defaults to 0 for new and existing routes |

## Portal preferences and apex routes

`settings` stores one JSON value under
`portal.preferences.<user ID>`. Deleting the account removes its preferences
in the same transaction. Assignments use autoincrement gate IDs.

The existing gate constraint requires a nonempty label. The store encodes
the apex as `@`, which cannot be entered as a DNS label, and decodes it to
an empty API string. Older binaries do not implement these routes. Restore a pre-upgrade database backup when rolling back to an older schema.
