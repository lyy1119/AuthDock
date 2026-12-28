# Operations and troubleshooting

[Development](../../DEVELOPMENT.md) · [Architecture index](overview.md)

Last reviewed: 2026-12-28

## Operations and troubleshooting

Logs go to stderr as `log/slog` text. Useful lines:

| Line | Meaning |
| ---- | ------- |
| `AuthDock listening` / `AuthDock gateway listening` | Listeners are up, with their addresses and the DB path |
| `gateway forwarding gate=... user=... upstream=...` | A request was authenticated and proxied |
| `gateway address has no gate` / `belongs to another account` | 404 shown to the visitor; the difference stays in the log |
| `gateway refused a connection` | The Host was not the gateway domain (or the domain is unset) |
| `gateway upstream failed` | The upstream could not be reached (DNS, refused, TLS) |
| `gateway upstream redirects to itself` | The redirect guard fired; see the loop section |
| `portal login succeeded` / `portal login failed` | Login outcomes, with the reason |
| `users table already initialized` | The bootstrap banner is not printed again |

Symptom → cause:

| Symptom | Likely cause | Fix |
| ------- | ------------ | --- |
| Login page loads unstyled, or nothing happens on submit | A reverse proxy dropped `Host`/`X-Forwarded-*`, or the static files are blocked by an outer CSP | Forward `Host` and `X-Forwarded-Proto`; check the browser console |
| `405` on `/api/...` when served through a proxy | The request hit the proxy root instead of the app (a path-prefix setup) | Use relative URLs (the app does) and make sure the prefix is stripped both ways |
| Endless `308` to the same address | The gate's `from` speaks plain HTTP to an HTTPS-only upstream | Use `https://` in `from` plus the CA opt-in, or an HTTP port |
| `502` mentioning `x509` | The upstream certificate cannot be verified (`tls internal`) | 系统设置 → 跳过上游 HTTPS 证书校验 |
| `502 bad gateway` without x509 | The upstream is unreachable | Check `from` and the service |
| Subdomains answer nothing at all | The proxy points at `-portal-addr`, which refuses subdomains, or the Host is not under the gateway domain | Point the proxy at `-gateway-addr`; check the configured domain |
| Signed in, but stuck on the "signed in" panel | No bounce target reached the server | The gateway sets a `gateway_return_to` cookie; check that the proxy forwards query strings and cookies |
| `404` "这个地址暂时不可用" | No gate for this account (or none at all) | 网关设置 → add a gate for that account |
| The login form rejects a correct password | Five failures locked it, or the password was copied with the `password : ` prefix | Wait a minute; type only the eight characters |

Backups: stop the process before copying the database, or run `sqlite3 authdock.db ".backup out.db"` to make a consistent live backup. It holds the hashes, gates and sessions. Protect backups as credentials. Expired sessions are
deleted when they are touched and by `PruneSessions`.

If startup reports a missing frontend bundle, extract the matching Web Dist asset from the same Release into the working directory, or set `-web-dist` to its absolute location. `-version` and `-reset-admin-password` do not require frontend files.
