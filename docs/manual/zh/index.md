# SimpleOps Knowledge 使用手册

SimpleOps Knowledge 是运维知识库平台：按项目和环境存放运维手册、架构说明、预案、参数表和复盘，检索结果精确到文档的第几版、哪一段，并通过 MCP 给 SimpleOps Agent 或别的 AI 工具查。它有自己的网页、账号和数据库，可以单独使用。

本手册写的是这一版程序的样子。页面上每个栏目名后面的“?”是简短说明，这里是完整说明。

- [安装、升级与备份](install-upgrade.md)：程序和数据库分开、准备 PostgreSQL 和 pgvector、安装、网页上连接数据库、网络受限时安装、配 HTTPS、升级、备份和恢复、更换数据库地址、忘了根账号密码、卸载。关键词：install.sh、rpm、deb、PostgreSQL、pgvector、连接数据库、DBA、离线、HTTPS、Nginx、升级、pg_dump、备份、更换数据库、reset-root-password.sh、卸载
- [使用知识库平台](knowledge.md)：项目和库（环境库、项目通用库）、目录、上传（文件、文件夹、zip）、支持的格式、draw.io 和 Visio、图片理解、版本、负责人和核实周期、从 Git 同步、敏感信息、草稿和回收站、检索和评估、设定、谁能做什么。关键词：环境库、通用库、上传、版本、核实周期、打码、Git 同步、只读令牌、检索评估、向量模型、重排、图片理解、接口令牌、用户管理、操作日志
- [接入 SimpleOps Agent 和别的工具](connect.md)：给 Agent 发令牌并接上、一个平台给几套 Agent 共用（只允许这些项目）、Agent 写进来的复盘草稿和开发资料、别的 Agent 或工具经 MCP 查。关键词：接口令牌、运维、只读、MCP、search、fetch、Streamable HTTP、复盘草稿、开发资料
