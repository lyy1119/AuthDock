# HTTP API reference

[Development](../../DEVELOPMENT.md) · [Architecture index](overview.md)

Last reviewed: 2026-12-28

## API reference

All responses are JSON. Failures use one envelope:

```json
{ "ok": false, "code": "invalid_credentials", "message": "用户名或密码错误" }
```

| Code | HTTP | Meaning |
| ---- | ---- | ------- |
| `invalid_request` | 400 | Malformed JSON, unknown field, bad value |
| `invalid_credentials` | 401 | Wrong username or password |
| `invalid_refresh_token` | 401 | Refresh token unknown, already used or expired |
| `unauthenticated` | 401 | No session, or the session expired |
| `admin_only` | 403 | Valid credentials, but the account is not an admin |
| `user_only` | 403 | Administrator tried to use the portal |
| `too_many_attempts` | 429 | Five failed logins for that username; `Retry-After` tells you when |
| `username_taken` | 409 | Username already exists |
| `last_admin` | 409 | Refusing to remove or demote the last administrator |
| `self_delete` | 409 | Refusing to delete the signed-in account |
| `gate_exists` | 409 | Another gate already owns this subdomain + path prefix |
| `method_not_allowed` | 405 | Wrong verb for that endpoint |
| `not_found` | 404 | Unknown endpoint, user, gate or address |
| `internal_error` | 500 | Server side failure; details are in the log |

### Authentication (management listener)

```http
POST /api/auth/login    {"username":"admin","password":"..."}   -> token pair
POST /api/auth/token    {"refresh_token":"..."}                 -> new token pair
POST /api/auth/logout                                            -> {"ok":true}
GET  /api/auth/session                                           -> current session or 401
```

The login response also sets the `authdock_session` cookie. Demoting your own
account answers `{"logged_out":true}` and revokes the session.

### Portal (gateway listener, apex host only)

```http
GET  /             or /login     React portal entry (HTML)
GET  /sw.js, /manifest.webmanifest, /icon-192.png, /icon-512.png, /assets/*
POST /api/login    {"username":"alice","password":"...","return_to":"https://calendar.gw.example.net/today"}
POST /api/token    {"refresh_token":"..."}
POST /api/logout
GET  /api/session                -> user, expiry, gateway domain, addresses, services and optional preferences
PUT  /api/preferences            {"username":"alice","preferences":{"color":"#2563eb","categories":["工作"],"assignments":{"12":"工作"}}}
```

`return_to` is validated against the gateway domain and echoed back as
`redirect_to`. It can arrive in the body, in the query string or in the
`gateway_return_to` cookie the gateway sets when it bounces a visitor — the first
acceptable value wins, so a proxy that drops the query string cannot lose it.
Without a target, the response lists the account's `addresses` so the page can
show what it may open. Login without a redirect and session lookup also return
optional `services` entries with gate `id`, `name`, public `url` and boolean `personal`.
Wildcard hosts have no launch address. Personal routes override matching shared
URLs. No upstream address or owner ID is included.

Preferences are replaced for the active gateway account. The supplied username
must match the session. Use a six-digit hex color and at most 64 distinct
trimmed category names of 1–32 characters, excluding 未分类. Empty arrays and
maps are valid. Only visible gate IDs may be assigned. Omit an ID to unassign it.
The server filters assignments when gates disappear or access changes.

### Management (requires an admin session or admin token)

```http
GET    /api/admin/users              list accounts (`self` marks the signed-in one)
POST   /api/admin/users              {"username","password","role"} create
PATCH  /api/admin/users/{id}         {"role"?,"password"?} update
DELETE /api/admin/users/{id}         delete (not yourself, never the last admin)

GET    /api/admin/gates              {"gateway_domain","gates":[...]}
POST   /api/admin/gates              {"name","from","to_prefix","to_suffix","user_id","pass_csp"}
PATCH  /api/admin/gates/{id}         same fields
DELETE /api/admin/gates/{id}

GET    /api/admin/settings           {"gateway_domain","upstream_host","upstream_insecure","theme"}
PUT    /api/admin/settings           same four fields
```

For gate creation or update, an empty `to_prefix` selects the gateway domain and requires a non-reserved `to_suffix`. See [gateway routing](gateway.md).

Gate responses include `pass_csp`. POST and PATCH accept a boolean, default false when omitted. Saving an apex or wildcard route always resets it to false.
