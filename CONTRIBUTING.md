# 参与贡献

> **In English:** issues and pull requests in English are welcome. This guide is in Chinese; the essentials are: open an issue before larger changes, run `make test`, `make lint` and `npm run build` (in `frontend/`) before you submit, never include real addresses, accounts or keys, and report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).

谢谢你愿意花时间。这个项目的理念是 **Simple**：拿到就能用，代码和结构让人一看就懂。提交改动时请也按这个标准来。

## 先聊再写

- 发现问题：先搜一下 Issue 里有没有，再按模板提。安全问题不要发 Issue，走 [SECURITY.md](SECURITY.md)。
- 想加功能或改设计：先开一个 Issue 说清楚要解决什么问题，免得写完了方向不对。
- 小修小补（错别字、文档、明显的 bug）可以直接发 PR。

## 准备开发环境

需要 Go 1.26 以上、Node.js 20.19 以上，以及一个装了 pgvector 的 PostgreSQL（15 以上）。数据库用容器最省事，这个镜像自带 pgvector：

```bash
docker run -d --name simpleops-kb-dev -p 127.0.0.1:15432:5432 \
  -e POSTGRES_USER=simpleops -e POSTGRES_DB=simpleops_knowledge -e POSTGRES_PASSWORD=dev \
  pgvector/pgvector:0.8.7-pg18
# 这个账号是超级用户，程序会自己启用 pgvector 扩展
export SIMPLEOPS_KNOWLEDGE_DATABASE_URL='postgres://simpleops:dev@127.0.0.1:15432/simpleops_knowledge?sslmode=disable'
```

跑起来：

```bash
cp configs/knowledge.example.yaml configs/knowledge.yaml
make dev        # 后端，http://127.0.0.1:18900
make web-dev    # 另开一个终端：前端开发服务器 http://127.0.0.1:5174（接口转给 18900）
```

不设数据库地址也能启动：程序停在“连接数据库”页，用默认管理员 SimpleOps / SimpleOps 登录后在网页上填。想试这一步就别设上面的环境变量。

## 跑测试

```bash
SIMPLEOPS_TEST_DATABASE_URL="$SIMPLEOPS_KNOWLEDGE_DATABASE_URL" make test   # 后端：go vet + go test
cd frontend && npm ci && npm run build                                  # 前端：翻译检查 + 类型检查 + 构建
```

- 后端每个测试建自己的 schema，跑完删掉，不会弄脏开发库。不设 `SIMPLEOPS_TEST_DATABASE_URL` 时，用到数据库的测试会跳过，所以提 PR 前请设上再跑一遍。
- 界面文字有中英两套。加了中文文字就要在 `frontend/src/locales/en.ts` 里补英文，否则 `npm run build` 的翻译检查不过。
- README 有中英两份：`README.md`（英文，默认显示）和 `README.zh-CN.md`。改了一份，另一份也要改；安装命令里的版本号每次发版一起换，发版的流水线会检查。
- 每个 PR 都会由 GitHub Actions 再跑一遍这些检查，另外还有代码检查和数据竞争检测（见 `.github/workflows/ci.yml`）。本机跑同样的：`make lint`（要先装 [golangci-lint](https://github.com/golangci/golangci-lint/releases)，版本和 `ci.yml` 里写的一致；例外写进 `backend/.golangci.yml` 并注明原因）和 `cd backend && go test -race ./...`。

## 代码约定

- **注释写“为什么”**。读代码的人看得出这行在做什么，看不出为什么这样做。注释用中文，写给第一次读这段代码的人。
- Go 代码用 `gofmt` 格式化，`go vet` 不能有告警。包都放在 `backend/internal/` 下，一个包只做一件事。
- 报错信息写给使用者看：发生了什么、怎么改，不要只抛一个内部错误。
- 表结构变更只加新的迁移脚本（`backend/internal/storage/migrations/`），已经发布的脚本不能改。
- 不要提交真实的地址、账号、密钥。示例地址用文档专用网段 `192.0.2.0/24`，示例域名用 `example.com`。
- 加了或升级了依赖，重新生成第三方许可清单并一起提交：`cd backend && go run ./internal/tools/licenses`（要先在 `frontend` 里 `npm ci`）。新依赖请选 MIT、BSD、Apache-2.0 这类宽松许可证的。
- **和 SimpleOps Agent 共有的代码，两边一起改。** 两个仓库是从一个程序拆出来的，账号、数据库、任务队列、文件解析、界面组件等 120 来个文件两边各有一份，记在 `backend/internal/tools/sharedfiles/shared.txt`。改了其中一个，`go test ./...` 会失败并列出是哪个文件：先看另一个仓库的同名文件要不要做同样的修改，再运行 `cd backend && go run ./internal/tools/sharedfiles -update`，把 `shared.txt` 一起提交。两个仓库都在手边时，加 `-other <另一个仓库的目录>` 能列出两边现在差在哪。
- 程序和数据库是分开的：不要在程序或安装脚本里装数据库、改数据库服务器的配置。程序只用管理员给的账号建自己的库和表。

## 对外接口

[SimpleOps Agent](https://github.com/zed123-hub/simpleops-agent) 经接口令牌调用这里的 `/api/v1` 和 `/mcp`。它用到的接口和字段写在 `contract/knowledge-api.json`，说明见 `contract/README.md`。

- 两个仓库各放一份 `contract/`，内容完全一样；各自的 `contract_test` 核对代码和它一致。
- 改了这些接口或字段，两边一起改、一起发版，PR 里写清楚 Agent 那边要改什么。
- MCP 的 `search`、`fetch` 是通用工具，别的工具也在用：只加字段，不改、不删已有字段。

## 提交和 PR

- 一个 PR 只做一件事。提交说明写清“改了什么、为什么”，例如 `Git 同步：跳过超过 50MB 的文件时写明原因`。
- PR 描述按模板填：解决的问题、怎么验证的、有没有界面变化（有就贴截图）。
- 用户看得到的变化，请在 `CHANGELOG.md` 的“未发布”一节加一行。
- 你提交的内容按本仓库的 [Apache License 2.0](LICENSE) 授权，不需要另外签协议。

## 版本是怎么发的

- 对外版本号按 `v主.次.修` 走，和 SimpleOps Agent 的版本号分开，只改了一边时另一边不发新版本。改了两边之间的接口时两边都发，Agent 的更新说明里写明配哪个知识库平台版本。
- 公开仓库的 `main` 在每次发版时更新，两次发版之间合并的 PR 会带进下一个版本，并写进更新说明、署上你的名字。
- 每个版本都有 rpm、deb、tar 包，挂在 GitHub Releases 上。
