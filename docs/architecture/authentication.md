# Authentication and authorization

[Development](../../DEVELOPMENT.md) · [Architecture index](overview.md)

Last reviewed: 2026-12-28

## Authentication model

Two audiences, never interchangeable. The scope is a property of the session row
in the database, not of the request.

| | Management (`-addr`) | Gateway (`-gateway-addr`) |
| --- | --- | --- |
| Accepts | `admin` accounts only (`403 admin_only` otherwise) | ordinary accounts only (`403 user_only` otherwise) |
| Session scope | `admin` | `gateway` |
| Cookie | `authdock_session`, host-only | `__Secure-gateway_session` (or `gateway_session` over plain HTTP), `Domain=<gateway domain>` |
| API tokens | `POST /api/auth/login`, `POST /api/auth/token` | `POST /api/login`, `POST /api/token` |

Consequences: signing in as an administrator at the management port leaves the
portal anonymous, and a portal cookie or token is rejected (`401`) by
`/api/admin/*`.

### Cookies (browsers)

```http
Set-Cookie: __Secure-gateway_session=...; Domain=gw.example.net; Path=/;
            Secure; HttpOnly; SameSite=Lax; Max-Age=43200
```

- `Domain=` is what makes per-account routing possible: the app host must be able
  to see the session.
- `__Secure-` and `Secure` appear when the request arrived over TLS; a plain HTTP
  development run falls back to `gateway_session` because browsers drop
  `__Secure-` cookies that are not sent over TLS.
- `SameSite=Lax`, not `Strict`, so arriving from an external link does not look
  like a signed-out visit.
- Set on login, cleared on logout — never re-emitted on every response.

### Tokens (native clients)

Login responses also carry a token pair:

```json
{
  "ok": true,
  "user": { "username": "alice", "role": "user" },
  "expires_at": "2026-01-01T12:00:00Z",
  "refresh_expires_at": "2026-01-31T12:00:00Z",
  "token": "access-token",
  "refresh_token": "refresh-token",
  "addresses": ["https://calendar.gw.example.net/"]
}
```

- `token` is the access token: send it as `Authorization: Bearer <token>`. It
  lives 12h.
- `refresh_token` lives 30 days and is exchanged **once** at `POST /api/token`
  (gateway) or `POST /api/auth/token` (management) for a new pair. The presented
  refresh token is consumed, so a replay is rejected.
- Both tokens are opaque random strings; the database stores only their SHA-256
  hash.
- Signing out (`POST /api/logout`) revokes the whole login: the access token and
  the refresh token of that chain stop working.
- Cookies are still issued for browsers; a request may present either.

## Security notes

- Passwords: Argon2id, 64 MiB / 3 passes / 2 lanes; verification is constant time
  and an unknown username costs the same work as a wrong password.
- Only admins may use the management area; only ordinary accounts may use the
  portal. Sessions are scoped in the database, so a cookie or token cannot cross.
- Five failed logins for one username lock it for a minute (`429`).
- The gateway refuses any Host outside the gateway domain (the connection is
  dropped), for the login page and for every routed address.
- Published services never see AuthDock cookies and cannot overwrite them.
- `return_to` only accepts addresses inside the gateway domain (no open
  redirect), and foreign routes look exactly like unassigned ones.
- Sessions store a hash of the token, not the token; refresh tokens are single
  use and a logout revokes the whole chain.
- On POSIX systems the database file and its sidecars are created with restricted permissions; the process umask is tightened at start-up. On Windows restrict directory access with filesystem ACLs.
- Portal and management pages carry `X-Content-Type-Options`, `X-Frame-Options: DENY`,
  `Referrer-Policy: no-referrer` and a `Content-Security-Policy` that allows
  scripts and styles only from the app itself plus inline (the external bundle and
  the login page need both).

Upstreams must be trusted and inaccessible directly to external clients; a gateway cannot protect unauthenticated services reached outside it. Terminate HTTPS at a trusted proxy and restrict direct access to the AuthDock listeners, especially management.

Authorized gateway responses allow the portal as a frame ancestor. Path
mounts use same-origin framing. Subdomains allow the configured HTTPS apex.
Additional upstream frame restrictions remain in effect. Portal and admin
pages themselves continue to deny framing.
