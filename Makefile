# Independent Go binaries, Vite bundle and image archives.
.DEFAULT_GOAL := help

APP := authdock
PROJECT_NAME := AuthDock
BIN_DIR ?= bin
RELEASE_DIR ?= dist
DB_FILE ?= data/authdock.db
GO ?= go
GOFMT ?= gofmt
NPM ?= npm
PYTHON ?= python3
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
GOFLAGS ?=
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(BUILD_DATE)
HOST_OS := $(shell $(GO) env GOOS 2>/dev/null)
HOST_EXT := $(if $(filter windows,$(HOST_OS)),.exe,)
IMAGE ?= authdock
IMAGE_TAG ?= $(VERSION)
ARCH ?= amd64

.PHONY: help version web-install web web-check dev build build-backend build-linux build-windows build-all \
        build-linux-amd64 build-linux-arm64 build-windows-amd64 build-windows-arm64 \
        run reset-password clean clean-web fmt fmt-check vet tidy test test-race ci \
        docker-build docker-archives release-artifacts release

help: ## 显示可用命令
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_.-]+:.*## / {printf "  %-25s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

version: ## 打印版本信息
	@echo "$(VERSION) (commit $(COMMIT), built $(BUILD_DATE))"

web-install: ## 安装前端锁定依赖（Node.js 24）
	cd web && $(NPM) ci --no-audit --no-fund

web: web-install ## 构建独立的 web/dist
	cd web && $(NPM) run build

web-check: web-install ## TypeScript 类型检查
	cd web && $(NPM) run typecheck

dev: ## 提示本地开发命令
	@echo '终端一: make run (127.0.0.1:8080)'
	@echo '终端二: cd web && npm run dev (127.0.0.1:5173)'

build: web build-backend ## 构建本机可执行文件及独立 Web Dist

build-backend: ## 仅编译本机 Go 二进制，不需要 Node 或 Web Dist
	mkdir -p "$(BIN_DIR)"
	CGO_ENABLED=0 $(GO) build $(GOFLAGS) -trimpath -ldflags '$(LDFLAGS)' -o "$(BIN_DIR)/$(APP)$(HOST_EXT)" .

define build_target
build-$(1)-$(2):
	mkdir -p "$(BIN_DIR)/$(1)/$(2)"
	CGO_ENABLED=0 GOOS=$(1) GOARCH=$(2) $(GO) build $(GOFLAGS) -trimpath -ldflags '$(LDFLAGS)' -o "$(BIN_DIR)/$(1)/$(2)/$(APP)$(3)" .
endef
$(eval $(call build_target,linux,amd64,))
$(eval $(call build_target,linux,arm64,))
$(eval $(call build_target,windows,amd64,.exe))
$(eval $(call build_target,windows,arm64,.exe))

build-linux: build-linux-amd64 build-linux-arm64 ## Linux amd64/arm64 纯 Go 二进制
build-windows: build-windows-amd64 build-windows-arm64 ## Windows amd64/arm64 纯 Go 二进制
build-all: build-linux build-windows ## 交叉编译四平台二进制（不构建前端）

run: web ## 前台运行开发服务器（bin/dev.db）
	$(GO) run . -addr 127.0.0.1:8080 -db "$(BIN_DIR)/dev.db"

reset-password: ## 重置 admin 密码（不需要 Web Dist）
	$(GO) run . -reset-admin-password -db "$(DB_FILE)"

clean: ## 清理本地二进制及发布产物
	rm -rf "$(BIN_DIR)" "$(RELEASE_DIR)"

clean-web: ## 清理 Web Dist 与前端依赖
	rm -rf web/dist web/node_modules

fmt: ## 格式化 Go 源码
	$(GO) fmt ./...

fmt-check: ## Go 格式检查
	@test -z "$$($(GOFMT) -l .)" || { $(GOFMT) -l .; exit 1; }

vet: ## Go 静态检查
	CGO_ENABLED=0 $(GO) vet ./...

tidy: ## 整理 Go 依赖
	$(GO) mod tidy

test: ## Go 单元测试及 CI 打包测试
	CGO_ENABLED=0 $(GO) test ./...
	$(PYTHON) -m unittest discover -s scripts/ci/tests -v

test-race: ## Go race detector（需要 C 工具链）
	CGO_ENABLED=1 $(GO) test -race ./...

ci: fmt-check vet test web build-all ## 本地检查、Web 构建、四平台交叉编译

docker-build: web build-linux-$(ARCH) ## 构建并加载指定架构镜像（ARCH=amd64/arm64）
	docker buildx build --platform linux/$(ARCH) -t "$(IMAGE):$(IMAGE_TAG)-$(ARCH)" --load .

release-artifacts: web build-all ## 独立归档四种二进制和 Web Dist
	mkdir -p "$(RELEASE_DIR)/$(VERSION)"
	@set -e; for arch in amd64 arm64; do \
		$(PYTHON) scripts/ci/package.py --binary "$(BIN_DIR)/linux/$$arch/$(APP)" --dest "$(RELEASE_DIR)/$(VERSION)" --stem "$(PROJECT_NAME)-$(VERSION)-linux-$$arch" --os linux; \
		$(PYTHON) scripts/ci/package.py --binary "$(BIN_DIR)/windows/$$arch/$(APP).exe" --dest "$(RELEASE_DIR)/$(VERSION)" --stem "$(PROJECT_NAME)-$(VERSION)-windows-$$arch" --os windows; \
	done
	$(PYTHON) scripts/ci/package.py --web web/dist --dest "$(RELEASE_DIR)/$(VERSION)" --stem "$(PROJECT_NAME)-$(VERSION)-web-dist"

docker-archives: web build-linux ## 导出独立 amd64/arm64 Docker 镜像 tar.gz
	mkdir -p "$(RELEASE_DIR)/$(VERSION)"
	@set -e; for arch in amd64 arm64; do \
		docker buildx build --platform "linux/$$arch" -t "$(IMAGE):$(IMAGE_TAG)-$$arch" --output "type=docker,dest=$(RELEASE_DIR)/$(VERSION)/image-$$arch.tar" .; \
		gzip -f "$(RELEASE_DIR)/$(VERSION)/image-$$arch.tar"; \
		mv "$(RELEASE_DIR)/$(VERSION)/image-$$arch.tar.gz" "$(RELEASE_DIR)/$(VERSION)/$(PROJECT_NAME)-$(VERSION)-docker-$$arch.tar.gz"; \
	done

release: ## 正式发布由 main 上的 v* 标签 push 触发，不在本地发版
	@echo '先提交 docs/release-notes/vX.Y.Z.md；仅在确认发布后推送标签。'
