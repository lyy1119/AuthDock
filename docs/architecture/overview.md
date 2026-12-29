# 系统架构与源码索引

[开发指南](../../DEVELOPMENT.md) · [维护规范](../development/coding-standards.md)

最近核实：2026-12-28

## 运行时边界

```mermaid
flowchart TD
    Browser["浏览器 / 原生客户端"] --> TLS["Caddy / TLS"]
    TLS --> Gateway["Gateway :8081"]
    Browser --> Admin["Management :8080（私有）"]
    Gateway --> Portal["Portal / API"]
    Gateway --> Proxy["鉴权后反向代理"]
    Proxy --> Upstream["独立原子服务"]
    Admin --> UI["web/dist 管理 SPA"]
    Admin --> Auth["认证 / 管理 API"]
    Portal --> Store["SQLite：账户、会话、Gate、设置"]
    Auth --> Store
    Proxy --> Store
```

AuthDock 集中管理鉴权与转发，上游服务保持独立。当前网关支持子域名与路径前缀路由、普通账户 Portal 与管理员后台分离；外部 TLS 由代理终止。两个登录页和门户使用 [React 门户入口](../../web/src/portal/main.tsx)，与管理界面一起打包。点击服务后由 [Workspace](../../web/src/portal/Workspace.tsx) 根据会话中的服务 ID 打开[服务页面](management-ui.md#service-view-2026-12-29)。门户独立注册 [Service Worker](../../web/public/sw.js)。独立二进制和 Web Dist 需版本配套。

## 源码地图

| 修改目标 | 源码入口 | 对应专题 |
| --- | --- | --- |
| 进程、参数、监听器 | [main.go](../../main.go) | [部署](deployment.md) |
| 认证、登录、令牌、限流 | [auth.go](../../internal/httpapi/auth.go), [session.go](../../internal/httpapi/session.go), [passwd](../../internal/passwd) | [认证](authentication.md) |
| Portal 与网关 | [portal.go](../../internal/httpapi/portal.go), [preferences.go](../../internal/httpapi/preferences.go), [gateway.go](../../internal/httpapi/gateway.go), [gate.go](../../internal/store/gate.go) | [网关](gateway.md) |
| Admin 管理 API | [server.go](../../internal/httpapi/server.go), [admin.go](../../internal/httpapi/admin.go) | [API](api.md) |
| 门户设置、管理界面、SPA 服务 | [web](../../web), [webui.go](../../internal/webui/webui.go) | [管理界面](management-ui.md) |
| SQLite、迁移、生命周期 | [store](../../internal/store), [migrations.go](../../internal/store/migrations.go) | [数据](storage.md) |
| CI/CD 与发布 | [build.yml](../../.github/workflows/build.yml), [scripts/ci](../../scripts/ci), [Dockerfile](../../Dockerfile) | [发布与部署](deployment.md) |
| 运行维护 | [main.go](../../main.go) | [排查与操作](operations.md) |

各 Go 模块的回归测试位于同目录的 `*_test.go`。打包测试位于 `scripts/ci/tests`。业务规则的维护位置以源码及上述专题为准。

Per-route CSP settings are stored in [schema v8](storage.md) and applied to [gateway responses](gateway.md#upstream-csp).
