# 更新说明

这里记录 SimpleOps Knowledge 每个版本里**用户看得到的变化**。版本号按 `主.次.修` 走，和 SimpleOps Agent 用同一个版本号：修订号只修问题，次版本号加功能且不破坏已有用法，主版本号才会有不兼容的变化。

写法约定：每条写“现在能做什么”或“什么变了、要不要你动手”，不写内部实现。需要你在升级时动手的变化单独放在“升级须知”里。

知识库平台在 v1.0.0-rc.3 及以前和 Agent 在同一个仓库里发布，那几版的说明见 [simpleops-agent 的更新说明](https://github.com/zed123-hub/simpleops-agent/blob/main/CHANGELOG.md)。

## [未发布]

## [1.0.0-rc.4] - 2026-12-17

第一个公开版本 v1.0.0 的第四个预发布版。从这一版起，知识库平台在自己的仓库里开发和发布，安装包从本仓库的 Releases 下载。包名、服务名、安装位置和数据都没变，从 rc.3 原地升级即可。

### 单独的仓库和安装包

- 安装包改从 [zed123-hub/simpleops-knowledge](https://github.com/zed123-hub/simpleops-knowledge/releases) 下载，文件名不变：`simpleops-knowledge-linux-<架构>.rpm`、`.deb`、`.tar.gz`。
- 程序里只剩知识库平台自己的代码，不再带着 Agent 的部分（amd64 的 rpm 从 20.9 MB 降到 18.2 MB）。
- 安装包里带了一份使用手册（`/usr/share/simpleops-knowledge/docs/manual`），手册按知识库平台重写成三页：安装升级与备份、使用知识库平台、接入 SimpleOps Agent 和别的工具。
- 版本号继续和 SimpleOps Agent 一起走。两边接口的约定写在 `contract/` 里，同一个版本号的 Agent 和平台按同一份约定测过。

### 修复

- Git 同步的“只读令牌”里点“新增凭据”会报错、加不上令牌（只能接公开仓库）。现在可以在网页上直接加，令牌存在平台这台机器的 `/var/lib/simpleops-knowledge/credentials/`（权限 600），保存后看不到内容。
- 网页上去掉了从 Agent 带过来、在平台里用不上的东西：头像菜单里的 Agent 使用手册和上手引导，“连接数据库”页和“设定 › 数据库”里 Agent 的说明。
- 角色说明、操作日志的筛选、用量页的说明按知识库平台重写；操作日志里“项目和库”的修改写成“修改项目和库”。
- 根账号还是初始密码时更换数据库地址，提示里修改密码的位置写错了（应为左下角头像）。

### 升级须知

- **下载地址变了**：从 rc.3 升级时，到本仓库的 Releases 下载新的包，用和安装时一样的命令再装一次（`sudo dnf install ./simpleops-knowledge-linux-amd64.rpm` 等），数据和设置原样保留。
- 升级后第一次打开网页要重新登录一次，界面语言、主题要重新选一次（浏览器里保存的名字换了）。
- 接着它的 SimpleOps Agent 请一起升级到 v1.0.0-rc.4。
