import type { components } from './schema'

export type Schema = components['schemas']
export type User = Schema['User']
export type AIArtifact = Schema['AIArtifact']
export type AIKind = Schema['AIKind']
export type LinkedAccount = Schema['LinkedAccount']
export type ShareLink = Schema['ShareLink']
export type Domain = Schema['Domain']
export type Point = Schema['Point']
export type PointOption = Schema['PointOption']
export type Relation = Schema['Relation']
export type Graph = Schema['Graph']
export type LearningLog = Schema['LearningLog']
export type Mastery = Schema['Mastery']
export type Overview = Schema['Overview']
export type AdminStats = Schema['AdminStats']
export type TokenResponse = Schema['TokenResponse']
export type PluginInstallation = Schema['PluginInstallation']
export type PluginOperation = Schema['PluginOperation']
export type ContentChannel = Schema['ContentChannel']
export type ContentItem = Schema['ContentItem']
export type ContentSyncRun = Schema['ContentSyncRun']
export type LanguageProfile = Schema['LanguageProfile']
export type LanguageMetrics = Schema['LanguageMetrics']
export type LanguageSummary = Schema['LanguageSummary']
export type LanguageVocabItem = Schema['LanguageVocabItem']
export type LanguageVocabBook = Schema['LanguageVocabBook']
export type LanguageVocabBookBrief = Schema['LanguageVocabBookBrief']
export type LanguageCatalogBook = Schema['LanguageCatalogBook']
export type LanguageDatasetPreset = Schema['LanguageDatasetPreset']
export type LanguageVendorFile = Schema['LanguageVendorFile']
export type LanguageVendorCatalog = Schema['LanguageVendorCatalog']
export type LanguageTagSummary = Schema['LanguageTagSummary']
export type LanguageImportResult = Schema['LanguageImportResult']
export type LanguageStudySession = Schema['LanguageStudySession']
export type LanguageGrammarTopic = Schema['LanguageGrammarTopic']
export type Textbook = Schema['Textbook']
export type TextbookCatalogEntry = Schema['TextbookCatalogEntry']
export type TextbookCatalogResponse = Schema['TextbookCatalogResponse']
export type TextbookIndexSyncResult = Schema['TextbookIndexSyncResult']
export type TextbookImportInput = Schema['TextbookImportInput']
export type TextbookUpdateInput = Schema['TextbookUpdateInput']
export type TextbookLogStudyInput = Schema['TextbookLogStudyInput']
export type English1000hOverview = Schema['English1000hOverview']
export type English1000hLessonDetail = Schema['English1000hLessonDetail']
export type English1000hLessonCatalogItem = Schema['English1000hLessonCatalogItem']
export type English1000hAudioClip = Schema['English1000hAudioClip']
export type English1000hDrill = Schema['English1000hDrill']
export type English1000hDrillInput = Schema['English1000hDrillInput']
export type English1000hKeyPhrase = Schema['English1000hKeyPhrase']
export type English1000hRewriteResult = Schema['English1000hRewriteResult']
export type VocabReviewOutcome = 'known' | 'fuzzy' | 'forgot' | 'mastered'
export type VocabStudyMode = 'due_and_new' | 'due_only' | 'new_only' | 'all'

export type Page<T> = { items: T[]; total: number; page: number; page_size: number }

const API_ROOT = '/api/v1'
const TOKEN_KEY = 'alcor.access_token'
const ACT_AS_KEY = 'alcor.act_as_user_id'

export class ApiError extends Error {
  constructor(
    message: string,
    readonly code = 'request_failed',
    readonly requestId = '',
  ) {
    super(message)
  }
}

export const tokenStore = {
  get: () => sessionStorage.getItem(TOKEN_KEY),
  set: (token: string) => sessionStorage.setItem(TOKEN_KEY, token),
  clear: () => {
    sessionStorage.removeItem(TOKEN_KEY)
    sessionStorage.removeItem(ACT_AS_KEY)
  },
}

