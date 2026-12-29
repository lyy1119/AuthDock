# Management UI

[Development](../../DEVELOPMENT.md) · [Architecture index](overview.md)

Last reviewed: 2026-12-28

## Management UI

Served at `/admin/` (React 19 + Ant Design, routes in the URL hash so the server
only ever serves one shell):

| Page | What it does |
| ---- | ------------ |
| 用户管理 | Accounts with an inline password field, a role select, a per-row save button, create dialog and delete. The signed-in account is marked and cannot delete itself; demoting yourself signs you out. |
| 网关设置 | One row per gate: 名称, 目标 (`https://[<prefix>.]<domain>/<suffix>`, edited inline), 源, 作用域 (global or one account), save and delete, plus a create dialog. |
| 系统设置 | Gateway domain, upstream Host mode, upstream certificate check, and 界面配色 (亮色 / 暗色 / 自动). |

## User portal and login

Vite builds two React 19 + Ant Design entries in the same Web Dist.
`index.html` is the management application. Go renders `portal.html` with
the listener mode and the configured theme. The management login uses
`api/auth/login`, while the gateway uses `api/login` and restores the user
from `api/session`. The portal only follows server-validated login redirects.

The [profile page](../../web/src/portal/Profile.tsx) at `#/me` uses a side
navigation on desktop and horizontal tabs on mobile. 账号 shows expiry and
logout. 外观 saves the accent to the account and display mode to the device
(default inherits the server theme). Management and its login use blue.
分类 manages ordered names and assignments by gate ID. Renames keep assignments.
Deleting a category returns its services to 未分类. The launcher hides empty
groups and searches visible services by name and URL. Scope controls access
independently of category.

Only the portal registers the native Service Worker in a secure context.
Its scope is relative to the portal. It handles GET navigations to the home
and login pages, falling back to a static retry response on network failure.
It does not cache pages, tokens or API responses. Service subdomains have
their own origins. See [deployment](deployment.md) for upgrade requirements.

## Service view (2026-12-29)

Tiles and single-result search open the authorized URL directly. Old
`#/service/<id>` links are resolved against the current session. No iframe
is created. The [return control](../../web/public/assets/authdock-return.js)
uses Shadow DOM, pointer capture and a keyboard-accessible button. Its edge
and relative height are saved in local storage on the portal origin. Storage
is optional. Direct visits to gateway path mounts also get the control.
Subdomains use native browser navigation.
