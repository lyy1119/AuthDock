# Gateway routing and proxying

[Development](../../DEVELOPMENT.md) · [Architecture index](overview.md)

Last reviewed: 2026-12-28

## Gateway behaviour

### Host dispatch

| Request host | Served |
| ------------ | ------ |
| the gateway domain (`gw.example.net`) | portal, API and authenticated path mounts |
| `<label>.<gateway domain>` (`calendar.gw.example.net`) | the published service for that label |
| anything else | the connection is dropped: no page, nothing revealed |

`-no-dn-check` disables that check for local debugging; the start-up log records
`domain_check=off`.

### Routing

Each gate publishes `https://<to_prefix>.<gateway domain>/<to_suffix><rest>` from
`<from><rest>`. Several gates may share an address:

```text
alice: calendar.gw.example.net -> 127.0.0.1:9101
bob:   calendar.gw.example.net -> 127.0.0.1:9102
```

Resolution order for one request: an exact `<to_prefix>` beats the `*` wildcard,
an account-scoped gate beats a global one, a longer `<to_suffix>` beats a shorter
one. `to_suffix` is stripped before forwarding, so
`app.gw.example.net/tools/deep` with `to_suffix = tools` reaches the upstream as
`/deep`.

### Diagnosing a mount

For both Host modes, the proxy replaces any client X-Forwarded-Prefix with
the path it strips, including on subdomain mounts. A root gate removes the
header. On a proxied response X-AuthDock-Forwarded-Prefix reports the
outgoing request header. It cannot confirm whether another hop preserved
it or the application trusted it. Check the document response in Network.

### Apex path mounts

A blank `to_prefix` selects the gateway domain. A non-empty path such as
`/app/music` is required. Root, login, admin, api, assets, healthz, sw.js,
manifest.webmanifest, icon-192.png, icon-512.png, favicon.ico,
apple-touch-icon.png and apple-touch-icon-precomposed.png are reserved.
On the gateway domain, portal and management listeners the icon paths
serve local PNG files without a session. Other app paths stay protected. Subdomain
wildcards never match the apex. The portal-only listener does not proxy apps.

For `/app/music/track?id=3` the upstream receives `/track?id=3` with
`X-Forwarded-Prefix: /app/music`. The launcher adds a trailing slash to the
entry URL so relative assets resolve under the mount. Root-relative and
upstream-host redirects are mapped back to the mount. Use a service that
supports a public base path. The gateway leaves application URLs and cookie paths unchanged.
For same-origin HTML document navigations it adds a deferred script before
the closing head within the first 64 KiB. Gzip is negotiated by the Go
transport. Unsupported encodings, attachments, partial responses and
no-transform responses pass through. An upstream CSP may block the control.
No CSP relaxation is required. Subdomain documents are never modified.

Mount only fully trusted applications here. Scripts run with the portal origin
and can access its API and browser storage. Use a separate subdomain if an
application needs isolation or uses root-relative resources.

### Answers

| Situation | Response |
| --------- | -------- |
| Signed in, gate found | Proxied |
| Signed in, no gate for this account (or nobody published it) | `404` with a neutral page: it names the account, explains there is no route, and offers buttons back to the portal. Foreign and missing addresses are **indistinguishable**, so routes cannot be enumerated. |
| Not signed in | `302` to `https://<gateway domain>/login?return_to=<original URL>` |

### What the upstream sees

- `Host`: the address the gateway dials (default), or the public host when
  「上游 Host 传递方式」 is set to `preserve` — needed only for an upstream that
  picks its site from the virtual host header, such as another Caddy or nginx.
  Most application servers validate `Host`, so `upstream` is the default.
- `X-Forwarded-For`, `X-Forwarded-Host`, `X-Forwarded-Proto` are added. The latter two preserve the public authority and scheme supplied by the trusted TLS edge even when both internal hops use HTTP. Configure that edge to overwrite client-supplied forwarding headers.
- **No AuthDock cookies**: `__Secure-gateway_session`, `gateway_session` and
  `authdock_session` are stripped, and any upstream `Set-Cookie` for those names
  is dropped, so a service can neither read nor overwrite the session. Other
  cookies pass through untouched.
- Upstream `Location` headers pointing at the upstream host are rewritten to the
  public address, and percent-encoded paths are preserved.

### Upstream TLS

`from` accepts `host:port` (plain HTTP) or `https://host:port`. An https upstream
whose certificate AuthDock cannot verify — a Caddy with `tls internal`, a self
signed service — needs 「跳过上游 HTTPS 证书校验」 (`upstream_insecure`); without
it the request fails with a clear `502` and the certificate error in the log.

### The redirect guard

If an upstream answers with a redirect that would loop — the target is the
address the visitor just asked for, or a plain HTTP request is answered with an
HTTPS redirect for the same host and path — AuthDock answers `502` with a page
explaining the loop instead of letting the browser bounce. That is what pointing
an `http://` gate at an HTTPS-only service looks like; the fix is an `https://`
`from` (plus the CA opt-in) or an HTTP port on the service.

## Upstream CSP

In the management UI enable **透传上游 CSP** on a named subdomain gate
and save. The default is off. Apex and wildcard gates cannot opt in.
AuthDock keeps the HTTPS portal frame-ancestor restriction and forwards all
upstream policies. If the upstream sends no CSP, its scripts and resources
have no other gateway CSP restrictions. Only enable this for trusted apps.
Upstream restrictions can still prevent embedding.

Upgrade the executable and Web Dist together. Back up SQLite before startup.
Migration 8 adds gate.pass_csp with existing routes disabled for passthrough.
