<!--
  知识库的「同步记录」页签（docs/design/26 第 5 节）。这个库绑定了 Git 仓库才显示，位置在“回收站”旁边。
    上面：每个 Git 来源一张卡片：同步进哪个文件夹、仓库的分支和目录、同步时间和下次同步、上次结果，“立即同步”；
          管理员在卡片上还能改同步设置、解除绑定（和文件夹菜单里的一样）。
    下面：这个库历次同步的表（各来源合在一起，新的在前）；来源不止一个时，上方可以只看某一个来源。
          点一行展开这次有变化或出问题的文件（最多 200 个）、跳过 / 失败的原因和通知结果；点文件名打开文档。
  分工：来源列表由 KnowledgeView 读（有同步在排队或进行时它每 3 秒刷新一次，同步完刷新目录和文档），
  这里只在来源的状态变了时重读同步记录，不另开定时器；“立即同步”“同步设置”“解除绑定”也交给 KnowledgeView 去做。
-->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { getGitRun, listGitRuns } from '../../api/endpoints'
import type { KBGitRun, KBGitSource } from '../../api/types'
import { t } from '../../shared/i18n'
import Icon from '../../shared/ui/Icon.vue'
import { timeText } from './folders'
import { actionText, isBusy, nextRunText, runBadge, runSummary, scheduleText, sourceBadge, triggerText } from './gitsync'

const props = defineProps<{
  sources: KBGitSource[]
  /** 从横条、文件夹菜单跳过来时只看这个来源（ID），null 是全部 */
  focus: number | null
  /** 能不能点“立即同步”（环境库要运维，通用库要管理员） */
  canSync: boolean
  /** 能不能改同步设置、解除绑定（只有管理员） */
  canManage: boolean
}>()
const emit = defineEmits<{
  sync: [source: KBGitSource]
  edit: [source: KBGitSource]
  unbind: [source: KBGitSource]
  openFolder: [folderId: number]
  openDocument: [id: number]
}>()

/** 表格里的一行：一次同步 + 它属于哪个来源 */
interface RunRow {
  run: KBGitRun
  source: KBGitSource
}

const runs = ref<RunRow[]>([])
/** 展开的那一次（带文件清单） */
const open = ref<KBGitRun | null>(null)
const error = ref('')
/** 只看哪个来源（null 是全部） */
const filter = ref<number | null>(props.focus)
watch(
  () => props.focus,
  (id) => (filter.value = id),
)

const shownRuns = computed(() => (filter.value === null ? runs.value : runs.value.filter((r) => r.source.id === filter.value)))
/** 来源不止一个时，表格多一列“来源”，上方可以筛选 */
const many = computed(() => props.sources.length > 1)

/** 每个来源最近一次做完的同步（卡片上的“上次结果”用它的计数） */
const lastFinished = computed(() => {
  const out = new Map<number, KBGitRun>()
  for (const r of runs.value) if (!isBusy(r.run.status) && !out.has(r.source.id)) out.set(r.source.id, r.run)
  return out
})

/** 每个来源最多列出最近多少次（接口默认 30） */
const RUNS_PER_SOURCE = 30
/** 有来源的记录超过了上面的条数，表格下面提示一句 */
const truncated = ref(false)

/** 读各来源最近的同步，合在一起按先后排（记录 ID 越大越新） */
async function load() {
  try {
    const lists = await Promise.all(props.sources.map(async (source) => (await listGitRuns(source.id)).runs.map((run) => ({ run, source }))))
    truncated.value = lists.some((list) => list.length >= RUNS_PER_SOURCE)
    runs.value = lists.flat().sort((a, b) => b.run.id - a.run.id)
    error.value = ''
    // 展开的那次还在：重读详情（同步刚做完时文件清单才齐）；不在了就收起
    const o = open.value
    if (o) open.value = runs.value.some((r) => r.run.id === o.id) ? await getGitRun(o.source_id, o.id) : null
  } catch (e) {
    error.value = (e as Error).message
  }
}

// 来源的状态变了（新绑定、开始同步、同步做完）就重读；KnowledgeView 在同步进行时会定时刷新来源
const sourcesKey = computed(() =>
  props.sources.map((s) => `${s.id}:${s.running?.id ?? ''}:${s.running?.status ?? ''}:${s.last_synced_at ?? ''}:${s.last_status}`).join('|'),
)
watch(sourcesKey, load, { immediate: true })

