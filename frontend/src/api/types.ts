// 前后端共用的数据结构。字段名和后端 Go 结构体的 json 标签一一对应。

/** 项目 + 环境 */
export interface Scope {
  project_id: string
  environment: string
  project_name: string
  environment_name: string
  timezone: string
  /** 环境色点的颜色（用户在环境卡片上选）：red / orange / yellow / green / blue / gray，没选为空（灰色） */
  color?: string
  /** 没有人提问时（自动调查、任务）答复用的语言：zh / en，没选为空（中文） */
  answer_language?: string
  /** 环境的说明 */
  description?: string
  /** 项目的说明 */
  project_description?: string
  /** 不允许从别的环境来查这个环境 */
  isolated?: boolean
}

/** 会话文件夹 */
export interface Folder {
  id: number
  project_id: string
  environment: string
  name: string
}

// —— 知识库（设计见 docs/design/12 第 3 节） ——

/** 知识库目录（parent_id 为空表示在根目录下） */
/**
 * 知识库里的一个“库”（docs/design/19）：每个环境一个环境库（只有这个环境查得到），
 * 每个项目一个通用库（environment 为空，项目的所有环境都查得到）。每个库有自己的目录树和回收站。
 */
export interface KBLibrary {
  project_id: string
  /** 环境 ID；空字符串表示项目通用库 */
  environment: string
}

export interface KBFolder {
  id: number
  project_id: string
  /** 所在的库：环境 ID，空表示通用库 */
  environment: string
  parent_id: number | null
  name: string
  /** 从 Git 同步：绑定的文件夹和同步建出的子文件夹都记着来源 ID，页面上只读 */
  sync_source_id?: number | null
  created_by: string
  created_at: string
  updated_at: string
}

/** 文档状态：draft 草稿（例如故障复盘，审核后才能被检索）、published 已发布 */
export type KBStatus = 'draft' | 'published'
/** 索引状态：ok 正常、indexing 正在建索引、partial 只有关键词（向量没算完）、failed 失败 */
export type KBIndexStatus = 'ok' | 'indexing' | 'partial' | 'failed'

/** 知识库文档（列表里的一行） */
export interface KBDocument {
  id: number
  project_id: string
  folder_id: number | null
  title: string
  /** 所在的库：环境 ID（只有这个环境查得到），空表示项目通用库（所有环境都查得到） */
  environment: string
  /** 适用服务，空数组表示不限 */
  services: string[]
  owner: string
  /** 核实周期（天），0 表示用全局默认 */
  review_days: number
  last_verified_at: string | null
  status: KBStatus
  /** upload / editor / incident / git */
  origin: string
  origin_ref: string
  current_version_id: number | null
  pending_version_id: number | null
  index_status: KBIndexStatus
  index_error: string
  created_by: string
  updated_by: string
  created_at: string
  updated_at: string
  deleted_at?: string
  deleted_by?: string
  current_version_no: number
  chunk_count: number
  /** 超过核实周期没有核实（“可能过期”） */
  outdated: boolean
  /** 当前版本原件的类型（没有原件时为空）和正文格式 */
  file_kind?: string
  format?: string
  /** 最新一版上传时的文件名（带扩展名），页面上新建的为空；display_name 是标题带上扩展名（值班手册.docx） */
  file_name?: string
  display_name?: string
  review_due: string | null
  /** 当前版本的向量覆盖；null 表示没配置向量模型，只用关键词检索 */
  vectors: KBVectorCoverage | null
  /** 图片理解的进度（docs/design/18）：none 没有要识别的、pending 排队中、running 识别中、done 识别完、failed 出错 */
  image_status: KBImageStatus
  /** 这一版要识别几张图、识别好了几张 */
  image_total: number
  image_done: number
  image_error: string
}

export type KBImageStatus = 'none' | 'pending' | 'running' | 'done' | 'failed' | ''

/** 文档当前版本的片段在使用中的向量模型里算了多少向量 */
export interface KBVectorCoverage {
  provider: string
  model: string
  embedded: number
  total: number
}

/** 一种敏感信息的数量，以及是否已打码 */
export interface SensitiveCount {
  kind: string
  count: number
  masked: boolean
}

/** 检测到的一处敏感信息（preview 是打码后的那一行） */
export interface SensitiveFinding {
  line: number
  kind: string
  preview: string
}

