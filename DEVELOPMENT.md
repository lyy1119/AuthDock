# AuthDock 开发指南

部署、备份和首次运行见 [README](README.md)。本文件为开发入口，规范源自 ProjectTemplates。

## 项目地图

| 开发任务 | 先读 |
| --- | --- |
| 模块、依赖方向、运行时边界 | [架构与源码索引](docs/architecture/overview.md) |
| 认证、权限、令牌 | [认证](docs/architecture/authentication.md) |
| 网关路由、上游、转发 | [网关](docs/architecture/gateway.md) |
| 接口与前端 | [API](docs/architecture/api.md) · [门户与管理界面](docs/architecture/management-ui.md) |
| SQLite 数据、迁移 | [数据模型](docs/architecture/storage.md) |
| 构建、发布、部署与恢复 | [发布与部署](docs/architecture/deployment.md) |
| 抽象、职责、依赖决策 | [设计原则](docs/development/principles.md) |
| 文件组织、测试、提交 | [源码组织与维护](docs/development/coding-standards.md) |
| Agent 工作方式 | [AGENTS](AGENTS.md) |

## 从源码运行

Go 版本见 `go.mod`；Node.js 24、npm；Python 3.10+（CI 使用 3.12）。
Docker 和 Buildx 仅用于镜像构建。Linux/Windows amd64/arm64
均为纯 Go 交叉编译，不需要 C 工具链。

```sh
make build
./bin/authdock -db bin/dev.db
```

Windows 原生编译可直接使用 `CGO_ENABLED=0` 对应的 PowerShell 环境变量
再运行 `go build -o authdock.exe .`，并在 web 目录执行 `npm ci`、
`npm run build`。从项目根目录启动程序，或指定 Web Dist 和 DB 的绝对路径。

`make run` 构建 Web Dist 并通过 `go run .` 启动后端；
开发前端时另开终端运行 `cd web && npm run dev`。
Vite 将 API、登录及健康请求代理至 127.0.0.1:8080。

```sh
make build-backend     # 只编译当前平台（无需 Node 或 Web Dist）
make build-all         # Linux/Windows amd64 + arm64，输出 bin/<os>/<arch>/
make web               # 生成 web/dist
make release-artifacts # 本地生成四种二进制归档和独立 Web Dist
make docker-build ARCH=amd64
make docker-archives   # 双架构 Docker tar.gz，需 Buildx 和对应平台支持
```

## 验证与发布

```sh
make test      # CGO_ENABLED=0 go test + Python 打包测试
make vet
make fmt-check
make web-check
make ci        # Go 检查、前端构建与四平台交叉编译
```

- Go 测试使用独立 SQLite 文件与内存 SPA 测试资源，不依赖真实 Web Dist。
- 修复缺陷前尽量复现并补回归；涉及权限、接口与存储时核对兼容性。
- 修改运行行为同步 README；结构与数据流变化同步专题，标明核实日期。
- 正式发布前添加 `docs/release-notes/vX.Y.Z.md`，随代码合入 main；只在明确授权后推送发布标签。
- GitHub Actions 自动测试、归档并根据标签发布；没有配置 Demo/CD 或镜像仓库推送。

## 已知边界

门户与管理端共用 React 和 Ant Design，通过不同监听器选择认证接口。
门户联调请构建 Web Dist 后访问网关端口。Service Worker 仅在门户注册，离线时提供重试页。上游服务需要独立
部署并限制直接访问。前后端版本应同步更新，数据库需独立备份。
