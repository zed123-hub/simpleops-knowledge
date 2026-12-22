<div align="center">

<img src="frontend/src/assets/brand/logo.png" alt="" width="72" height="72">

# SimpleOps Knowledge

**给运维团队和 AI Agent 用的开源知识库：资料按环境分开存放，每条答案都能追到原文。**

[English](README.md) | **简体中文**

[![Release](https://img.shields.io/github/v/release/zed123-hub/simpleops-knowledge?include_prereleases)](https://github.com/zed123-hub/simpleops-knowledge/releases)
[![CI](https://github.com/zed123-hub/simpleops-knowledge/actions/workflows/ci.yml/badge.svg)](https://github.com/zed123-hub/simpleops-knowledge/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

[能力](#能力) · [架构](#架构) · [安全](#安全) · [快速开始](#快速开始) · [文档](#文档)

</div>

## 概述

项目的参数表、运维手册和故障复盘往往散落在共享盘、Git 仓库和各人的电脑里，生产和测试的资料混在一起。AI 助手来查时，分不清一份文档属于哪个环境，也不知道它是否仍然有效。对运维来说，一条过期的或者张冠李戴的操作说明，比没有说明更危险。

SimpleOps Knowledge 是一个装在你自己服务器上的服务，把这些资料集中起来，按项目和环境分开保存。人在网页上阅读和维护；AI Agent 通过 Model Context Protocol（MCP）检索，拿到的每一段内容都带着所属文档、版本、准确位置和核实状态。

它是 [SimpleOps Agent](https://github.com/zed123-hub/simpleops-agent) 的配套知识库，也可以单独使用，接入任何支持 MCP 的工具。

## 能力

### 每个环境一个库

- 每个环境有自己的环境库，每个项目另有一个通用库，存放对所有环境都适用的资料。在生产环境里检索，只会查到生产环境库和通用库。
- 每条结果都标明来自哪个库。两边说法不一致时以环境库为准：SimpleOps Agent 按这条规则回答，别的工具可以按结果里的库名自己判断。
- 一套平台可以服务多个项目和多个 Agent。访问令牌可以限定项目，持有它的一方查不到、打不开也改不了其他项目的资料。

### 每条答案都能追到原文

- 支持 Word、Excel、PowerPoint、PDF、draw.io、Visio、Markdown、CSV、代码、日志和图片，导入时保留结构：标题、页码、幻灯片、工作表和单元格区域，或者行号。图片和扫描版 PDF 要先配置图片理解模型才能导入。
- 原件和用于检索的文字一起保存。在 SimpleOps Agent 和网页上点开引用，会在原件里定位到对应的位置；其他 MCP 客户端拿到的是文档的链接，以及版本和准确位置。
- draw.io 和 Visio 图直接从文件里读出节点、连线和文字，不需要图片模型。

### 资料保持有效

- 每次上传和编辑都生成新版本，历史版本可以查看和恢复；引用始终对应当时的版本。
- 文档有负责人和核实周期。超过周期没有核实的，检索结果里会标为“可能过期”，直到有人确认，或者文档有了新版本。
- 一个文件夹可以跟随 Git 仓库里的一个目录。按计划或手动同步，只导入有变化的文件，同步来的文档在这里是只读的。

### 检索效果可以衡量

- 关键词检索和向量检索同时进行，结果合并后，如果配置了重排模型，再重新排序。
- 一个模型都不配，也可以只用关键词检索。
- 每个库可以维护一组真实的问题和应该命中的文档，对比关键词、向量、混合、混合加重排四种检索方式的命中率。要用到模型的方式，配置好对应的模型后才能参与对比。

### 任何 Agent 都能接

- 通过 Streamable HTTP 提供两个 MCP 工具：`search` 和 `fetch`。支持这种连接方式、能在请求头里带令牌的 MCP 客户端都可以使用。
- 接上 SimpleOps Agent 后，还会收到故障解决时生成的复盘草稿。草稿要经人审核发布，才能被检索到。

下面是网页上的检索结果，这套平台没有配置任何模型。Agent 拿到的是同样的内容：

![检索结果带着文档、章节、版本、行号、负责人和所属的库](docs/images/search.zh-CN.png)

## 架构

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/architecture.zh-CN.dark.svg">
  <img src="docs/images/architecture.zh-CN.light.svg" alt="SimpleOps Knowledge 的结构：资料来自上传、Git 仓库和 SimpleOps Agent，每个环境一个库，另有一个项目通用库，提供给网页、SimpleOps Agent 和任何 MCP 客户端。">
</picture>

| 部分 | 技术 |
| --- | --- |
| 后端 | Go、Gin、GORM |
| 网页 | Vue 3 和 TypeScript，编译进服务端程序 |
| 存储与检索 | PostgreSQL 15 及以上，加 [pgvector](https://github.com/pgvector/pgvector) 扩展 |
| 给 Agent 的接口 | Model Context Protocol（Streamable HTTP） |
| 模型（可选） | 向量、重排和图片理解模型，可以用厂商的，也可以在本地运行 |
| 安装包 | rpm、deb 和 tar.gz，支持 amd64 和 arm64 |

## 安全

- **导入时打码**：检测文档里的密码、密钥和令牌，默认打码（上传的人可以选择原样保留）。打过码的文档，原件只有运维和管理员能看，经 MCP 一律拿不到原件。检测依靠规则，不能代替你自己把关。
- **访问令牌**：只保存哈希，只在创建时显示一次，可以限定角色和项目，随时可以作废。
- **凭据**：模型的 API Key 加密保存，Git 令牌保存在只有服务能读的文件里。两者都不能从网页或接口读回来。
- **数据在你手里**：资料存在你自己的 PostgreSQL 里。只有配置了模型厂商，才会把文字和图片发送给它；使用本地模型时，数据不离开内网。

细节和已知的限制见 [SECURITY.md](SECURITY.md)。漏洞请按其中的说明私下报告。

## 快速开始

### 环境要求

- 一台 Linux 服务器（x86_64 或 arm64），内存 1 GB 以上
- PostgreSQL 15 及以上（字符集 UTF-8），装好 pgvector 扩展。要准备一个专用账号和归它所有的空库 `simpleops_knowledge`，并由超级用户在库里执行一次 `CREATE EXTENSION vector`。数据库和程序是分开的；建库和单机试用的命令见手册的[准备数据库](docs/manual/zh/install-upgrade.md#准备数据库)
- 模型都是可选的，以后可以在网页上配置

### 安装

> [!NOTE]
> 当前版本是预发布版 **v1.0.0-rc.7**。v1.0.0 正式发布之前，下面的命令都写明了版本号。

RHEL、Rocky Linux、AlmaLinux、openEuler：

```bash
sudo dnf install -y https://github.com/zed123-hub/simpleops-knowledge/releases/download/v1.0.0-rc.7/simpleops-knowledge-linux-amd64.rpm
sudo simpleops-knowledge-setup
```

Debian、Ubuntu：

```bash
curl -LO https://github.com/zed123-hub/simpleops-knowledge/releases/download/v1.0.0-rc.7/simpleops-knowledge-linux-amd64.deb
sudo apt install -y ./simpleops-knowledge-linux-amd64.deb
sudo simpleops-knowledge-setup
```

ARM 服务器请把 `amd64` 换成 `arm64`。其他带 systemd 的发行版，解压 `simpleops-knowledge-linux-amd64.tar.gz` 后，在解压出的目录里运行 `sudo bash deploy/install.sh`。中国大陆的服务器直接从 GitHub 下载可能很慢，也有服务器不能上外网的情况，做法见[网络受限时安装](docs/manual/zh/install-upgrade.md#网络受限时安装)。

### 第一次使用

1. 打开 `http://<服务器地址>:18900`，用用户名 `SimpleOps`、密码 `SimpleOps` 登录。从别的电脑打不开时，多半是服务器的防火墙没有放行 18900 端口，`simpleops-knowledge-setup` 会打印放行的命令。
2. 填写 PostgreSQL 的地址，测试连接并保存。程序会重启并建好表，几秒后回到登录页，再登录一次。
3. 在“项目和库”里建好你的项目和环境，然后上传第一批资料。

> [!WARNING]
> 默认密码是公开的。放入真实资料之前请先修改；别的电脑也要访问时请使用 HTTPS：在 `config.yaml` 里设置 `server.tls`，或者放在反向代理后面。

### 接入 Agent

- **SimpleOps Agent**：在这里的“设定 › 接口令牌”新建一个令牌，然后在 Agent 的“设定 › 知识库”里填写地址和令牌。如果同一台服务器上已经装好了 Agent，第一次运行 `simpleops-knowledge-setup` 时就给出数据库地址，它会自动完成这一步（见[用命令一次装完](docs/manual/zh/install-upgrade.md#用命令一次装完)）。SimpleOps Knowledge v1.0.0-rc.7 与 SimpleOps Agent v1.0.0-rc.20 配套测试过。
- **其他 MCP 客户端**：连接 `http://<服务器地址>:18900/mcp`，请求头带上 `Authorization: Bearer <令牌>`。

两种接法都写在[接入 SimpleOps Agent 和别的工具](docs/manual/zh/connect.md)里。

## 项目状态

SimpleOps Knowledge 处于 v1.0 的候选发布阶段，已经在 Linux x86_64 上验证过。Git 同步已经用 GitHub 上的仓库实际使用过；GitLab、Gitea 和本地模型目前只用模拟服务测试过，欢迎反馈实际使用情况。

## 文档

| 文档 | 内容 |
| --- | --- |
| [使用知识库平台](docs/manual/zh/knowledge.md) | 分库、上传、版本、Git 同步和检索 |
| [接入 SimpleOps Agent 和别的工具](docs/manual/zh/connect.md) | 接口令牌、MCP、一套平台给多个 Agent 共用 |
| [安装、升级与备份](docs/manual/zh/install-upgrade.md) | 数据库、安装包、HTTPS、离线安装 |
| [更新说明](CHANGELOG.md) | 每个版本的变化 |

## 参与贡献

问题和建议请提 [Issue](https://github.com/zed123-hub/simpleops-knowledge/issues)，中文英文都可以。提交 Pull Request 之前请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 许可证

[Apache License 2.0](LICENSE)
