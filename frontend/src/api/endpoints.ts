// 所有后端接口集中在这里，页面组件只调用这些函数，不直接拼地址。

import { tbFields } from '../shared/i18n'
import { request } from './http'
import type {
  APIToken,
  KBPlatformInfo,
  KBProject,
  Credential,
  KBDocument,
  KBDocumentView,
  KBEmbeddingInput,
  KBEvalCase,
  KBEvalReport,
  KBFolder,
  KBGitInput,
  KBGitRun,
  KBGitSource,
  KBGitTestResult,
  KBLibrary,
  KBRetrieval,
  KBSaveResult,
  KBSearchMode,
  KBSearchResult,
  KBSettings,
  KBReparseResult,
  KBVisionInput,
  KBVisionTestResult,
  KBVisionView,
  KBStatus,
  KBTrashItem,
  KBUploadResult,
  KBVersion,
  KBVersionFile,
  SheetView,
  DiagramView,
  Me,
  Role,
  SensitiveMode,
  AuditLog,
  DatabaseInfo,
  DatabaseLocation,
  DatabaseProbe,
  DatabaseSwitchInput,
  Scope,
  UsageBucket,
  UsageSummary,
  UsageTimeline,
  User,
  UserInput,
} from './types'

// —— 系统与资源 ——

export const listScopes = () => request<{ scopes: Scope[] }>('/api/v1/scopes')

// —— 模型设置 ——

/** token 用量（按模型汇总）。from、to 不传表示不限 */
export function getUsage(from?: Date, to?: Date) {
  const query = new URLSearchParams()
  if (from) query.set('from', toRFC3339(from))
  if (to) query.set('to', toRFC3339(to))
  const text = query.toString()
  return request<UsageSummary>(`/api/v1/usage${text ? '?' + text : ''}`).then(tbFields)
}