/** 文档的一个版本 */
export interface KBVersion {
  id: number
  document_id: number
  version_no: number
  content?: string
  content_hash: string
  source_name: string
  note: string
  sensitive: SensitiveCount[] | null
  chunk_count: number
  created_by: string
  created_at: string
  /** 这一版的原件（上传的文件）；在页面上编写的文字没有 */
  file_sha256?: string
  /** 原件类型：markdown / code / csv / docx / xlsx / pptx / pdf / image / drawio / visio，没有原件时为空 */
  file_kind: string
  file_size: number
  /** 正文格式：markdown，或 code（代码原文，带行号显示） */
  format: string
  language: string
  /** 正文是按原件解析出来的（上传、图片理解完成、重新解析）；在线编辑过的为 false */
  parsed?: boolean
}

/** 片段在原文里的位置 */
export interface KBChunkRef {
  seq: number
  heading: string
  start_line: number
  end_line: number
  /** 原件里的位置，见 KnowledgeRef.locator */
  locator?: string
}

/** 原件信息（GET /knowledge/documents/:id/versions/:no/file/info） */
export interface KBVersionFile {
  document_id: number
  title: string
  version_no: number
  source_name: string
  sha256: string
  kind: string
  mime: string
  size: number
  /** 文字版打码的处数（原件里是原文） */
  masked: number
}

/** Excel 的一屏（预览画表格用） */
/** draw.io / Visio 原件一页的简图（按原图位置只画方框、文字和连线） */
export interface DiagramView {
  /** 每页的名字 */
  pages: string[]
  /** 这是第几页，从 1 开始 */
  page: number
  nodes: number
  edges: number
  svg: string
}

export interface SheetView {
  sheets: { name: string; hidden: boolean }[]
  sheet: string
  first_row: number
  rows: { row: number; cells: SheetCell[] }[]
  columns: number
  col_widths: number[]
  merges: { r1: number; c1: number; r2: number; c2: number }[]
  more_rows: boolean
}

/** 一个单元格：v 值、b 加粗、bg 底色、c 字色、align 对齐 */
export interface SheetCell {
  v?: string
  b?: boolean
  bg?: string
  c?: string
  align?: string
}

/** 打开一篇文档时看到的内容（version 是显示的版本：有正在建索引的新版本时是新版本） */
export interface KBDocumentView extends KBDocument {
  folder_path: string[]
  /** 文档在知识库里的路径，以知识库为根：/运维手册/数据库/主库切换.docx（跟着所在目录和文件名算，移动后自动变） */
  path?: string
  version: KBVersion | null
  chunks: KBChunkRef[] | null
  /** 在 Git 同步的文件夹里：正文、位置只能在 Git 上改 */
  synced?: boolean
  /** 同步来的文档的来源：仓库、分支、路径、提交，link 是“在 Git 中打开” */
  git?: KBGitDocInfo
}

// —— 知识库更新策略：Git 同步（docs/design/26）——

export interface KBGitDocInfo {
  source_id: number
  source_name: string
  repo_url: string
  branch: string
  path: string
  commit: string
  link?: string
  synced_at: string
}

/** 同步时间：每天 / 每周几的 HH:MM（环境时区），或只手动 */
export interface KBGitSchedule {
  every: 'day' | 'week' | 'manual'
  time?: string
  weekdays?: number[]
}

/** Git 来源：知识库的一个文件夹绑定仓库的一个目录 */
export interface KBGitSource {
  id: number
  project_id: string
  environment: string
  folder_id: number
  folder_name?: string
  name: string
  repo_url: string
  branch: string
  path: string
  /** 生成“在 Git 中打开”链接用：空是按地址猜、github、gitlab、gitea、none（不生成） */
  platform: string
  include_code: boolean
  username: string
  credential_ref: string
  schedule: KBGitSchedule
  /** failure 只在失败时（默认）/ always 每次 / none 不通知 */
  notify_mode: string
  notify_environment: string
  enabled: boolean
  next_run_at: string | null
  last_commit: string
  last_synced_at: string | null
  /** done / partial / failed，空是还没同步过 */
  last_status: string
  last_error: string
  documents: number
  /** 正在排队或同步的那一次 */
  running?: KBGitRun | null
  created_by: string
  updated_at: string
}

/** 绑定、修改来源时填的内容 */
export interface KBGitInput {
  name: string
  folder_id?: number | null
  new_folder?: string
  repo_url: string
  branch: string
  path: string
  platform: string
  include_code: boolean
  username: string
  credential_ref: string
  schedule: KBGitSchedule
  notify_mode: string
  notify_environment: string
  enabled?: boolean
}

export interface KBGitItem {
  path: string
  /** created / updated / deleted / skipped / failed */
  action: string
  document_id?: number
  reason?: string
}