async function toggle(row: RunRow) {
  if (open.value?.id === row.run.id) {
    open.value = null
    return
  }
  try {
    open.value = await getGitRun(row.source.id, row.run.id)
  } catch (e) {
    error.value = (e as Error).message
  }
}

/**
 * 卡片上“上次结果”：什么时候 + 结果。
 * 时间取最近做完的那次同步（来源上的 last_synced_at 只在成功、部分失败时更新，失败时还是更早那次的时间，不能拿来配失败原因）。
 */
function lastResult(src: KBGitSource): { time: string; text: string } {
  if (src.running) return { time: '', text: src.running.status === 'queued' ? t('排队中，马上开始') : t('正在同步…') }
  if (!src.last_status) return { time: '', text: t('还没同步过') }
  const run = lastFinished.value.get(src.id)
  const time = run ? timeText(run.finished_at || run.started_at || run.created_at) : ''
  if (src.last_status === 'failed') return { time, text: src.last_error || t('失败') }
  return { time: time || timeText(src.last_synced_at), text: run ? runSummary(run) : '' }
}
</script>

<template>
  <div class="git-sync">
    <p v-if="error" class="banner error">{{ error }}</p>

    <!-- 每个来源一张卡片 -->
    <div class="res-grid">
      <div v-for="src in sources" :key="src.id" class="card res-card" :class="{ focused: many && filter === src.id }">
        <div class="res-head">
          <div class="res-title">
            <Icon name="merge" :size="15" />
            <strong>{{ src.name }}</strong>
            <span class="badge" :class="sourceBadge(src).cls">{{ sourceBadge(src).label }}</span>
          </div>
          <button v-if="canSync" class="small" :disabled="!!src.running" @click="emit('sync', src)">
            <Icon name="refresh" :size="13" /> {{ src.running ? t('同步中…') : t('立即同步') }}
          </button>
        </div>
        <dl class="res-fields">
          <dt>{{ t('文件夹') }}</dt>
          <dd>
            <button class="link" :title="t('打开这个文件夹')" @click="emit('openFolder', src.folder_id)"><Icon name="folder" :size="13" /> {{ src.folder_name || src.name }}</button>
            <span class="muted">{{ t(' · {n} 篇文档', { n: src.documents }) }}</span>
          </dd>
          <dt>{{ t('仓库') }}</dt>
          <dd><code class="repo">{{ src.repo_url }}</code></dd>
          <dt>{{ t('分支和目录') }}</dt>
          <dd>{{ src.branch }}<template v-if="src.path"> · {{ src.path }}</template><span v-else class="muted">{{ t(' · 整个仓库') }}</span></dd>
          <dt>{{ t('同步时间') }}</dt>
          <dd>{{ scheduleText(src.schedule) }}<span class="muted"> · {{ nextRunText(src) }}</span></dd>
          <dt>{{ t('上次结果') }}</dt>
          <dd :class="{ 'error-text': !src.running && src.last_status === 'failed' }">
            <template v-if="lastResult(src).time">{{ lastResult(src).time }} · </template>{{ lastResult(src).text }}
          </dd>
        </dl>
        <div v-if="canManage" class="card-actions">
          <button class="plain small" @click="emit('edit', src)"><Icon name="settings" :size="13" /> {{ t('同步设置') }}</button>
          <button class="plain small danger" :disabled="!!src.running" @click="emit('unbind', src)"><Icon name="x" :size="13" /> {{ t('解除绑定') }}</button>
        </div>
      </div>
    </div>

    <!-- 历次同步 -->
    <div class="row runs-head">
      <h3>{{ t('历次同步') }}</h3>
      <span class="muted small">{{ t('点一行看这次有哪些文件变了、为什么跳过或失败') }}</span>
      <span class="spacer"></span>
      <div v-if="many" class="filters" role="group" :aria-label="t('只看某个来源')">
        <button class="small" :class="{ active: filter === null }" @click="filter = null">{{ t('全部来源') }}</button>
        <button v-for="src in sources" :key="src.id" class="small" :class="{ active: filter === src.id }" @click="filter = src.id">{{ src.name }}</button>
      </div>
    </div>
    <div v-if="shownRuns.length" class="card table-card">
      <table>
        <thead>
          <tr>
            <th>{{ t('时间') }}</th>
            <th v-if="many">{{ t('来源') }}</th>
            <th>{{ t('触发') }}</th>
            <th>{{ t('结果') }}</th>
            <th>{{ t('提交') }}</th>
            <th>{{ t('文件') }}</th>
          </tr>
        </thead>
        <tbody>
          <template v-for="row in shownRuns" :key="row.run.id">
            <tr class="run" :class="{ active: open?.id === row.run.id }" :aria-expanded="open?.id === row.run.id" @click="toggle(row)">
              <td class="nowrap">
                <span class="when">
                  <Icon :name="open?.id === row.run.id ? 'chevron-down' : 'chevron-right'" :size="12" />
                  {{ timeText(row.run.started_at || row.run.created_at) }}
                </span>
              </td>
              <td v-if="many" class="nowrap">{{ row.source.name }}</td>
              <td class="nowrap">{{ triggerText(row.run) }}</td>
              <td><span class="badge" :class="runBadge(row.run.status).cls">{{ runBadge(row.run.status).label }}</span></td>
              <td><code v-if="row.run.commit_sha">{{ row.run.commit_sha.slice(0, 8) }}</code></td>
              <td class="small" :class="{ 'error-text': row.run.status === 'failed' }">{{ row.run.status === 'failed' ? row.run.error : isBusy(row.run.status) ? '' : runSummary(row.run) }}</td>
            </tr>
            <tr v-if="open?.id === row.run.id" class="detail">
              <td :colspan="many ? 6 : 5">
                <p v-if="open.error" class="small error-text">{{ t('出错：{error}', { error: open.error }) }}</p>
                <p class="small muted">{{ runSummary(open) }}<template v-if="open.notify_result"> · {{ open.notify_result }}</template></p>
                <table v-if="open.items?.length" class="items">
                  <tr v-for="it in open.items" :key="it.path + it.action">
                    <td class="nowrap"><span class="badge" :class="{ error: it.action === 'failed', warn: it.action === 'skipped' || it.action === 'deleted', ok: it.action === 'created' || it.action === 'updated' }">{{ actionText[it.action] ?? it.action }}</span></td>
                    <td>
                      <button v-if="it.document_id && it.action !== 'deleted'" class="link" @click.stop="emit('openDocument', it.document_id)">{{ it.path }}</button>
                      <span v-else>{{ it.path }}</span>
                    </td>
                    <td class="small muted">{{ it.reason }}</td>
                  </tr>
                </table>
                <p v-else-if="!isBusy(open.status)" class="small muted">{{ t('这次没有文件变化。') }}</p>
                <p v-if="(open.items?.length ?? 0) >= 200" class="small muted">{{ t('只列出前 200 个文件。') }}</p>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
    <p v-else-if="!error" class="muted small">{{ t('还没有同步记录。') }}</p>
    <p v-if="truncated" class="muted small more-hint">{{ t('每个来源只列出最近 {n} 次。', { n: RUNS_PER_SOURCE }) }}</p>
  </div>
