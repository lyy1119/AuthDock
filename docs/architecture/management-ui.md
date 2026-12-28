# Management UI

[Development](../../DEVELOPMENT.md) · [Architecture index](overview.md)

Last reviewed: 2026-12-28

## Management UI

Served at `/admin/` (React 19 + Ant Design, routes in the URL hash so the server
only ever serves one shell):

| Page | What it does |
| ---- | ------------ |
| 用户管理 | Accounts with an inline password field, a role select, a per-row save button, create dialog and delete. The signed-in account is marked and cannot delete itself; demoting yourself signs you out. |
| 网关设置 | One row per gate: 名称, 目标 (`https://<prefix>.<domain>/<suffix>`, edited inline), 源, 作用域 (global or one account), save and delete, plus a create dialog. |
| 系统设置 | Gateway domain, upstream Host mode, upstream certificate check, and 界面配色 (亮色 / 暗色 / 自动). |

The theme applies to the management UI, the login page, the portal and the
gateway's own error pages; 「自动」 follows the operating system (`auto` is done
in CSS for the server-rendered pages and with `prefers-color-scheme` plus a
cached value in the SPA, so a reload does not flash the wrong palette).

The UI is an independent Vite bundle in `web/dist/`, served by Go from the configured directory under `/admin/`. Server-rendered login and portal templates remain embedded as backend implementation files. The admin session check and asset cache policy are unchanged; index documents are no-cache and hashed assets immutable. See [deployment](deployment.md) for the matching version and upgrade procedure.