/** 一次同步 */
export interface KBGitRun {
  id: number
  source_id: number
  /** schedule 定时 / catchup 补跑 / manual 手动 */
  trigger: string
  triggered_by: string
  /** queued / running / done / partial / failed */
  status: string
  commit_sha: string
  created_count: number
  updated_count: number
  deleted_count: number
  unchanged_count: number
  skipped_count: number
  failed_count: number
  ignored_count: number
  items?: KBGitItem[] | null
  error: string
  notify_result: string
  created_at: string
  started_at: string | null
  finished_at: string | null
}

/** “测试连接”的结果 */
export interface KBGitTestResult {
  commit: string
  files: number
  ignored: number
  too_large: number
  samples: string[]
  link?: string
}

/** 保存的结果：内容没变时 unchanged 为 true、version 为空 */
export interface KBSaveResult {
  document: KBDocument
  version?: KBVersion
  unchanged: boolean
  sensitive: SensitiveCount[] | null
}

/** 发现敏感信息时怎么处理：''（先问）/ mask 打码 / keep 原样保存 */
export type SensitiveMode = '' | 'mask' | 'keep'

/** 上传的一个文件的结果 */
export interface KBUploadItem {
  name: string
  action: 'created' | 'updated' | 'unchanged' | 'skipped' | 'failed'
  document_id?: number
  version_no?: number
  /** 认出的文件类型（docx、pdf、code……） */
  kind?: string
  sensitive?: SensitiveCount[]
  /** 解析时的提示（例如只导入了前 N 行） */
  warnings?: string[]
  /** 要在后台交给图片理解模型识别的图片张数（识别完自动保存成新版本） */
  images_pending?: number
  reason?: string
}

/** 按原件重新解析的结果 */
export interface KBReparseResult {
  /** 要在后台识别的图片张数（识别完自动保存成新版本） */
  images_pending: number
  /** 已经直接保存了新版本（没有要识别的图片时） */
  saved: boolean
  /** 解析出来和现在的正文一样 */
  unchanged: boolean
}

export interface KBUploadResult {
  items: KBUploadItem[]
  counts: Record<string, number>
}

/** 回收站里的一篇文档 */
export interface KBTrashItem extends KBDocument {
  folder_path: string[]
  purge_at: string
}

/** 检索方式：'' 自动、keyword 只用关键词、vector 只用向量、hybrid 混合、hybrid_rerank 混合 + 重排 */
export type KBSearchMode = '' | 'keyword' | 'vector' | 'hybrid' | 'hybrid_rerank'

/** 检索到的一段 */
export interface KBHit {
  chunk_id: number
  document_id: number
  version_id: number
  version_no: number
  seq: number
  title: string
  heading: string
  content: string
  start_line: number
  end_line: number
  score: number
  matched_by: string[] | null
  owner: string
  last_verified_at: string | null
  outdated: boolean
  /** 原件里的位置、正文格式、代码语言、原件类型 */
  locator?: string
  format?: string
  language?: string
  file_kind?: string
  /** 原件的文件名（带扩展名）和文档在知识库里的路径 */
  file_name?: string
  path?: string
  /** 所在的库：环境 ID，空表示通用库 */
  environment?: string
}

export interface KBSearchResult {
  hits: KBHit[] | null
  mode: KBSearchMode
  notes: string[] | null
}

/** 向量模型（一个“代次”：换模型就是新代次，后台重建完再切换） */
export interface KBGeneration {
  id: number
  provider: string
  base_url: string
  model: string
  dims: number
  batch_size: number
  has_key: boolean
  /** building / active / retired / failed */
  status: string
  total: number
  done: number
  error: string
  created_by: string
  created_at: string
  activated_at: string | null
}

export interface KBEmbeddingPreset {
  id: string
  name: string
  base_url: string
  model: string
  dims: number
  batch_size: number
  send_dims: boolean
  need_key: boolean
  note: string
  /** 本地开源模型（数据不出内网），页面上单独一组 */
  local?: boolean
}

export interface KBRerankPreset {
  id: string
  name: string
  url: string
  model: string
  note?: string
  local?: boolean
}

export interface KBRetrieval {
  top_k: number
  candidates: number
  review_days: number
  purge_days: number
}

/** 设定 › 知识库 */
export interface KBSettings {
  active: KBGeneration | null
  building: KBGeneration | null
  last_failed: KBGeneration | null
  rerank: { url: string; model: string; has_key: boolean }
  retrieval: KBRetrieval
  stats: { documents: number; drafts: number; chunks: number; embeddings: number }
  iterative_scan: boolean
  embedding_providers: KBEmbeddingPreset[]
  rerank_providers: KBRerankPreset[]
  /** 图片理解模型（docs/design/18） */
  vision: KBVisionView
  vision_providers: KBVisionPreset[]
}