</template>

<style scoped>
.res-card.focused { border-color: var(--color-accent); }
.res-title strong { overflow-wrap: anywhere; }
.res-title :deep(.icon) { color: var(--color-accent); flex: none; }
.repo { font-size: 12px; overflow-wrap: anywhere; }
.card-actions { display: flex; gap: 4px; margin: 2px -8px -4px; }
.danger { color: var(--color-error); }
.runs-head { margin: 24px 0 8px; gap: 10px; flex-wrap: wrap; }
.runs-head h3 { margin: 0; }
.filters { display: flex; gap: 4px; flex-wrap: wrap; }
.filters .active { border-color: var(--color-accent); background: var(--color-accent-soft); }
.run { cursor: pointer; }
.run:hover, .run.active { background: var(--color-surface-2); }
.when { display: inline-flex; align-items: center; gap: 4px; }
.when :deep(.icon) { color: var(--color-text-muted); }
.nowrap { white-space: nowrap; }
.detail > td { background: var(--color-surface-2); }
.items { width: 100%; margin-top: 6px; }
.items td { padding: 3px 6px; border: none; vertical-align: top; }
.items td:first-child { width: 1%; }
.items td:nth-child(2) { word-break: break-all; }
.link { border: none; background: none; padding: 0; color: var(--color-accent); cursor: pointer; text-align: left; display: inline-flex; align-items: center; gap: 4px; }
.error-text { color: var(--color-error); }
.more-hint { margin-top: 8px; }
</style>
