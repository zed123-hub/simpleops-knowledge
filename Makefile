# SimpleOps Knowledge（知识库平台）常用命令。在项目根目录执行 make <目标>。
#
#   make test      运行后端测试（需要 PostgreSQL + pgvector：设置 SIMPLEOPS_TEST_DATABASE_URL，见 internal/storage/storagetest）
#   make lint      后端代码检查（要先装 golangci-lint，版本和 .github/workflows/ci.yml 里写的一致）
#   make build     打包前端并编译后端（当前系统）：bin/simpleops-knowledge，网页编在程序里
#   make dev       本机开发：启动后端；前端另开终端执行 make web-dev（http://127.0.0.1:5174）
#   make package   试打 Linux 安装包（tar.gz、rpm、deb）到 dist/，需要先装 GoReleaser
#   make tar VERSION=v1.2.3   不用 GoReleaser 打一个 tar.gz（linux/amd64），内部测试部署用

.PHONY: test lint build backend web web-dev dev package tar clean

test:
	cd backend && go vet ./... && go test ./...

lint:
	cd backend && golangci-lint run ./...

# 发布用的编译选项（.goreleaser.yaml 里写的一样）：
# timetzdata 把时区数据编进程序；nomsgpack 不带 Gin 的 MessagePack 编解码（没有接口用它），程序小 6 MB。
RELEASE_TAGS = timetzdata,nomsgpack

backend:
	cd backend && go build -tags $(RELEASE_TAGS) -o ../bin/simpleops-knowledge ./cmd/simpleops-knowledge

# 打包前端，再复制到后端：frontend/dist → internal/kbwebui/dist（编进 simpleops-knowledge）。占位文件 .gitkeep 留着。
web:
	cd frontend && npm ci --no-audit --no-fund && npm run build
	find backend/internal/kbwebui/dist -mindepth 1 ! -name .gitkeep -delete
	cp -r frontend/dist/. backend/internal/kbwebui/dist/

build: web backend

# 本机开发：cp configs/knowledge.example.yaml configs/knowledge.yaml（按实际修改），
# 再准备一个装了 pgvector 的 PostgreSQL，连接串写进配置里的 database.url（或第一次打开网页时在“连接数据库”页填）。
dev: backend
	./bin/simpleops-knowledge -config configs/knowledge.yaml

web-dev:
	cd frontend && npm run dev

# 试打安装包（tar.gz、rpm、deb，amd64 和 arm64），不发布。需要先装 GoReleaser：https://goreleaser.com/install/
# 正式发布不在本机打：推一个 v1.2.3 这样的标签，由 .github/workflows/release.yml 构建并挂到 GitHub Releases。
package:
	goreleaser release --snapshot --clean --skip=publish
	@echo "安装包在 dist/ 下"

# tar.gz 的内容和 GoReleaser 打出来的一样（程序在最上层，deploy/install.sh 认这个位置）。
VERSION ?= dev
GOFLAGS_TAR = -trimpath -tags $(RELEASE_TAGS)
MOD = github.com/zed123-hub/simpleops-knowledge/internal
tar: web
	rm -rf dist/tar && mkdir -p dist/tar/simpleops-knowledge-linux-amd64
	cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(GOFLAGS_TAR) -ldflags "-s -w -X $(MOD)/kbapp.Version=$(VERSION)" \
		-o ../dist/tar/simpleops-knowledge-linux-amd64/simpleops-knowledge ./cmd/simpleops-knowledge
	K=dist/tar/simpleops-knowledge-linux-amd64; mkdir -p $$K/deploy $$K/configs $$K/docs \
		&& cp deploy/*.sh deploy/*.service deploy/simpleops-knowledge-setup $$K/deploy/ \
		&& cp -r docs/manual $$K/docs/ \
		&& cp configs/knowledge.default.yaml $$K/configs/ \
		&& cp LICENSE NOTICE THIRD_PARTY_LICENSES README.md README.zh-CN.md CHANGELOG.md $$K/
	cd dist/tar && tar czf simpleops-knowledge-linux-amd64.tar.gz simpleops-knowledge-linux-amd64 && sha256sum *.tar.gz
	@echo "安装包在 dist/tar/ 下"

clean:
	rm -rf bin dist frontend/dist
	find backend/internal/kbwebui/dist -mindepth 1 ! -name .gitkeep -delete
