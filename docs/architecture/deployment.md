# Build, release and deployment

[Development](../../DEVELOPMENT.md) · [Architecture index](overview.md) · [CI workflow](../../.github/workflows/build.yml)

Last reviewed: 2026-12-28

## Listeners and topology

| Listener | Flag / env | Serves |
| -------- | ---------- | ------ |
| Management | `-addr`, `AUTH_DOCK_ADDR` (default `127.0.0.1:8080`) | `/login`, the management UI at `/admin/`, `/api/auth/*`, `/api/admin/*` |
| Gateway | `-gateway-addr`, `AUTH_DOCK_GATEWAY_ADDR` (default `127.0.0.1:8081`) | The portal on the gateway domain itself, path mounts and subdomain services |
| Portal only | `-portal-addr`, `AUTH_DOCK_PORTAL_ADDR` (unset) | Optional extra listener that serves *only* the login portal; it refuses subdomains |

AuthDock speaks plain HTTP on both. TLS belongs to a reverse proxy:

```caddyfile
# Caddy terminates TLS and forwards both the apex and every subdomain.
gw.example.net, *.gw.example.net {
	reverse_proxy 127.0.0.1:8081
}
```

Caddy's default is to preserve `Host` and add `X-Forwarded-Host`; AuthDock uses
`X-Forwarded-Host`/`X-Forwarded-Proto` when present. A wildcard certificate needs
the DNS challenge (`tls { dns <provider> ... }`). Keep the management listener on
loopback and reach it through an SSH tunnel or a proxy with its own access rule.

## Configuration

A flag always wins over its environment variable. An invalid refresh duration is reported and replaced by the default.

| Flag | Environment variable | Default | Meaning |
| ---- | -------------------- | ------- | ------- |
| `-addr` | `AUTH_DOCK_ADDR` | `127.0.0.1:8080` | Management listen address |
| `-gateway-addr` | `AUTH_DOCK_GATEWAY_ADDR` | `127.0.0.1:8081` | Gateway listen address |
| `-portal-addr` | `AUTH_DOCK_PORTAL_ADDR` | unset | Extra portal-only listener (skipped if it equals the gateway address) |
| `-web-dist` | `AUTH_DOCK_WEB_DIST` | `web/dist` | Compiled portal and management UI directory (relative to working directory or absolute) |
| `-db` | `AUTH_DOCK_DB` | `data/authdock.db` | SQLite file; resolved to an absolute path in logs |
| `-no-dn-check` | `AUTH_DOCK_NO_DN_CHECK` | off | Skip the gateway domain check (debug only; `1`/`true`/`yes`/`on`) |
| `-version` | – | – | Print build information and exit |
| `-reset-admin-password` | – | – | New random admin password, printed once, exit |
| – | `AUTH_DOCK_REFRESH_TTL` | `720h` (30 days) | Lifetime of refresh tokens |

```sh
AUTH_DOCK_ADDR=127.0.0.1:8080 \
AUTH_DOCK_GATEWAY_ADDR=127.0.0.1:8081 \
AUTH_DOCK_DB=/var/lib/authdock/authdock.db \
AUTH_DOCK_REFRESH_TTL=168h \
  ./authdock
```

Everything else (gateway domain, upstream behaviour, theme) lives in the
database and is edited in 系统设置.

## Build and release pipeline

```mermaid
flowchart TD
    Ref["main / PR / manual branch / v* tag"] --> Guard["Ref validation and version"]
    Guard --> Test["Go tests + archive tests"]
    Guard --> Web["Node 24: npm ci, build"]
    Test --> Binary["CGO=0: Linux + Windows, amd64 + arm64"]
    Binary --> B["4 independent binary packages"]
    Web --> W["1 independent Web Dist tar.gz"]
    B --> Docker["Docker buildx: Linux amd64 + arm64"]
    W --> Docker
    Docker --> D["2 docker-loadable tar.gz archives"]
    B --> Retain["Actions artifacts"]
    W --> Retain
    D --> Retain
    Retain -->|v* tag push on main history| Verify["Verify 7 assets + SHA256SUMS"]
    Verify --> Release["Release notes + GitHub Release"]
```

All workflow JavaScript actions use the Node 24 runtime. The web job checks both HTML entries, the manifest, icons and worker before archiving.

Go version comes from `go.mod` and the Node runtime is 24. Go builds set
`CGO_ENABLED=0` and inject `main.version`, `main.commit`, and
`main.buildDate`. The admin React bundle is not compiled into the executable.
Web assets are built once in the same workflow; each Docker build extracts the
matching Linux archive and the common Web Dist. The web archive includes the portal worker and manifest.
Serve all portal paths on the same HTTPS origin. The browser calls relative
API URLs. Internal HTTP is suitable on loopback or an isolated trusted network.
Use TLS across untrusted networks. Keep the public gateway and the management
listener on separate origins.