/** 按天 / 周 / 月、按模型的 token 用量。“一天”按浏览器所在的时区划分 */
export function getUsageTimeline(bucket: UsageBucket, from?: Date, to?: Date) {
  const query = new URLSearchParams({ bucket, tz: Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC' })
  if (from) query.set('from', toRFC3339(from))
  if (to) query.set('to', toRFC3339(to))
  return request<UsageTimeline>(`/api/v1/usage/timeline?${query}`).then(tbFields)
}

/** 带本地时区偏移的 RFC 3339 时间，例如 2026-12-08T00:00:00+09:00 */
function toRFC3339(date: Date): string {
  const pad = (n: number) => String(Math.abs(n)).padStart(2, '0')
  const offset = -date.getTimezoneOffset()
  const sign = offset >= 0 ? '+' : '-'
  return (
    `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}` +
    `T${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}` +
    `${sign}${pad(Math.floor(Math.abs(offset) / 60))}:${pad(Math.abs(offset) % 60)}`
  )
}

// —— 凭据（Git 来源的只读令牌，管理员） ——

export const listCredentials = () => request<{ credentials: Credential[] }>('/api/v1/credentials')

export const putCredential = (name: string, value: string) =>
  request<Credential>(`/api/v1/credentials/${encodeURIComponent(name)}`, {
    method: 'PUT',
    body: JSON.stringify({ value }),
  })

// —— 知识库：库（docs/design/19）——
// 查看用查询参数 project_id + environment（空是通用库）；新建、上传要明确说放进哪个库：
// 环境库填 environment，通用库填 common: true（两个都不填后端会拒绝，防止漏了环境悄悄进通用库）。

/** 查询参数：project_id、environment */
function libraryParams(lib: KBLibrary): URLSearchParams {
  return new URLSearchParams({ project_id: lib.project_id, environment: lib.environment })
}

/** 新建、上传时说明放进哪个库 */
function libraryTarget(lib: KBLibrary): { project_id: string; environment?: string; common?: true } {
  return lib.environment ? { project_id: lib.project_id, environment: lib.environment } : { project_id: lib.project_id, common: true }
}

/** 把文档换到别的库（只有管理员）：environment 为空表示通用库；folderId 是目标库里的目录，空表示根目录 */
export const moveKBDocumentLibrary = (id: number, environment: string, folderId: number | null = null) =>
  request<KBDocument>(`/api/v1/knowledge/documents/${id}/library`, {
    method: 'POST',
    body: JSON.stringify({ ...(environment ? { environment } : { common: true }), folder_id: folderId }),
  })

/** 把整个目录（子目录和文档一起）换到别的库的根目录（只有管理员） */
export const moveKBFolderLibrary = (id: number, environment: string) =>
  request<{ folder: KBFolder; documents_moved: number }>(`/api/v1/knowledge/folders/${id}/library`, {
    method: 'POST',
    body: JSON.stringify(environment ? { environment } : { common: true }),
  })

// —— 知识库：Git 同步（docs/design/26）——

/** 一个库里绑定的 Git 来源 */
export const listGitSources = (lib: KBLibrary) =>
  request<{ sources: KBGitSource[] }>(`/api/v1/knowledge/git-sources?${libraryParams(lib)}`)

/** 绑定（只有管理员）：绑定已有的空文件夹（folder_id）或在库的根目录新建一个（new_folder），然后马上同步一次 */
export const createGitSource = (lib: KBLibrary, input: KBGitInput) =>
  request<{ source: KBGitSource; run: KBGitRun | null }>('/api/v1/knowledge/git-sources', {
    method: 'POST',
    body: JSON.stringify({ ...libraryTarget(lib), ...input }),
  })

export const updateGitSource = (id: number, input: KBGitInput) =>
  request<KBGitSource>(`/api/v1/knowledge/git-sources/${id}`, { method: 'PUT', body: JSON.stringify(input) })

/** 解除绑定：文件夹变回普通文件夹；trash 为 true 时同步来的文档移进回收站 */
export const deleteGitSource = (id: number, trash: boolean) =>
  request<{ documents_trashed: number }>(`/api/v1/knowledge/git-sources/${id}?trash_documents=${trash ? 1 : 0}`, { method: 'DELETE' })

/** 测试连接：连不上时 ok=false、error 是原因 */
export const testGitSource = (lib: KBLibrary, input: KBGitInput) =>
  request<{ ok: boolean; error?: string; result?: KBGitTestResult }>('/api/v1/knowledge/git-sources/test', {
    method: 'POST',
    body: JSON.stringify({ project_id: lib.project_id, environment: lib.environment, ...input }),
  })

/** 立即同步（运维；通用库里的要管理员） */
export const syncGitSource = (id: number) => request<KBGitRun>(`/api/v1/knowledge/git-sources/${id}/sync`, { method: 'POST' })

export const listGitRuns = (id: number) => request<{ runs: KBGitRun[] }>(`/api/v1/knowledge/git-sources/${id}/runs`)

export const getGitRun = (id: number, runId: number) => request<KBGitRun>(`/api/v1/knowledge/git-sources/${id}/runs/${runId}`)

// —— 知识库：目录 ——

export const listKBFolders = (lib: KBLibrary) =>
  request<{ folders: KBFolder[] }>(`/api/v1/knowledge/folders?${libraryParams(lib)}`)

export const createKBFolder = (lib: KBLibrary, parentId: number | null, name: string) =>
  request<KBFolder>('/api/v1/knowledge/folders', {
    method: 'POST',
    body: JSON.stringify({ ...libraryTarget(lib), parent_id: parentId, name }),
  })

export const renameKBFolder = (id: number, name: string) =>
  request<KBFolder>(`/api/v1/knowledge/folders/${id}`, { method: 'PATCH', body: JSON.stringify({ name }) })

/** 移动目录（parentId 为空表示移到根目录） */
export const moveKBFolder = (id: number, parentId: number | null) =>
  request<KBFolder>(`/api/v1/knowledge/folders/${id}/move`, { method: 'POST', body: JSON.stringify({ parent_id: parentId }) })

/** 删除目录：里面的子目录一起删，文档进回收站。返回进了回收站的文档数 */
export const deleteKBFolder = (id: number) =>
  request<{ documents_moved: number }>(`/api/v1/knowledge/folders/${id}`, { method: 'DELETE' })

// —— 知识库：文档和版本 ——

export interface KBListQuery {
  /** 只列这个目录（null 表示根目录）；不传表示整个库 */
  folderId?: number | null
  q?: string
  status?: KBStatus | ''
  outdated?: boolean
}

export function listKBDocuments(lib: KBLibrary, query: KBListQuery = {}) {
  const params = libraryParams(lib)
  if (query.folderId !== undefined) {
    params.set('in_folder', '1')
    if (query.folderId !== null) params.set('folder_id', String(query.folderId))
  }
  if (query.q?.trim()) params.set('q', query.q.trim())
  if (query.status) params.set('status', query.status)
  if (query.outdated) params.set('outdated', '1')
  return request<{ documents: KBDocument[] }>(`/api/v1/knowledge/documents?${params}`)
}

export const getKBDocument = (id: number) => request<KBDocumentView>(`/api/v1/knowledge/documents/${id}`)

export interface KBNewDocument {
  folder_id: number | null
  title: string
  content: string
  services: string[]
  owner: string
  review_days: number
  note: string
  sensitive: SensitiveMode
}

/** 在页面上新建文档。发现敏感信息且 sensitive 为空时返回 409（ApiError.data.sensitive 是打码后的列表） */
export const createKBDocument = (lib: KBLibrary, doc: KBNewDocument) =>
  request<KBSaveResult>('/api/v1/knowledge/documents', { method: 'POST', body: JSON.stringify({ ...libraryTarget(lib), ...doc }) })

/** 上传文件（可以多个、可以是 zip，zip 里的目录会变成知识库目录）。批量上传时敏感信息默认打码 */
/** 要上传的一个文件；path 是整个文件夹上传时的相对路径（运维资料/应急预案/主库切换.docx），单独选的文件为空。
 * 所有文件共用的最外层目录（这里的“运维资料”）由后端去掉，不在知识库里建这一层。 */
export interface KBUploadFile {
  file: File
  path: string
}

/**
 * 上传到知识库。浏览器会把文件名里的目录去掉，所以相对路径用 paths 按顺序单独传（和 files 一一对应）。
 */
export function uploadKBFiles(
  lib: KBLibrary,
  folderId: number | null,
  files: KBUploadFile[],
  sensitive: SensitiveMode,
  owner: string,
) {
  const form = new FormData()
  for (const f of files) {
    form.append('files', f.file)
    form.append('paths', f.path)
  }
  for (const [key, value] of Object.entries(libraryTarget(lib))) form.append(key, String(value))
  if (folderId !== null) form.append('folder_id', String(folderId))
  form.append('sensitive', sensitive)
  form.append('owner', owner)
  return request<KBUploadResult>('/api/v1/knowledge/upload', { method: 'POST', body: form })
}

/** 保存在线编辑的内容：内容变了才新建版本 */
export const saveKBContent = (id: number, content: string, note: string, sensitive: SensitiveMode) =>
  request<KBSaveResult>(`/api/v1/knowledge/documents/${id}/content`, {
    method: 'PUT',
    body: JSON.stringify({ content, note, sensitive }),
  })

export interface KBMeta {
  title: string
  services: string[]
  owner: string
  review_days: number
}

/** 改标题、适用服务、负责人、核实周期（不新建版本）。换库用 moveKBDocumentLibrary */
export const updateKBMeta = (id: number, meta: KBMeta) =>
  request<KBDocument>(`/api/v1/knowledge/documents/${id}`, { method: 'PATCH', body: JSON.stringify(meta) })

/** 在本库里换目录 */
export const moveKBDocument = (id: number, folderId: number | null) =>
  request<KBDocument>(`/api/v1/knowledge/documents/${id}/move`, { method: 'POST', body: JSON.stringify({ folder_id: folderId }) })

/** 文档的单项操作：verify 标记已核实、publish 发布草稿、reject 驳回草稿（进回收站）、restore 从回收站恢复 */
export const kbDocumentAction = (id: number, action: 'verify' | 'publish' | 'reject' | 'restore') =>
  request<KBDocument>(`/api/v1/knowledge/documents/${id}/${action}`, { method: 'POST' })

/** 删除文档：进回收站，保留期内可以恢复 */
export const deleteKBDocument = (id: number) => request<KBDocument>(`/api/v1/knowledge/documents/${id}`, { method: 'DELETE' })

export const reindexKBDocument = (id: number) =>
  request<{ queued: boolean }>(`/api/v1/knowledge/documents/${id}/reindex`, { method: 'POST' })

/** 按原件重新解析（图片全部重新识别，识别完自动保存新版本） */
export const reparseKBDocument = (id: number) =>
  request<KBReparseResult>(`/api/v1/knowledge/documents/${id}/reparse`, { method: 'POST' })

export const listKBVersions = (id: number) => request<{ versions: KBVersion[] }>(`/api/v1/knowledge/documents/${id}/versions`)

export const getKBVersion = (id: number, versionNo: number) =>
  request<KBVersion>(`/api/v1/knowledge/documents/${id}/versions/${versionNo}`)

/** 把旧版本的内容恢复成一个新版本（不改写历史） */
/** 某一版原件的地址（预览取内容、下载都用它；下载时加 ?download=1，后端记操作日志） */
export const kbVersionFilePath = (id: number, versionNo: number) => `/api/v1/knowledge/documents/${id}/versions/${versionNo}/file`

/** 某一版原件的信息（类型、大小、能不能看） */
export const getKBVersionFile = (id: number, versionNo: number) =>
  request<KBVersionFile>(`/api/v1/knowledge/documents/${id}/versions/${versionNo}/file/info`)

/** Excel 原件的一屏 */
export const getKBVersionSheet = (id: number, versionNo: number, sheet: string, first: number, limit = 200) =>
  request<SheetView>(
    `/api/v1/knowledge/documents/${id}/versions/${versionNo}/sheet?sheet=${encodeURIComponent(sheet)}&first=${first}&limit=${limit}`,
  )

/** draw.io / Visio 原件一页的简图 */
export const getKBVersionDiagram = (id: number, versionNo: number, page: number) =>
  request<DiagramView>(`/api/v1/knowledge/documents/${id}/versions/${versionNo}/diagram?page=${page}`)

export const restoreKBVersion = (id: number, versionNo: number) =>
  request<KBSaveResult>(`/api/v1/knowledge/documents/${id}/versions/${versionNo}/restore`, { method: 'POST' })

export const listKBTrash = (lib: KBLibrary) => request<{ items: KBTrashItem[] }>(`/api/v1/knowledge/trash?${libraryParams(lib)}`)

/** 彻底删除（不能恢复） */
export const purgeKBDocument = (id: number) => request<KBDocument>(`/api/v1/knowledge/trash/${id}`, { method: 'DELETE' })

// —— 知识库：检索、引用状态 ——

export const searchKB = (scope: Scope, query: string, mode: KBSearchMode = '', service = '') =>
  request<KBSearchResult>('/api/v1/knowledge/search', {
    method: 'POST',
    body: JSON.stringify({ project_id: scope.project_id, environment: scope.environment, service, query, mode }),
  })

// —— 设定 › 知识库 ——

export const getKBSettings = () => request<KBSettings>('/api/v1/knowledge/settings').then(tbFields)

export const testKBEmbedding = (input: KBEmbeddingInput) =>
  request<{ dims: number; latency_ms: number }>('/api/v1/knowledge/settings/embedding/test', {
    method: 'POST',
    body: JSON.stringify(input),
  })

/** 保存向量模型：换了模型会在后台重建全部向量，建好后自动切换，期间照常用旧的 */
export const saveKBEmbedding = (input: KBEmbeddingInput) =>
  request<{ rebuild: boolean }>('/api/v1/knowledge/settings/embedding', { method: 'PUT', body: JSON.stringify(input) })

export const disableKBEmbedding = () => request<void>('/api/v1/knowledge/settings/embedding', { method: 'DELETE' })

export const testKBRerank = (input: { url: string; model: string; api_key: string }) =>
  request<{ ok: boolean }>('/api/v1/knowledge/settings/rerank/test', { method: 'POST', body: JSON.stringify(input) })

/** 保存重排模型（clear 为 true 表示不用重排） */
export const saveKBRerank = (input: { url: string; model: string; api_key: string; clear?: boolean }) =>
  request<{ ok: boolean }>('/api/v1/knowledge/settings/rerank', { method: 'PUT', body: JSON.stringify(input) })

/** 用一张带随机数字的测试图片试一次图片理解模型 */
export const testKBVision = (input: KBVisionInput) =>
  request<KBVisionTestResult>('/api/v1/knowledge/settings/vision/test', { method: 'POST', body: JSON.stringify(input) })

/** 保存图片理解模型（先测试，通过才保存；clear=true 表示不用） */
export const saveKBVision = (input: KBVisionInput) =>
  request<KBVisionView>('/api/v1/knowledge/settings/vision', { method: 'PUT', body: JSON.stringify(input) })

/** 把已有文档里没识别过的图片排上识别 */
export const describeKBImages = () =>
  request<{ documents: number }>('/api/v1/knowledge/settings/vision/describe-existing', { method: 'POST' })

export const saveKBRetrieval = (input: KBRetrieval) =>
  request<KBRetrieval>('/api/v1/knowledge/settings/retrieval', { method: 'PUT', body: JSON.stringify(input) })

// —— 检索评估 ——

export const listKBEvalCases = (lib: KBLibrary) => request<{ cases: KBEvalCase[] }>(`/api/v1/knowledge/eval-cases?${libraryParams(lib)}`)

export interface KBEvalCaseInput {
  project_id: string
  environment: string
  question: string
  expected_doc_ids: number[]
  note: string
}

export const createKBEvalCase = (input: KBEvalCaseInput) =>
  request<KBEvalCase>('/api/v1/knowledge/eval-cases', { method: 'POST', body: JSON.stringify(input) })

export const updateKBEvalCase = (id: number, input: KBEvalCaseInput) =>
  request<KBEvalCase>(`/api/v1/knowledge/eval-cases/${id}`, { method: 'PUT', body: JSON.stringify(input) })

export const deleteKBEvalCase = (id: number) => request<void>(`/api/v1/knowledge/eval-cases/${id}`, { method: 'DELETE' })

export const runKBEval = (lib: KBLibrary) => request<KBEvalReport>(`/api/v1/knowledge/eval/run?${libraryParams(lib)}`, { method: 'POST' })

// —— 登录、账号、操作日志、数据库 ——

export const getMe = () => request<Me>('/api/v1/me')

// —— 账号（用户管理只有根账号能用）——
export const login = (username: string, password: string) =>
  request<{ token: string; expires_at: string; me: Me }>('/api/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  })
export const logout = () => request<void>('/api/v1/auth/logout', { method: 'POST' })
export const changeMyPassword = (oldPassword: string, newPassword: string) =>
  request<Me>('/api/v1/me/password', { method: 'PUT', body: JSON.stringify({ old_password: oldPassword, new_password: newPassword }) })
export const listUsers = () => request<{ users: User[] }>('/api/v1/users')
export const createUser = (input: UserInput) => request<User>('/api/v1/users', { method: 'POST', body: JSON.stringify(input) })
export const updateUser = (id: number, patch: { display_name?: string; role?: Role; disabled?: boolean }) =>
  request<User>(`/api/v1/users/${id}`, { method: 'PATCH', body: JSON.stringify(patch) })
export const resetUserPassword = (id: number, password: string) =>
  request<User>(`/api/v1/users/${id}/password`, { method: 'PUT', body: JSON.stringify({ password }) })

export interface AuditQuery {
  actor?: string
  action?: string
  from?: Date
  to?: Date
  beforeId?: number
  limit?: number
}

export function listAuditLogs(query: AuditQuery = {}) {
  const params = new URLSearchParams()
  if (query.actor?.trim()) params.set('actor', query.actor.trim())
  if (query.action?.trim()) params.set('action', query.action.trim())
  if (query.from) params.set('from', toRFC3339(query.from))
  if (query.to) params.set('to', toRFC3339(query.to))
  if (query.beforeId) params.set('before_id', String(query.beforeId))
  if (query.limit) params.set('limit', String(query.limit))
  return request<{ logs: AuditLog[] }>(`/api/v1/audit-logs?${params}`)
}

export const getDatabaseInfo = () => request<DatabaseInfo>('/api/v1/database')
export const testDatabase = (input: DatabaseSwitchInput) =>
  request<DatabaseProbe>('/api/v1/database/test', { method: 'POST', body: JSON.stringify(input) })
export const switchDatabase = (input: DatabaseSwitchInput) =>
  request<DatabaseLocation>('/api/v1/database/switch', { method: 'POST', body: JSON.stringify(input) })

// ---- 知识库平台自己的接口（knowledge.html 用） ----

export const getKBInfo = () => request<KBPlatformInfo>('/api/v1/info')

export const listKBProjects = () => request<{ projects: KBProject[] }>('/api/v1/projects')

/** 项目和库的增删改：和 Agent 资源登记同一个接口（只有项目和环境两种） */
export const changeKBLibraries = (change: Record<string, unknown>) =>
  request<{ ok: boolean }>('/api/v1/inventory/changes', { method: 'POST', body: JSON.stringify(change) })

export const listAPITokens = () => request<{ tokens: APIToken[] }>('/api/v1/tokens')

/** projects：只允许这些项目（知识库平台被几套 SimpleOps Agent 共用时填；空 = 所有项目） */
export const createAPIToken = (name: string, role: string, projects: string[] = []) =>
  request<{ token: APIToken; raw: string }>('/api/v1/tokens', { method: 'POST', body: JSON.stringify({ name, role, projects }) })

export const revokeAPIToken = (id: number) => request<APIToken>(`/api/v1/tokens/${id}`, { method: 'DELETE' })
/** 删掉一个已作废的令牌记录（还能用的要先作废） */
export const deleteAPITokenRecord = (id: number) => request<void>(`/api/v1/tokens/${id}/record`, { method: 'DELETE' })