export const actAsStore = {
  get: (): number | null => {
    const raw = sessionStorage.getItem(ACT_AS_KEY)
    if (!raw) return null
    const id = Number(raw)
    return Number.isFinite(id) && id > 0 ? id : null
  },
  set: (userId: number | null) => {
    if (!userId) sessionStorage.removeItem(ACT_AS_KEY)
    else sessionStorage.setItem(ACT_AS_KEY, String(userId))
  },
}

function queryString(params?: Record<string, unknown>) {
  if (!params) return ''
  const search = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') search.set(key, String(value))
  })
  const text = search.toString()
  return text ? `?${text}` : ''
}

export async function request<T>(
  path: string,
  options: RequestInit & { query?: Record<string, unknown>; skipActAs?: boolean; responseType?: 'blob' } = {},
): Promise<T> {
  const token = tokenStore.get()
  const actAs = options.skipActAs ? null : actAsStore.get()
  const isFormData = typeof FormData !== 'undefined' && options.body instanceof FormData
  const response = await fetch(`${API_ROOT}${path}${queryString(options.query)}`, {
    ...options,
    headers: {
      ...(options.body && !isFormData ? { 'Content-Type': 'application/json' } : {}),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(actAs ? { 'X-Act-As-User': String(actAs) } : {}),
      ...options.headers,
    },
  })
  if (response.status === 204) return undefined as T
  if (response.ok && options.responseType === 'blob') return await response.blob() as T
  const payload = await response.json().catch(() => ({}))
  if (!response.ok) {
    if (response.status === 401) tokenStore.clear()
    throw new ApiError(payload.error?.message || '请求失败', payload.error?.code, payload.request_id)
  }
  return payload.data as T
}