export interface KBVisionPreset {
  id: string
  name: string
  base_url: string
  model: string
  need_key: boolean
  note: string
  local?: boolean
}

/** 图片理解模型的现状 */
export interface KBVisionView {
  enabled: boolean
  provider: string
  /** 图片会发送给谁（厂商名，自定义时是接口的域名） */
  vendor: string
  base_url: string
  model: string
  has_key: boolean
  /** 缓存了几张图片的识别结果 */
  cached_images: number
  /** 正在排队或识别的文档、识别出错的文档 */
  pending_docs: number
  failed_docs: number
}

/** 图片理解模型的配置（api_key 留空表示沿用已保存的；clear 为 true 表示不用） */
export interface KBVisionInput {
  provider: string
  base_url: string
  model: string
  api_key: string
  clear?: boolean
}

/** 用测试图片试一次的结果：图里有一个随机 4 位数，模型认对了 found 才是 true */
export interface KBVisionTestResult {
  code: string
  found: boolean
  reply: string
  latency_ms: number
  tokens: number
}

/** 向量模型的配置（api_key 留空表示沿用已保存的） */
export interface KBEmbeddingInput {
  provider: string
  base_url: string
  model: string
  dims: number
  batch_size: number
  api_key: string
}

/** 评估题：一个问题，以及应该检索到的文档 */
export interface KBEvalCase {
  id: number
  project_id: string
  environment: string
  question: string
  expected_doc_ids: number[]
  note: string
  created_by: string
  created_at: string
  updated_at: string
}

export interface KBEvalModeSummary {
  mode: KBSearchMode
  label: string
  available: boolean
  note: string
  hit_rate: number
  mrr: number
}

export interface KBEvalCaseResult {
  case_id: number
  question: string
  expected_doc_ids: number[]
  /** 每种方式下第一个正确文档的名次，0 表示前几名里没有 */
  ranks: Record<string, number>
  found: Record<string, string[]>
}

export interface KBEvalReport {
  ran_at: string
  top_k: number
  modes: KBEvalModeSummary[]
  cases: KBEvalCaseResult[]
}

// —— 登录、账号、操作日志、数据库 ——

/** 角色：viewer 只读、operator 运维、admin 管理员 */
export type Role = 'viewer' | 'operator' | 'admin'

/** 当前登录的是谁（GET /api/v1/me） */
export interface Me {
  /** 账号 id；安装令牌和本机开发模式为 0 */
  user_id: number
  /** 登录用户名（操作日志里记的就是它） */
  name: string
  display_name: string
  role: Role
  role_label: string
  /** 根账号 SimpleOps：只有它能管理用户 */
  root: boolean
  /** 还在用初始密码，必须先改密码才能用别的功能 */
  must_change_password: boolean
  /** 服务器上的脚本用安装令牌调用（网页上一般不会出现） */
  install: boolean
  /** 没有配置安装令牌（只适合本机开发，不用登录） */
  dev: boolean
  /** 可以在配置里关掉的功能（旧版本没有这个字段时都算开着） */
  features?: { dev_assistant?: boolean }
}

/** 一个登录账号（用户管理页面，只有根账号能看） */
export interface User {
  id: number
  username: string
  display_name: string
  role: Role
  is_root: boolean
  must_change_password: boolean
  created_by: string
  created_at: string
  updated_at: string
  password_changed_at: string | null
  last_login_at: string | null
  disabled_at: string | null
}

/** 新建账号时填的内容 */
export interface UserInput {
  username: string
  display_name: string
  role: Role
  /** 初始密码，本人第一次登录后必须改 */
  password: string
}

export interface AuditLog {
  id: number
  at: string
  actor: string
  role: Role
  action: string
  target_type: string
  target_id: string
  summary: string
  detail: unknown
  ip: string
}

export interface DatabaseProblem {
  level: 'fail' | 'warn'
  message: string
}

export interface DatabaseInfo {
  mode: 'builtin' | 'external'
  report: {
    target: string
    server: string
    server_num: number
    encoding: string
    timezone: string
    user: string
    schema: string
    can_create: boolean
    vector_version: string
    vector_on_disk: string
    problems: DatabaseProblem[] | null
  }
  latency_ms: number
  migrations: { current: number; latest: number; pending: { version: number; name: string }[] | null } | null
  size_bytes: number
  pool: { max_open: number; open: number; in_use: number; idle: number }
  backup: { at: string; file: string; bytes: number; ok: boolean; message: string; kept: number } | null
  backups: { name: string; bytes: number; at: string }[] | null
  backup_dir: string
  checked_at: string
  /** 存储位置和更换数据库地址的情况 */
  location?: DatabaseLocation
}

