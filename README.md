# AuthDock

A lightweight authentication and reverse-proxy gateway for personal services.

AuthDock centralizes accounts, sessions, and access to independently deployed
services. It uses Go, SQLite, and React and Ant Design; downstream services
can focus on business logic instead of implementing their own login systems.

- Accounts: Argon2id password hashing, administrator and ordinary user roles.
- Authentication: browser sessions and bearer access/refresh tokens.
- Gateway: subdomain and path-based routing, per-user or global gates.
- Portal: four-column launcher, personal categories, synced accent color, search and an installable HTTPS PWA.
- Management: users, gates and system settings; separate from the user portal.
- Deployment: static Go executables, independent Web Dist and Docker images for amd64/arm64.

## Quick start

Actions keeps up to three builds across branches, tags and PRs, including the current build. Artifacts expire after 14 days at most. Release files are unaffected.

Download the matching binary and Web Dist from [Releases](https://github.com/lyy1119/AuthDock/releases).
Extract both into the same working directory. For example, on Linux amd64
(replace VERSION with the actual release tag):

```sh
tar -xzf AuthDock-VERSION-linux-amd64.tar.gz
tar -xzf AuthDock-VERSION-web-dist.tar.gz
./authdock
```

On Windows, extract the platform-specific ZIP and the same Web Dist tar.gz,
then run `authdock.exe`. The required layout is:

```text
authdock (or authdock.exe)
web/dist/index.html
web/dist/portal.html
web/dist/sw.js
web/dist/manifest.webmanifest
web/dist/icon-{192,512}.png
web/dist/assets/...
data/authdock.db      # created at first start
```

Choose the same architecture for binaries and Docker images, and verify
`SHA256SUMS.txt` from the release. Web Dist is platform-independent, but must
match the binary version.

On first startup, AuthDock creates the `admin` account and prints its random
password once. Save it immediately; only the Argon2id hash is stored.
Open [management](http://127.0.0.1:8080/login), then:

1. 系统设置 — configure the gateway domain (e.g. `gw.example.net`).
2. 用户管理 — create ordinary accounts.
3. 网关设置 — add an upstream address, public subdomain/path, and account scope.

Lost the admin password? Run `./authdock -reset-admin-password` with the same
database path; on Windows use `authdock.exe`. A new password is printed once.

## Docker

Load the correct architecture's image archive; the image includes the Web Dist.
Example for Linux amd64:

```sh
docker load -i AuthDock-VERSION-docker-amd64.tar.gz
docker run -d --name authdock --restart unless-stopped \
  -p 127.0.0.1:8080:8080 -p 127.0.0.1:8081:8081 \
  -v authdock-data:/data authdock:VERSION-amd64
docker logs authdock
```

Keep the volume across updates. Do not expose the management listener publicly.
See [deployment](docs/architecture/deployment.md) for permissions, backup,
Docker reset, upgrade and rollback instructions.

## Configuration and access

| Listener | Default | Purpose |
| --- | --- | --- |
| Management | 127.0.0.1:8080 | Admin login, UI at `/admin/`, auth and admin APIs |
| Gateway | 127.0.0.1:8081 | Portal and authenticated path or subdomain services |
| Portal only | disabled | Optional additional, apex-only portal listener |

AuthDock serves HTTP; terminate HTTPS at a trusted reverse proxy (e.g. Caddy).
For your own deployment point the gateway domain and its subdomains at the
gateway listener and keep ordinary services on a protected internal network.
See [listener and configuration reference](docs/architecture/deployment.md)
for all flags and environment variables, including
`-web-dist` / `AUTH_DOCK_WEB_DIST` (default `web/dist`) and
`-db` / `AUTH_DOCK_DB` (default `data/authdock.db`).

## Portal and path mounts

Use 我的 → 外观 for account accent colors and device display mode. In 我的 → 分类,
create a category and assign services. Unassigned services appear in 未分类.

For `https://gw.example.net/app/music/`, leave the subdomain blank and set the
path to `app/music`. The gateway strips that prefix. Only mount trusted apps
that support a base path. These apps share the portal origin. Keep other apps
on separate subdomains. See [routing](docs/architecture/gateway.md).

## Documentation

| Topic | Reference |
| --- | --- |
| Source layout and architecture | [Overview](docs/architecture/overview.md) |
| Build, release and deployment | [Deployment](docs/architecture/deployment.md) |
| Sessions, cookies, tokens, security | [Authentication](docs/architecture/authentication.md) |
| Route matching, proxy headers and TLS | [Gateway](docs/architecture/gateway.md) |
| HTTP endpoints and response contracts | [API](docs/architecture/api.md) |
| Management pages | [Management UI](docs/architecture/management-ui.md) |
| SQLite schema and migrations | [Storage](docs/architecture/storage.md) |
| Troubleshooting and backup | [Operations](docs/architecture/operations.md) |
| Development and maintenance | [DEVELOPMENT](DEVELOPMENT.md) |

## Development

Use Go as declared in `go.mod`, Node.js 24 and Python 3.10+.

```sh
make build    # Go executable + separate web/dist
make test
make ci
```

The backend is compiled separately from frontend assets. Deploy the matching
`web/dist` with the binary. Both login pages, the portal and the management UI
use this bundle. Offline mode shows a retry page and never stores private data. See [DEVELOPMENT](DEVELOPMENT.md)
for source builds, tests and release rules.

## License

[MIT](LICENSE).

### Portal icons and proxy diagnostics

Login pages use the bundled PNG icons. The gateway domain reserves
`/favicon.ico`, `/apple-touch-icon.png` and `/apple-touch-icon-precomposed.png`
for browser requests. Check the document response header
`X-AuthDock-Forwarded-Prefix` to see the mount sent upstream.
See [gateway routing](docs/architecture/gateway.md).

### Opening services

Select a portal tile or press Enter on a single search result to open the
service between two matching bars. The arrow returns to the portal. Select
the domain in the bottom bar to open the original URL in a new tab, including
when an upstream disallows embedding. Direct service URLs still work.
Update both the binary and Web Dist together.

## Upstream CSP

In the management UI enable **透传上游 CSP** on a named subdomain gate
and save. The default is off. Apex and wildcard gates cannot opt in.
AuthDock keeps the HTTPS portal frame-ancestor restriction and forwards all
upstream policies. If the upstream sends no CSP, its scripts and resources
have no other gateway CSP restrictions. Only enable this for trusted apps.
Upstream restrictions can still prevent embedding.

Upgrade the executable and Web Dist together. Back up SQLite before startup.
Migration 8 adds gate.pass_csp with existing routes disabled for passthrough.
