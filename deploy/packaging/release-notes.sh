#!/usr/bin/env bash
# 从 CHANGELOG.md 里取出某个版本的更新说明，打印出来（发布流程把它贴到 GitHub Release 上）。
#
#   bash deploy/packaging/release-notes.sh v1.0.0
#
# 按顺序找这几个小节，用第一个找到的：
#   1. 和标签同名的：## [1.0.0-rc.1]
#   2. 预发布标签对应的正式版本：## [1.0.0]
#   3. 还没发布的：## [未发布]
# 都没有就报错退出，免得发出一个没有更新说明的版本。
set -euo pipefail

tag="${1:?用法：release-notes.sh <标签，例如 v1.0.0>}"
changelog="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/CHANGELOG.md"
version="${tag#v}"

# section 标题 —— 打印 "## [标题]" 这一行之后、下一个 "## [" 之前的内容。
section() {
  awk -v want="## [$1]" '
    index($0, "## [") == 1 { printing = (index($0, want) == 1); next }
    printing { print }
  ' "$changelog"
}

# footer 是每个 Release 都附的安装提示：预发布版本怎么装、和 Agent 的版本对应。
footer() {
  local repo="${GITHUB_REPOSITORY:-zed123-hub/simpleops-knowledge}"
  echo
  echo "---"
  echo
  if [[ "$tag" == *-* ]]; then
    echo "**这是预发布版本。** README 里的安装命令装的是最新的正式版本；要试这个版本，把下载地址里的 \`latest/download\` 换成 \`download/$tag\`，例如："
    echo
    echo '```bash'
    echo "sudo dnf install -y https://github.com/$repo/releases/download/$tag/simpleops-knowledge-linux-amd64.rpm"
    echo "sudo simpleops-knowledge-setup"
    echo '```'
    echo
  fi
  echo "SimpleOps Agent 在 [zed123-hub/simpleops-agent](https://github.com/zed123-hub/simpleops-agent/releases) 发布，两边的版本号从 v1.0.0-rc.5 起分开走，Agent 的更新说明里写明每个 Agent 版本配哪个知识库版本。"
}

for title in "$version" "${version%%-*}" "未发布"; do
  notes="$(section "$title")"
  if [[ -n "${notes//[[:space:]]/}" ]]; then
    printf '%s\n' "$notes"
    footer
    exit 0
  fi
done

echo "CHANGELOG.md 里没有找到 $tag 的更新说明（[未发布] 一节也没有内容）" >&2
exit 1