The workflow publishes exactly seven assets (plus `SHA256SUMS.txt`) with the
following names, where VERSION is the tag (e.g. v1.2.3):

| Asset | Contents |
| --- | --- |
| AuthDock-VERSION-linux-amd64.tar.gz | `authdock`, mode 0755 |
| AuthDock-VERSION-linux-arm64.tar.gz | `authdock`, mode 0755 |
| AuthDock-VERSION-windows-amd64.zip | `authdock.exe` |
| AuthDock-VERSION-windows-arm64.zip | `authdock.exe` |
| AuthDock-VERSION-web-dist.tar.gz | `web/dist/index.html` + frontend assets |
| AuthDock-VERSION-docker-amd64.tar.gz | Linux amd64 Docker image archive |
| AuthDock-VERSION-docker-arm64.tar.gz | Linux arm64 Docker image archive |

Ordinary main,
pull request and branch-dispatch builds never publish a Release. Docker images
are exported as files, not pushed to a registry. No Demo/CD deployment is configured.
The release job checks exact filenames and archive layouts, then generates SHA256
checksums and merges `docs/release-notes/<tag>.md` with
`docs/release-notes/template.md`. Only the release job can write repository contents.
Before publishing, commit the version-specific notes to main. A tag push must
point to a commit reachable from main; manual dispatch cannot publish.

## Binary deployment

Download the platform archive and the matching Web Dist archive from one
release. Verify their SHA256 values against `SHA256SUMS.txt` (on Windows,
use `Get-FileHash` with SHA256). Extract them to one working directory:

```text
authdock-deployment/
├── authdock             # Linux; authdock.exe on Windows
├── web/
│   └── dist/
│       ├── index.html
│       ├── portal.html
│       ├── sw.js
│       ├── manifest.webmanifest
│       ├── icon-192.png
│       ├── icon-512.png
│       └── assets/
└── data/                # created on first startup
    └── authdock.db
```

Linux example:

```sh
tar -xzf AuthDock-v1.2.3-linux-amd64.tar.gz
tar -xzf AuthDock-v1.2.3-web-dist.tar.gz
./authdock
```

Windows PowerShell (amd64 shown):

```powershell
Expand-Archive AuthDock-v1.2.3-windows-amd64.zip -DestinationPath .
tar.exe -xzf AuthDock-v1.2.3-web-dist.tar.gz
.\authdock.exe
```

By default the UI and DB paths are relative to the current working directory.
A service manager should set its working directory explicitly or pass absolute
`-web-dist` and `-db` paths. Missing/empty frontend files fail startup before
opening the database. Version inspection and the password reset command work
without the UI. Keep the UI directory read-only to untrusted users and keep all
database files outside it.

## Docker deployment

The runtime image includes a CA trust store, the static Go binary and the external
Web Dist in `/app/web/dist`, and runs as UID/GID 10001. Use a named volume
for `/data` (for bind mounts ensure this UID/GID can write the directory).

```sh
docker load -i AuthDock-v1.2.3-docker-amd64.tar.gz
docker run -d --name authdock --restart unless-stopped \
  -p 127.0.0.1:8080:8080 -p 127.0.0.1:8081:8081 \
  -v authdock-data:/data authdock:v1.2.3-amd64
docker logs authdock
```

Use the arm64 image and tag on ARM64 hosts. Place Caddy or another trusted TLS
proxy in front of the gateway; keep management private. The initial admin
password appears in the container log, so restrict log access. To reset it, stop
the running container, then use the same image and volume with
`-reset-admin-password` as the command argument. The health endpoint is
`GET /healthz` on the management listener. CI is configured to load, check the architecture of, and start both images; the ARM build uses QEMU on the hosted runner.

## Upgrade and rollback

1. Back up the database with a consistent SQLite backup; keep credentials and
   backup files private. Stop the service before replacing files.
2. For a binary deployment, release the binary and the same-version Web Dist as
   a pair. Stage the new files in a separate directory and switch them together
   rather than overlaying old hashed assets. Never overwrite the data directory.
3. For a container deployment, load and select the new image while preserving
   the volume.
4. Restart, check `/healthz`, sign in to management, check the portal and a
   representative gate. For rollback restore the previous pair (or image);
   restore the database backup only if necessary and compatible with data changes.

The old embedded UI requires no migration of its own; an upgrade to the separated
layout needs the new Web Dist available at startup. No storage schema migration
is introduced by this change.

## Artifact retention

Actions keeps up to three builds across branches, tags and PRs, including the current build. Artifacts expire after 14 days at most. Release files are unaffected. The cleanup workflow runs when a build starts and finishes. It skips active builds and only deletes artifacts from completed runs of `build.yml`.
