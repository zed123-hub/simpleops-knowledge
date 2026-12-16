<!--
  右侧“内置浏览器”：在不离开文档列表的情况下查看文档原文和文档里的链接。
    工具栏：后退 / 前进 / 刷新 / 地址栏（可输入网址回车打开）/ 系统浏览器打开 / 复制链接 / 收起
    内容：网页用 iframe 显示；知识库原文用 DocumentView 显示
    左边缘可以拖动调整宽度
  说明：有些网站禁止被别的页面内嵌（X-Frame-Options / CSP），这时 iframe 里会显示空白或“拒绝连接”，
  点“在系统默认浏览器打开”即可。
-->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  browserState,
  canGoBack,
  canGoForward,
  copyLink,
  currentPage,
  goBack,
  goForward,
  openExternal,
  openPage,
  pageURL,
  reload,
  setVisible,
} from '../../shared/browser'
import { t } from '../../shared/i18n'
import { toast } from '../../shared/toast'
import Icon from '../../shared/ui/Icon.vue'
import DocumentView from './DocumentView.vue'

const WIDTH_KEY = 'simpleops-knowledge-browser-width'
const width = ref(Number(localStorage.getItem(WIDTH_KEY)) || Math.round(window.innerWidth * 0.46))
const resizing = ref(false)
const address = ref('')
const docTitle = ref('')
const hintClosed = ref(localStorage.getItem('simpleops-knowledge-embed-hint') === 'closed')

const url = computed(() => pageURL(currentPage.value))
/** 知识库文档在地址栏里显示成“知识库：标题” */
function pageAddress(value: string): string {
  if (currentPage.value?.kind === 'doc') return t('知识库：{v}', { v: docTitle.value || value })
  return value
}
watch(url, (value) => (address.value = pageAddress(value)), { immediate: true })
watch(docTitle, () => (address.value = pageAddress(url.value)))

/** 地址栏回车：只允许 http / https 网址 */
function navigate() {
  let target = address.value.trim()
  if (!target || currentPage.value?.kind !== 'web') return
  if (!/^https?:\/\//i.test(target)) target = `http://${target}`
  try {
    const parsed = new URL(target)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') throw new Error()
    openPage({ kind: 'web', url: parsed.toString() })
  } catch {
    toast(t('请输入 http:// 或 https:// 开头的网址'))
  }
}

async function copy() {
  toast((await copyLink(url.value)) ? t('已复制链接') : t('复制失败，请手动复制'))
}

function closeHint() {
  hintClosed.value = true
  localStorage.setItem('simpleops-knowledge-embed-hint', 'closed')
}

/** 拖动左边缘调整宽度（拖动时给 iframe 盖一层，避免鼠标事件被 iframe 吞掉） */
function startResize(event: MouseEvent) {
  event.preventDefault()
  resizing.value = true
  const onMove = (e: MouseEvent) => {
    width.value = Math.min(Math.max(window.innerWidth - e.clientX, 320), window.innerWidth - 420)
  }
  const onUp = () => {
    resizing.value = false
    localStorage.setItem(WIDTH_KEY, String(width.value))
    window.removeEventListener('mousemove', onMove)
    window.removeEventListener('mouseup', onUp)
  }
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseup', onUp)
}
</script>

<template>
  <aside v-if="browserState.visible && currentPage" class="browser" :style="{ width: `${width}px` }">
    <div class="resize" :title="t('拖动调整宽度')" @mousedown="startResize"></div>
    <div class="toolbar">
      <button class="icon" :title="t('后退')" :disabled="!canGoBack" @click="goBack"><Icon name="arrow-left" /></button>
      <button class="icon" :title="t('前进')" :disabled="!canGoForward" @click="goForward"><Icon name="arrow-right" /></button>
      <button class="icon" :title="t('刷新')" @click="reload"><Icon name="refresh" /></button>
      <div class="address">
        <Icon :name="currentPage.kind === 'web' ? 'globe' : 'file'" :size="14" />
        <input v-model="address" spellcheck="false" :readonly="currentPage.kind !== 'web'" @keydown.enter="navigate" @focus="($event.target as HTMLInputElement).select()" />
      </div>
      <button class="icon" :title="t('在系统默认浏览器打开')" @click="openExternal(url)"><Icon name="external" /></button>
      <button class="icon" :title="t('复制链接')" @click="copy"><Icon name="copy" /></button>
      <button class="icon" :title="t('收起')" @click="setVisible(false)"><Icon name="x" /></button>
    </div>

    <div v-if="currentPage.kind === 'web' && !hintClosed" class="hint small">
      {{ t('页面空白或提示“拒绝连接”时，说明该网站不允许被内嵌显示，请点') }}
      <Icon name="external" :size="12" class="inline" /> {{ t('用系统默认浏览器打开。') }}
      <button class="plain small" @click="closeHint">{{ t('知道了') }}</button>
    </div>

    <div class="content">
      <iframe
        v-if="currentPage.kind === 'web'"
        :key="`${url}#${browserState.reloadKey}`"
        :src="url"
        :class="{ blocked: resizing }"
        referrerpolicy="no-referrer"
        sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-popups-to-escape-sandbox allow-downloads"
      ></iframe>
      <DocumentView
        v-else
        :key="`${url}-${browserState.reloadKey}`"
        :page="currentPage"
        @loaded="(title) => (docTitle = title)"
      />
      <div v-if="resizing" class="cover"></div>
    </div>
  </aside>
</template>

<style scoped>
.browser { position: relative; flex-shrink: 0; display: flex; flex-direction: column; border-left: 1px solid var(--color-border); background: var(--color-surface); min-width: 320px; }
.resize { position: absolute; left: -3px; top: 0; bottom: 0; width: 6px; cursor: col-resize; z-index: 2; }
.resize:hover { background: var(--color-accent-soft); }
.toolbar { display: flex; align-items: center; gap: 2px; padding: 8px 8px; border-bottom: 1px solid var(--color-border); }
.address { flex: 1; min-width: 0; display: flex; align-items: center; gap: 6px; margin: 0 6px; padding: 0 10px; background: var(--color-bg); border: 1px solid var(--color-border); border-radius: 999px; color: var(--color-text-muted); }
.address input { flex: 1; min-width: 0; border: none; background: transparent; box-shadow: none; padding: 5px 0; font-size: 12.5px; font-family: var(--font-mono); }
.hint { display: flex; align-items: center; gap: 4px; flex-wrap: wrap; padding: 6px 12px; background: var(--color-surface-2); color: var(--color-text-muted); border-bottom: 1px solid var(--color-border); }
.hint .inline { display: inline-block; }
.hint button { margin-left: auto; padding: 1px 8px; }
.content { position: relative; flex: 1; min-height: 0; background: #fff; }
iframe { width: 100%; height: 100%; border: none; display: block; }
iframe.blocked { pointer-events: none; }
.cover { position: absolute; inset: 0; cursor: col-resize; }
</style>