export const api = {
  speechProviders: (code: string) => request<Schema['SpeechProvider'][]>('/speech/providers', { query: { language_code: code } }),
  speechPreference: (code: string) => request<Schema['SpeechPreference']>(`/speech/preferences/${encodeURIComponent(code)}`),
  saveSpeechPreference: (code: string, body: Schema['SpeechPreference']) => request<Schema['SpeechPreference']>(`/speech/preferences/${encodeURIComponent(code)}`, { method: 'PUT', body: JSON.stringify(body) }),
  synthesizeSpeech: (body: Schema['SpeechInput'], signal: AbortSignal) => request<Blob>('/speech/synthesize', { method: 'POST', body: JSON.stringify(body), signal, responseType: 'blob' }),
  aiModels: () => request<Schema['AIModels']>('/ai/models'),
  studyLessons: (pointId: number, page = 1) => request<Page<Schema['StudyLesson']>>('/study/lessons', { query: { point_id: pointId, page, page_size: 6 } }),
  studyLesson: (id: number) => request<Schema['StudyLesson']>(`/study/lessons/${id}`),
  createStudyLesson: (body: Schema['StudyLessonInput']) => request<Schema['StudyLesson']>('/study/lessons', { method: 'POST', body: JSON.stringify(body) }),
  studyPractices: (pointId: number, page = 1) => request<Page<Schema['StudyPractice']>>('/study/practices', { query: { point_id: pointId, page, page_size: 6 } }),
  studyPractice: (id: number) => request<Schema['StudyPractice']>(`/study/practices/${id}`),
  createStudyPractice: (body: Schema['StudyPracticeInput']) => request<Schema['StudyPractice']>('/study/practices', { method: 'POST', body: JSON.stringify(body) }),
  studyAttempts: (id: number, page = 1) => request<Page<Schema['StudyAttempt']>>(`/study/practices/${id}/attempts`, { query: { page, page_size: 6 } }),
  submitStudyPractice: (id: number, body: { idempotency_key: string; answers: Record<string, string> }) => request<Schema['StudyAttempt']>(`/study/practices/${id}/attempts`, { method: 'POST', body: JSON.stringify(body) }),
  selfAssessStudy: (id: number, assessments: Record<string, 'understood' | 'review'>) => request<Schema['StudyAttempt']>(`/study/attempts/${id}/self-assessment`, { method: 'PUT', body: JSON.stringify({ assessments }) }),
  recordStudyAttempt: (id: number, durationMinutes: number) => request<Schema['StudyAttempt']>(`/study/attempts/${id}/learning-log`, { method: 'POST', body: JSON.stringify({ duration_minutes: durationMinutes }) }),
  aiContext: () => request<Schema['AIContext']>('/ai/context-preview'),
  aiGenerate: (body: Schema['AIGenerateInput']) => request<AIArtifact>('/ai/generate', { method: 'POST', body: JSON.stringify(body) }),
  aiArtifacts: (query: { kind?: AIKind; page?: number }) => request<Page<AIArtifact>>('/ai/artifacts', { query }),
  aiArtifact: (id: number) => request<AIArtifact>(`/ai/artifacts/${id}`),
  aiDelete: (id: number) => request<void>(`/ai/artifacts/${id}`, { method: 'DELETE' }),
  aiUpdateItem: (id: number, index: number, done: boolean, recordLearning = false) => request<AIArtifact>(`/ai/artifacts/${id}/plan-items`, { method: 'PUT', body: JSON.stringify({ index, done, record_learning: recordLearning }) }),
  login: (body: { username: string; password: string }) =>
    request<TokenResponse>('/auth/login', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  register: (body: Record<string, unknown>) =>
    request<TokenResponse>('/auth/register', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  authOptions: () => request<{ allow_register: boolean }>('/auth/options', { skipActAs: true }),
  me: (skipActAs = false) => request<User>('/auth/me', { skipActAs }),
  updateProfile: (body: Record<string, unknown>) =>
    request<User>('/auth/profile', { method: 'PUT', body: JSON.stringify(body) }),
  changePassword: (body: { old_password: string; new_password: string }) =>
    request<void>('/auth/password', { method: 'PUT', body: JSON.stringify(body), skipActAs: true }),
  linkedAccounts: () => request<LinkedAccount[]>('/family/accounts', { skipActAs: true }),
  createChild: (body: Record<string, unknown>) =>
    request<User>('/family/children', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  updateChild: (id: number, body: Record<string, unknown>) =>
    request<User>(`/family/children/${id}`, { method: 'PUT', body: JSON.stringify(body), skipActAs: true }),
  removeRelation: (id: number) =>
    request<void>(`/family/relations/${id}`, { method: 'DELETE', skipActAs: true }),
  shareLinks: () => request<ShareLink[]>('/family/shares', { skipActAs: true }),
  createShareLink: (body: Record<string, unknown>) =>
    request<ShareLink>('/family/shares', { method: 'POST', body: JSON.stringify(body) }),
  previewShareLink: (token: string) =>
    request<ShareLink>(`/family/shares/preview/${encodeURIComponent(token)}`, { skipActAs: true }),
  acceptShareLink: (body: { token: string; relation_label?: string }) =>
    request<LinkedAccount>('/family/shares/accept', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  revokeShareLink: (id: number) =>
    request<void>(`/family/shares/${id}`, { method: 'DELETE', skipActAs: true }),
  overview: () => request<Overview>('/dashboard/overview'),
  domains: () => request<Domain[]>('/knowledge/domains'),
  createCustomDomain: (body: Record<string, unknown>) =>
    request<Domain>('/knowledge/custom/domains', { method: 'POST', body: JSON.stringify(body) }),
  updateCustomDomain: (id: number, body: Record<string, unknown>) =>
    request<Domain>(`/knowledge/custom/domains/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteCustomDomain: (id: number) =>
    request<void>(`/knowledge/custom/domains/${id}`, { method: 'DELETE' }),
  createCustomPoint: (body: Record<string, unknown>) =>
    request<Point>('/knowledge/custom/points', { method: 'POST', body: JSON.stringify(body) }),
  updateCustomPoint: (id: number, body: Record<string, unknown>) =>
    request<Point>(`/knowledge/custom/points/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteCustomPoint: (id: number) =>
    request<void>(`/knowledge/custom/points/${id}`, { method: 'DELETE' }),
  applyKnowledgeTemplate: (template: 'child_k12' | 'adult_career') =>
    request<Domain[]>('/knowledge/templates/apply', { method: 'POST', body: JSON.stringify({ template }) }),
  languageOverview: () => request<LanguageSummary[]>('/language/overview'),
  createLanguageProfile: (body: Record<string, unknown>) =>
    request<LanguageSummary>('/language/profiles', { method: 'POST', body: JSON.stringify(body) }),
  updateLanguageProfile: (code: string, body: Record<string, unknown>) =>
    request<LanguageSummary>(`/language/profiles/${encodeURIComponent(code)}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteLanguageProfile: (code: string) =>
    request<void>(`/language/profiles/${encodeURIComponent(code)}`, { method: 'DELETE' }),
  applyLanguageTemplate: (template: 'en_kid' | 'en_adult' | 'ru_foundation') =>
    request<LanguageSummary>('/language/templates/apply', { method: 'POST', body: JSON.stringify({ template }) }),
  languageCatalogBooks: (languageCode?: string) =>
    request<LanguageCatalogBook[]>('/language/wordbooks/catalog', { query: { language_code: languageCode } }),
  subscribeLanguageCatalogBook: (catalogCode: string) =>
    request<LanguageVocabBook>('/language/wordbooks/subscribe', { method: 'POST', body: JSON.stringify({ catalog_code: catalogCode }) }),
  languageDatasetPresets: (languageCode?: string) =>
    request<LanguageDatasetPreset[]>('/language/datasets/presets', { query: { language_code: languageCode } }),
  languageVendorDatasets: (languageCode?: string) =>
    request<LanguageVendorCatalog[]>('/language/datasets/vendor', { query: { language_code: languageCode } }),
  languageWordbooks: (languageCode?: string) =>
    request<LanguageVocabBook[]>('/language/wordbooks', { query: { language_code: languageCode } }),
  createLanguageWordbook: (body: Record<string, unknown>) =>
    request<LanguageVocabBook>('/language/wordbooks', { method: 'POST', body: JSON.stringify(body) }),
  updateLanguageWordbook: (id: number, body: Record<string, unknown>) =>
    request<LanguageVocabBook>(`/language/wordbooks/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteLanguageWordbook: (id: number) =>
    request<void>(`/language/wordbooks/${id}`, { method: 'DELETE' }),
  addLanguageWordbookItems: (bookId: number, vocabIds: number[]) =>
    request<LanguageVocabBook>(`/language/wordbooks/${bookId}/items`, { method: 'POST', body: JSON.stringify({ vocab_ids: vocabIds }) }),
  removeLanguageWordbookItem: (bookId: number, vocabId: number) =>
    request<void>(`/language/wordbooks/${bookId}/items/${vocabId}`, { method: 'DELETE' }),
  languageTags: (languageCode?: string) =>
    request<LanguageTagSummary[]>('/language/tags', { query: { language_code: languageCode } }),
  batchLanguageVocabTags: (body: { vocab_ids: number[]; add_tags?: string[]; remove_tags?: string[] }) =>
    request<{ updated_count: number }>('/language/vocab/tags/batch', { method: 'POST', body: JSON.stringify(body) }),
  importLanguageVocab: (body: Record<string, unknown>) =>
    request<LanguageImportResult>('/language/vocab/import', { method: 'POST', body: JSON.stringify(body) }),
  importLanguageVocabFile: (formData: FormData) =>
    request<LanguageImportResult>('/language/vocab/import-file', { method: 'POST', body: formData }),
  importLanguageVocabRemote: (body: Record<string, unknown>) =>
    request<LanguageImportResult>('/language/vocab/import-remote', { method: 'POST', body: JSON.stringify(body) }),
  importLanguageVocabVendor: (body: Record<string, unknown>) =>
    request<LanguageImportResult>('/language/vocab/import-vendor', { method: 'POST', body: JSON.stringify(body) }),
  languageStudySession: (query: { language_code: string; book_id?: number; tag?: string; mode?: VocabStudyMode; limit?: number }) =>
    request<LanguageStudySession>('/language/study-session', { query }),
  languageVocab: (query: Record<string, unknown> = {}) =>
    request<Page<LanguageVocabItem>>('/language/vocab', { query }),
  createLanguageVocab: (body: Record<string, unknown>) =>
    request<LanguageVocabItem>('/language/vocab', { method: 'POST', body: JSON.stringify(body) }),
  updateLanguageVocab: (id: number, body: Record<string, unknown>) =>
    request<LanguageVocabItem>(`/language/vocab/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  reviewLanguageVocab: (id: number, outcome: VocabReviewOutcome) =>
    request<LanguageVocabItem>(`/language/vocab/${id}/review`, { method: 'POST', body: JSON.stringify({ outcome }) }),
  deleteLanguageVocab: (id: number) =>
    request<void>(`/language/vocab/${id}`, { method: 'DELETE' }),
  languageGrammar: (query: Record<string, unknown> = {}) =>
    request<LanguageGrammarTopic[]>('/language/grammar', { query }),
  createLanguageGrammar: (body: Record<string, unknown>) =>
    request<LanguageGrammarTopic>('/language/grammar', { method: 'POST', body: JSON.stringify(body) }),
  updateLanguageGrammar: (id: number, body: Record<string, unknown>) =>
    request<LanguageGrammarTopic>(`/language/grammar/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteLanguageGrammar: (id: number) =>
    request<void>(`/language/grammar/${id}`, { method: 'DELETE' }),
  textbookCatalog: (query: Record<string, unknown> = {}) =>
    request<TextbookCatalogResponse>('/textbooks/catalog', { query }),
  syncTextbookCatalog: () =>
    request<TextbookIndexSyncResult>('/textbooks/catalog/sync', { method: 'POST' }),
  textbooks: (query: Record<string, unknown> = {}) =>
    request<Page<Textbook>>('/textbooks', { query }),
  textbook: (id: number) =>
    request<Textbook>(`/textbooks/${id}`),
  importTextbook: (body: TextbookImportInput) =>
    request<Textbook>('/textbooks/import', { method: 'POST', body: JSON.stringify(body) }),
  uploadTextbook: (formData: FormData) =>
    request<Textbook>('/textbooks/upload', { method: 'POST', body: formData }),
  updateTextbook: (id: number, body: TextbookUpdateInput) =>
    request<Textbook>(`/textbooks/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  downloadTextbookCache: (id: number) =>
    request<Textbook>(`/textbooks/${id}/download`, { method: 'POST' }),
  evictTextbookCache: (id: number) =>
    request<Textbook>(`/textbooks/${id}/cache`, { method: 'DELETE' }),
  deleteTextbook: (id: number, deleteLocalFile = false) =>
    request<void>(`/textbooks/${id}`, { method: 'DELETE', query: deleteLocalFile ? { delete_file: 'true' } : undefined }),
  textbookFileBlob: (id: number, signal?: AbortSignal) =>
    request<Blob>(`/textbooks/${id}/file`, { signal, responseType: 'blob' }),
  logTextbookStudy: (id: number, body: TextbookLogStudyInput) =>
    request<LearningLog>(`/textbooks/${id}/study-logs`, { method: 'POST', body: JSON.stringify(body) }),
  english1000hOverview: () =>
    request<English1000hOverview>('/language/1000h/overview'),
  english1000hLesson: (path: string) =>
    request<English1000hLessonDetail>('/language/1000h/lesson', { query: { path } }),
  english1000hAssetBlob: (path: string, signal?: AbortSignal) =>
    request<Blob>('/language/1000h/asset', { query: { path }, signal, responseType: 'blob' }),
  saveEnglish1000hLessonProgress: (body: Schema['English1000hLessonProgressInput']) =>
    request<English1000hLessonCatalogItem>('/language/1000h/lesson-progress', { method: 'PUT', body: JSON.stringify(body) }),
  english1000hDrills: () =>
    request<English1000hDrill[]>('/language/1000h/drills'),
  createEnglish1000hDrill: (body: English1000hDrillInput) =>
    request<English1000hDrill>('/language/1000h/drills', { method: 'POST', body: JSON.stringify(body) }),
  updateEnglish1000hDrill: (id: number, body: English1000hDrillInput) =>
    request<English1000hDrill>(`/language/1000h/drills/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteEnglish1000hDrill: (id: number) =>
    request<void>(`/language/1000h/drills/${id}`, { method: 'DELETE' }),
  rewriteEnglish1000h: (body: Schema['English1000hRewriteInput']) =>
    request<English1000hRewriteResult>('/language/1000h/drills/rewrite', { method: 'POST', body: JSON.stringify(body) }),
  checkinEnglish1000hDrill: (id: number, body: Schema['English1000hCheckinInput']) =>
    request<English1000hDrill>(`/language/1000h/drills/${id}/checkin`, { method: 'POST', body: JSON.stringify(body) }),
  quickAddEnglish1000hVocab: (body: Schema['English1000hQuickAddVocabInput']) =>
    request<LanguageVocabItem>('/language/1000h/vocab/quick-add', { method: 'POST', body: JSON.stringify(body) }),
  points: (query: Record<string, unknown> = {}) => request<Page<Point>>('/knowledge/points', { query }),
  point: (id: number) => request<Point>(`/knowledge/points/${id}`),
  pointOptions: (domainId?: number) => request<PointOption[]>('/knowledge/points/options', { query: { domain_id: domainId } }),
  graph: (domainId?: number) => request<Graph>('/knowledge/graph', { query: { domain_id: domainId } }),
  logs: (query: Record<string, unknown> = {}) => request<Page<LearningLog>>('/learning/logs', { query }),
  log: (id: number) => request<LearningLog>(`/learning/logs/${id}`),
  createLog: (body: Record<string, unknown>) => request<LearningLog>('/learning/logs', { method: 'POST', body: JSON.stringify(body) }),
  updateLog: (id: number, body: Record<string, unknown>) => request<LearningLog>(`/learning/logs/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteLog: (id: number) => request<void>(`/learning/logs/${id}`, { method: 'DELETE' }),
  heatmap: () => request<Schema['DailyMinutes'][]>('/learning/heatmap'),
  masteries: (dueOnly?: boolean) => request<Mastery[]>('/mastery', { query: { due_only: dueOnly || undefined } }),
  assess: (body: Record<string, unknown>) => request<Mastery>('/mastery/assessments', { method: 'POST', body: JSON.stringify(body) }),
  adminStats: () => request<AdminStats>('/admin/stats', { skipActAs: true }),
  users: (query: Record<string, unknown> = {}) => request<Page<User>>('/admin/users', { query, skipActAs: true }),
  createUser: (body: Record<string, unknown>) => request<User>('/admin/users', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  updateUser: (id: number, body: Record<string, unknown>) => request<User>(`/admin/users/${id}`, { method: 'PUT', body: JSON.stringify(body), skipActAs: true }),
  createDomain: (body: Record<string, unknown>) => request<Domain>('/admin/knowledge/domains', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  deleteDomain: (id: number) => request<void>(`/admin/knowledge/domains/${id}`, { method: 'DELETE', skipActAs: true }),
  createPoint: (body: Record<string, unknown>) => request<Point>('/admin/knowledge/points', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  updatePoint: (id: number, body: Record<string, unknown>) => request<Point>(`/admin/knowledge/points/${id}`, { method: 'PUT', body: JSON.stringify(body), skipActAs: true }),
  deletePoint: (id: number) => request<void>(`/admin/knowledge/points/${id}`, { method: 'DELETE', skipActAs: true }),
  relations: () => request<Relation[]>('/knowledge/relations'),
  createRelation: (body: Record<string, unknown>) => request<Relation>('/admin/knowledge/relations', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  deleteRelation: (id: number) => request<void>(`/admin/knowledge/relations/${id}`, { method: 'DELETE', skipActAs: true }),
  createUserRelation: (body: { source_id: number; target_id: number; type: 'prerequisite' | 'related' | 'extends' }) =>
    request<Relation>('/knowledge/custom/relations', { method: 'POST', body: JSON.stringify(body) }),
  deleteUserRelation: (id: number) =>
    request<void>(`/knowledge/custom/relations/${id}`, { method: 'DELETE' }),
  contentChannels: (admin = false) => request<ContentChannel[]>(`${admin ? '/admin' : ''}/content/channels`, { skipActAs: admin }),
  contentItems: (query: Record<string, unknown> = {}) => request<Page<ContentItem>>('/content/items', { query }),
  contentItem: (id: number) => request<ContentItem>(`/content/items/${id}`),
  createLogFromContent: (id: number, body: Record<string, unknown>) => request<LearningLog>(`/content/items/${id}/create-log`, { method: 'POST', body: JSON.stringify(body) }),
  createContentChannel: (body: Record<string, unknown>) => request<ContentChannel>('/admin/content/channels', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  updateContentChannel: (id: number, body: Record<string, unknown>) => request<ContentChannel>(`/admin/content/channels/${id}`, { method: 'PUT', body: JSON.stringify(body), skipActAs: true }),
  deleteContentChannel: (id: number) => request<void>(`/admin/content/channels/${id}`, { method: 'DELETE', skipActAs: true }),
  syncContentChannel: (id: number) => request<{ accepted: boolean }>(`/admin/content/channels/${id}/sync`, { method: 'POST', skipActAs: true }),
  contentSyncRuns: (channelId?: number) => request<ContentSyncRun[]>('/admin/content/sync-runs', { query: { channel_id: channelId }, skipActAs: true }),
  plugins: () => request<PluginInstallation[]>('/admin/plugins', { skipActAs: true }),
  installPlugin: (body: Record<string, unknown>) => request<PluginInstallation>('/admin/plugins/install', { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  uninstallPlugin: (id: string) => request<void>(`/admin/plugins/${encodeURIComponent(id)}`, { method: 'DELETE', skipActAs: true }),
  checkPluginUpdates: (id: string) => request<{ available: boolean; update: { version?: string } }>(`/admin/plugins/${encodeURIComponent(id)}/check-updates`, { method: 'POST', skipActAs: true }),
  upgradePlugin: (id: string, body: Record<string, unknown>) => request<PluginInstallation>(`/admin/plugins/${encodeURIComponent(id)}/upgrade`, { method: 'POST', body: JSON.stringify(body), skipActAs: true }),
  rollbackPlugin: (id: string) => request<PluginInstallation>(`/admin/plugins/${encodeURIComponent(id)}/rollback`, { method: 'POST', skipActAs: true }),
  setPluginEnabled: (id: string, enabled: boolean) => request<PluginInstallation>(`/admin/plugins/${encodeURIComponent(id)}/${enabled ? 'enable' : 'disable'}`, { method: 'POST', skipActAs: true }),
  setPluginPolicy: (id: string, policy: string) => request<PluginInstallation>(`/admin/plugins/${encodeURIComponent(id)}/policy`, { method: 'PUT', body: JSON.stringify({ policy }), skipActAs: true }),
  pluginOperations: (id: string) => request<PluginOperation[]>(`/admin/plugins/${encodeURIComponent(id)}/operations`, { skipActAs: true }),
}
