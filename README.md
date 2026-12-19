<div align="center">

# SimpleOps Knowledge

**给运维 AI 用的项目知识库：按环境存资料，回答能追到原文**

[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)
[![CI](https://github.com/zed123-hub/simpleops-knowledge/actions/workflows/ci.yml/badge.svg)](https://github.com/zed123-hub/simpleops-knowledge/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zed123-hub/simpleops-knowledge?include_prereleases)](https://github.com/zed123-hub/simpleops-knowledge/releases)

</div>

## 为什么需要它

项目的参数表、预案和复盘散在共享盘、Git 和各人的电脑里，生产和测试的资料混在一起。
让 AI 来查时，它分不清哪份是哪个环境的、是不是最新的，答出来也说不清依据是哪一版的哪一段。
资料一旦过期或说错，比没有资料更危险。

## SimpleOps Knowledge 怎么做

**1. 按项目和环境分库。**
每个环境一个环境库，项目通用的资料放通用库；查生产只查生产的库和通用库，查不到别的环境。

**2. 回答能追到原文。**
Word、Excel、PDF、PPT、draw.io、Visio、图片都能导入，检索结果精确到第几版、哪一页、哪一行；文档有负责人和核实周期，过期了会提醒。设计书放在 Git 上的，可以让一个文件夹跟着仓库自动同步。

**3. 自己部署，谁都能接。**
装在你自己的服务器上，资料存在你自己的 PostgreSQL 里。对外提供 MCP（`search`、`fetch`），[SimpleOps Agent](https://github.com/zed123-hub/simpleops-agent) 和别的 AI 工具都能接；不配模型也能用关键词检索，要完全不出内网就接本地模型。

## 它做了什么

1. 把《数据库主库切换手册.docx》传进“生产环境”的环境库，把架构图 `topology.drawio` 传进项目通用库。
2. SimpleOps Agent 在生产环境里被问到“主库挂了怎么切”，经 MCP 查到手册第 3 版的“切换步骤”一节和拓扑图里主从两台机器的连线。
3. Agent 的答复底部列出这两条来源，点开在右侧看到原件，并跳到引用的那一段；手册超过核实周期没人确认时，答复会提醒“可能过期，涉及操作先和负责人确认”。

## 快速开始

### 需要什么

- 一台 Linux 服务器（x86_64），内存 1GB 以上。
- 一个 PostgreSQL（15 以上，字符集 UTF8），装好 pgvector 扩展，和一个专属账号。**程序和数据库是分开的**：安装时不装数据库，装好后在网页上填数据库地址。单机试用就先在这台机器上装一个，命令见[准备数据库](docs/manual/zh/install-upgrade.md#准备数据库)。
- 向量模型、重排模型、图片理解模型都是可选的，以后在网页上配。

### 安装

> **现在只有预发布版本 v1.0.0-rc.5。** 正式版 v1.0.0 发布之前，下面命令里的 `latest/download` 要换成 `download/v1.0.0-rc.5`。从 rc.5 起版本号和 SimpleOps Agent 分开走，Agent 的[更新说明](https://github.com/zed123-hub/simpleops-agent/blob/main/CHANGELOG.md)里写明每个 Agent 版本配哪个知识库版本（现在是 Agent v1.0.0-rc.9 配知识库 v1.0.0-rc.5）。

RHEL、Rocky、AlmaLinux、openEuler 等：

```bash
sudo dnf install -y https://github.com/zed123-hub/simpleops-knowledge/releases/latest/download/simpleops-knowledge-linux-amd64.rpm
sudo simpleops-knowledge-setup
```

Debian、Ubuntu：

```bash
curl -LO https://github.com/zed123-hub/simpleops-knowledge/releases/latest/download/simpleops-knowledge-linux-amd64.deb
sudo apt install -y ./simpleops-knowledge-linux-amd64.deb
sudo simpleops-knowledge-setup
```

`simpleops-knowledge-setup` 不提问，启动服务后打印出网址。ARM 服务器把文件名里的 `amd64` 换成 `arm64`；其他发行版用 `.tar.gz`，解压后运行 `sudo bash deploy/install.sh`。

用浏览器打开打印出来的网址（默认是 `http://<服务器地址>:18900`），用默认管理员 `SimpleOps` / `SimpleOps` 登录，第一页“连接数据库”填好地址、测试、保存，程序重启后再登录一次就能上传资料了。要接到 SimpleOps Agent，见[接入 SimpleOps Agent 和别的工具](docs/manual/zh/connect.md)。

> 默认密码是公开的。试用可以不改，放到真实环境之前请先在左下角头像菜单里改掉。其他注意事项见 [SECURITY.md](SECURITY.md)。

[使用手册](docs/manual/zh/index.md) · [安装、升级与备份](docs/manual/zh/install-upgrade.md) · [更新说明](CHANGELOG.md)

## 目前的状态

v1.0 是第一个公开版本，在 Linux x86_64 上验证过。从 Git 仓库同步和接本地模型（Ollama、vLLM 等）开发时只用模拟服务测过，还没有在真实环境里充分验证，遇到问题请提 Issue。

程序自己只提供 HTTP，需要 HTTPS 时请放在 Nginx、Caddy 等反向代理后面，配置见[配 HTTPS](docs/manual/zh/install-upgrade.md#配-https)。

## 参与

问题和建议请提 [Issue](https://github.com/zed123-hub/simpleops-knowledge/issues)，想改代码先看 [CONTRIBUTING.md](CONTRIBUTING.md)。安全问题请按 [SECURITY.md](SECURITY.md) 走私密报告。

## 许可证

[Apache License 2.0](LICENSE)
