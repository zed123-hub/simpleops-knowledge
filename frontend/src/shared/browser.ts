// 右侧“内置浏览器”的状态（全局共享，任何组件都可以打开链接）。
//
// 它能显示两种页面：
//   - 知识库原文：/knowledge/3?v=2#chunk-4 这类链接（第 3 篇文档的第 2 版、第 4 段），
//     显示文档并高亮引用的段落；不带 ?v= 时显示当前版本；上传的文件可以看原样；
//   - 网页：文档里的外部链接，用 iframe 显示。
//
// 前进 / 后退记录的是“在本页面里打开过的地址”。iframe 里网页自己的跳转属于别的网站，
// 浏览器出于安全原因不允许我们读取，所以不在记录里。

import { computed, reactive } from 'vue'
import { copyText } from './clipboard'

/**
 * 知识库原文页：versionNo 不填表示当前版本；startLine/endLine 是被引用段落的行号
 * （旧版本的片段可能已经清理掉了，靠行号也能高亮）。
 */
export interface DocPage {
  kind: 'doc'
  documentId: number
  chunkSeq: number
  versionNo?: number
  startLine?: number
  endLine?: number
  /** 原件里的位置（page=3、slide=7……），旧版本没有片段位置时靠它跳转 */
  locator?: string
  /** 答复里引用这条来源的那几句话：Excel 里按它找出具体是哪几行（见 shared/quote.ts） */
  quote?: string
}

export type BrowserPage = { kind: 'web'; url: string } | DocPage

const state = reactive({
  visible: false,
  history: [] as BrowserPage[],
  index: -1,
  reloadKey: 0, // 改变它会让 iframe 重新加载
})

export const browserState = state
export const currentPage = computed<BrowserPage | null>(() => state.history[state.index] ?? null)
export const canGoBack = computed(() => state.index > 0)
export const canGoForward = computed(() => state.index < state.history.length - 1)

/** 打开一个页面：放进历史记录并显示面板 */
export function openPage(page: BrowserPage) {
  state.history = state.history.slice(0, state.index + 1)
  state.history.push(page)
  state.index = state.history.length - 1
  state.visible = true
}

export function goBack() {
  if (canGoBack.value) state.index--
}
export function goForward() {
  if (canGoForward.value) state.index++
}
export function reload() {
  state.reloadKey++
}
export function setVisible(visible: boolean) {
  state.visible = visible && state.history.length > 0
}

/** 当前页面的地址（知识库原文返回它在本平台里的地址） */
export function pageURL(page: BrowserPage | null): string {
  if (!page) return ''
  if (page.kind === 'web') return page.url
  const version = page.versionNo ? `?v=${page.versionNo}` : ''
  return absoluteURL(`/knowledge/${page.documentId}${version}#chunk-${page.chunkSeq}`)
}

/** 在系统默认浏览器里打开（网页本身就在浏览器里，所以效果是在新标签页打开） */
export function openExternal(url: string) {
  window.open(absoluteURL(url), '_blank', 'noopener,noreferrer')
}

/** 复制链接 */
export function copyLink(url: string) {
  return copyText(absoluteURL(url))
}

/** 把相对地址补全成完整地址 */
export function absoluteURL(href: string): string {
  try {
    return new URL(href, window.location.href).toString()
  } catch {
    return href
  }
}
