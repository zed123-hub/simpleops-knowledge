# SimpleOps Knowledge 使用手册（写法说明）

这个目录是知识库平台的官方使用手册，给用户在 GitHub 上看，安装包里也带一份（rpm、deb 装在 `/usr/share/simpleops-knowledge/docs/manual`，tar 包在解压目录的 `docs/manual`）。板块和名字按页面上的写。

## 目录结构

```
docs/manual/
  zh/
    index.md            目录
    install-upgrade.md  每页一个主题
    ...
  en/                   以后再加
```

新加一页时，同一个提交里把它加进 `zh/index.md`。

## 目录页的写法

每页一行 Markdown 链接，后面跟一句说明和关键词，例如：

```markdown
- [使用知识库平台](knowledge.md)：项目和库、上传、Git 同步……关键词：环境库、通用库、上传
```

- 链接目标是同目录下的 `<页名>.md`，页名只用小写字母、数字、连字符。

## 正文的写法

- 第一行是 `# 页标题`，小节用 `##`、`###`。
- 示例里的地址只用文档专用的：IP 用 192.0.2.x、198.51.100.x、203.0.113.x，域名用 example.com，主机名用 `demo-` 开头。不能出现真实环境的地址。
- 写的是“这一版程序”的样子；功能改了，同一个提交里改手册。
- 页面之间的链接文字和那一页的标题一致（改了标题要同步改链接）。
- SimpleOps Agent 那边的用法只写到“接上”为止，其余链接到 Agent 仓库的使用手册，不在这里重复。