/** 一个数据库地址（不含密码） */
export interface DatabaseAddressView {
  install: boolean
  target: string
  user: string
  set_at?: string
  by?: string
}

/** 最近一次更换数据库地址的结果 */
export interface DatabaseSwitchResult {
  at: string
  kind: 'switch' | 'back' | 'install'
  ok: boolean
  from: string
  to: string
  by: string
  message?: string
}

/** 正在进行的切换 */
export interface DatabaseSwitchProgress {
  phase: '' | 'draining' | 'restarting'
  kind?: string
  to?: string
  since?: string
  deadline?: string
  turns: number
  jobs: number
  error?: string
}

/** 现在数据存在哪里（GET /database/switch，GET /database 的 location） */
export interface DatabaseLocation {
  host: string
  port: number
  database: string
  user: string
  target: string
  /** install：安装时的地址；switched：换过的地址 */
  source: 'install' | 'switched'
  set_at?: string
  by?: string
  install_target?: string
  previous?: DatabaseAddressView
  last?: DatabaseSwitchResult
  progress: DatabaseSwitchProgress
}

/** 页面上填的新地址：整串连接串，或分项填 */
export interface DatabaseSwitchInput {
  use?: '' | 'previous'
  url?: string
  host?: string
  port?: number
  database?: string
  user?: string
  password?: string
  sslmode?: string
  root_password?: string
  confirm_database?: string
}

/** 测试新地址的结果 */
export interface DatabaseProbe {
  host: string
  port: number
  database: string
  user: string
  target: string
  connected: boolean
  ok: boolean
  server: string
  vector_version: string
  latency_ms: number
  problems: DatabaseProblem[]
  schema: { current: number; latest: number; pending: number }
  contents: {
    kind: 'empty' | 'simpleops' | 'other' | ''
    tables: number
    users: number
    documents: number
    conversations: number
    models: number
    incidents: number
    clashes?: string[]
  }
  /** database：同一个库换个连法；identical：和现在一模一样 */
  same: '' | 'database' | 'identical'
  keys: { total: number; readable: number }
}

// —— 模型设置 ——

/** 一个模型在某个时间段的 token 用量。对应后端 usage.ModelUsage */
export interface ModelUsage {
  label: string // “厂商 · 模型”
  provider: string
  model: string
  input_tokens: number
  output_tokens: number
  turns: number // 几轮对话
  calls: number // 调用了几次模型
}

/** 用量汇总 */
export interface UsageSummary {
  from?: string
  to?: string
  models: ModelUsage[] // 按总用量从多到少
  total: ModelUsage
}

/** 按小时 / 天 / 周 / 月统计的粒度（只能查 31 天以内） */
export type UsageBucket = 'hour' | 'day' | 'week' | 'month'

/** 一个时间格子里的用量。date 是格子的开始（按请求的时区；周从周一开始）：按天 / 周 / 月是 YYYY-MM-DD，按小时是 YYYY-MM-DD HH:00 */
export interface UsagePoint {
  date: string
  input_tokens: number
  output_tokens: number
  turns: number
  calls: number
}

/** 一个模型的按时间用量；只列有用量的格子，没有用量的日子由页面补 0。对应后端 usage.ModelSeries */
export interface UsageModelSeries {
  label: string
  provider: string
  model: string
  points: UsagePoint[]
}

/** 按时间的用量（GET /api/v1/usage/timeline） */
export interface UsageTimeline {
  bucket: UsageBucket
  timezone: string
  models: UsageModelSeries[]
}

// —— 凭据（Git 来源的只读令牌，管理员） ——

/** 一个凭据（只有名字，没有内容） */
export interface Credential {
  name: string
  ref: string
  size: number
  updated_at: string
  /** 哪些 Git 来源在用这个凭据 */
  used_by?: CredentialUse[]
}

/** 用到某个凭据的一处：kind 是 git_source，scope 是“项目/环境”（项目通用库只有项目） */
export interface CredentialUse {
  scope: string
  kind: string
  id: string
  name?: string
}

// ---- 知识库平台 ----

export interface KBPlatformInfo {
  product: string
  version: string
  public_url: string
  principal: { name: string; role: string }
  inventory_writable?: boolean
}

export interface KBProject {
  id: string
  name: string
  description?: string
  environments: { id: string; name: string; color?: string; timezone: string }[]
}

export interface APIToken {
  id: number
  name: string
  role: 'viewer' | 'operator'
  /** 只允许这些项目；空 = 所有项目 */
  projects?: string[]
  token_hint: string
  created_by: string
  created_at: string
  last_used_at: string | null
  revoked_at: string | null
}
