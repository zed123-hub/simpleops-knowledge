<div align="center">

<img src="frontend/src/assets/brand/logo.png" alt="" width="72" height="72">

# SimpleOps Knowledge

**An open-source knowledge base for operations teams and their AI agents: documents kept separately for each environment, every answer traceable to the original.**

**English** | [简体中文](README.zh-CN.md)

[![Release](https://img.shields.io/github/v/release/zed123-hub/simpleops-knowledge?include_prereleases)](https://github.com/zed123-hub/simpleops-knowledge/releases)
[![CI](https://github.com/zed123-hub/simpleops-knowledge/actions/workflows/ci.yml/badge.svg)](https://github.com/zed123-hub/simpleops-knowledge/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

[Capabilities](#capabilities) · [Architecture](#architecture) · [Security](#security) · [Quick start](#quick-start) · [Documentation](#documentation)

</div>

## Overview

Parameter sheets, runbooks and post-mortems tend to be spread over shared drives, Git repositories and personal computers, with production and test documents side by side. An AI assistant that searches them cannot tell which environment a document belongs to or whether it is still current. In operations, an outdated or misattributed instruction is worse than none.

SimpleOps Knowledge is a self-hosted server that keeps these documents in one place, separated by project and environment. People read and maintain them in the web interface. AI agents search them through the Model Context Protocol (MCP) and receive each passage together with its document, version, exact location and review status.

It is the knowledge base of [SimpleOps Agent](https://github.com/zed123-hub/simpleops-agent), and it works on its own with any other tool that supports MCP.

## Capabilities

### One library per environment

- Each environment has its own library, and each project has a common library for documents that apply everywhere. A search in production sees only the production library and the common one.
- Each result names the library it comes from. When the two disagree, the environment library is the one to follow: SimpleOps Agent applies this rule itself, and other tools can apply it from the library name in each result.
- One installation can serve several projects and several agents. An access token can be limited to selected projects; its holder cannot search, open or change anything in the others.

### Every answer leads back to the original

- Word, Excel, PowerPoint, PDF, draw.io, Visio, Markdown, CSV, source code, logs and images are imported with their structure: heading, page, slide, worksheet and cell range, or line number. Images and scanned PDFs can be imported once an image model has been configured.
- The original file is stored next to the searchable text. In SimpleOps Agent and in the web interface, a citation opens the original at the passage in question; other MCP clients receive a link to the document together with the version and the exact location.
- draw.io and Visio diagrams are read directly from the file, including nodes, connections and labels, without an image model.

### Documents that stay current

- Every upload and edit creates a new version. Earlier versions can be viewed and restored, and a citation keeps the version it was made from.
- Documents have an owner and a review period. Once the period has passed, search results are marked as possibly outdated until someone confirms the document or a new version is saved.
- A folder can follow a directory in a Git repository. Only changed files are imported, on a schedule or on demand, and the documents stay read-only here.

### Search you can measure

- Keyword search and vector search run side by side, their results are merged and, if configured, reranked by a model.
- Without any model, keyword search alone works.
- For each library you can keep a list of real questions with the documents that should be found, and compare the hit rate of four search modes: keyword, vector, both combined, and both with reranking. Modes that need a model can be compared once that model is configured.

### Open to any agent

- Two MCP tools, `search` and `fetch`, over Streamable HTTP. Any MCP client that supports this transport and can send an access token in a request header can use them.
- Connected to SimpleOps Agent, the platform also receives post-mortem drafts from resolved incidents. A draft can be found by search only after a person has approved it.

Search results in the web interface, on an installation without any model. An agent receives the same passages:

![Search results with document, section, version, line numbers, owner and library](docs/images/search.en.png)

## Architecture

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/architecture.en.dark.svg">
  <img src="docs/images/architecture.en.light.svg" alt="Structure of SimpleOps Knowledge: documents come from uploads, Git repositories and SimpleOps Agent, are kept in one library per environment plus a common library, and are served to the web interface, SimpleOps Agent and any MCP client.">
</picture>

| Part | Technology |
| --- | --- |
| Backend | Go, Gin, GORM |
| Web interface | Vue 3 and TypeScript, compiled into the server binary |
| Storage and search | PostgreSQL 15 or later with [pgvector](https://github.com/pgvector/pgvector) |
| Interface for agents | Model Context Protocol (Streamable HTTP) |
| Models (optional) | Embedding, reranking and image understanding, from a vendor or running locally |
| Packages | rpm, deb and tar.gz, for amd64 and arm64 |

## Security

- **Masking on import**: passwords, keys and tokens in documents are detected and, unless you choose to keep them, masked. The original of a masked document is available only to operators and administrators, and never through MCP. Detection is rule-based and does not replace your own review.
- **Tokens**: access tokens are stored as hashes, shown once, limited by role and project, and can be revoked at any time.
- **Credentials**: model API keys are stored encrypted and Git tokens in files that only the service can read. Neither can be read back through the web interface or the API.
- **Data stays with you**: documents are stored in your own PostgreSQL. Text and images are sent to a model provider only if you configure one, and local models keep everything inside your network.

Details and known limitations are in [SECURITY.md](SECURITY.md) (Chinese). Please report vulnerabilities privately, as described there.

## Quick start

### Requirements

- A Linux server (x86_64 or arm64) with 1 GB of memory or more
- PostgreSQL 15 or later with UTF-8 encoding and the pgvector extension. SimpleOps Knowledge needs its own account and an empty database `simpleops_knowledge` in which a superuser has run `CREATE EXTENSION vector` once. The database is separate from the program; the [commands](docs/manual/zh/install-upgrade.md#准备数据库), also for a single test server, are in the manual
- Models are optional and can be configured later in the web interface

### Install

> [!NOTE]
> The current version is the pre-release **v1.0.0-rc.7**. Until v1.0.0 is released, the commands name the version explicitly.

RHEL, Rocky Linux, AlmaLinux, openEuler:

```bash
sudo dnf install -y https://github.com/zed123-hub/simpleops-knowledge/releases/download/v1.0.0-rc.7/simpleops-knowledge-linux-amd64.rpm
sudo simpleops-knowledge-setup
```

Debian, Ubuntu:

```bash
curl -LO https://github.com/zed123-hub/simpleops-knowledge/releases/download/v1.0.0-rc.7/simpleops-knowledge-linux-amd64.deb
sudo apt install -y ./simpleops-knowledge-linux-amd64.deb
sudo simpleops-knowledge-setup
```

On ARM servers, replace `amd64` with `arm64`. For other distributions with systemd, unpack `simpleops-knowledge-linux-amd64.tar.gz` and run `sudo bash deploy/install.sh` in the unpacked directory. The packages can also be downloaded elsewhere and copied to a server without internet access.

### First steps

1. Open `http://<server>:18900` and sign in as `SimpleOps` with the password `SimpleOps`. The interface starts in Chinese; switch it to English on the sign-in page. If the page does not open from another computer, the server's firewall is probably blocking port 18900; `simpleops-knowledge-setup` prints the command that opens it.
2. Enter the PostgreSQL address, test the connection and save. The program restarts, creates its tables and shows the sign-in page again after a few seconds; sign in once more.
3. Create your project and environments under "Projects & libraries", then upload the first documents.

> [!WARNING]
> The default password is public. Change it before you store real documents, and use HTTPS when other computers can reach the server: set `server.tls` in `config.yaml`, or place it behind a reverse proxy.

### Connect an agent

- **SimpleOps Agent**: create a token here under Settings › API tokens, then enter the address and the token in the agent under Settings › Knowledge base. If the agent is already installed on the same server and you give `simpleops-knowledge-setup` the database address the first time you run it, the command does this for you ([how](docs/manual/zh/install-upgrade.md#用命令一次装完)). SimpleOps Knowledge v1.0.0-rc.7 is tested with SimpleOps Agent v1.0.0-rc.20.
- **Other MCP clients**: connect to `http://<server>:18900/mcp` with the header `Authorization: Bearer <token>`.

Both are described in [Connecting SimpleOps Agent and other tools](docs/manual/zh/connect.md) (Chinese).

## Project status

SimpleOps Knowledge is in the release-candidate stage of v1.0 and has been validated on Linux x86_64. Synchronisation from Git has been used with a repository on GitHub. GitLab, Gitea and local models have been tested with simulated services only, so reports from real installations are welcome.

## Documentation

The manual is written in Chinese. The web interface is available in English and Chinese.

| Document | Content |
| --- | --- |
| [Using the knowledge base](docs/manual/zh/knowledge.md) | Libraries, uploads, versions, Git synchronisation, search |
| [Connecting SimpleOps Agent and other tools](docs/manual/zh/connect.md) | Access tokens, MCP, several agents on one installation |
| [Installation, upgrade and backup](docs/manual/zh/install-upgrade.md) | Database, packages, HTTPS, offline installation |
| [Changelog](CHANGELOG.md) | Changes in each version |

## Contributing

Bug reports and suggestions are welcome as [issues](https://github.com/zed123-hub/simpleops-knowledge/issues), in English or Chinese. Please read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.

## License

[Apache License 2.0](LICENSE)
