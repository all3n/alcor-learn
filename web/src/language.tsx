import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  App as AntApp, Button, Card, Checkbox, Col, Empty, Flex, Form, Input, InputNumber,
  Modal, Pagination, Popconfirm, Progress, Row, Select, Slider, Space, Statistic, Table, Tabs, Tag, Typography,
} from 'antd'
import {
  BookOutlined, CheckCircleOutlined, ClockCircleOutlined, DeleteOutlined, DisconnectOutlined,
  EditOutlined, FolderAddOutlined, GlobalOutlined, PlayCircleOutlined, PlusOutlined,
  QuestionCircleOutlined, SettingOutlined, TagsOutlined, ThunderboltOutlined,
} from '@ant-design/icons'
import ReactECharts from 'echarts-for-react'
import {
  api, ApiError, type LanguageGrammarTopic, type LanguageSummary, type LanguageVocabBook,
  type LanguageVocabItem, type VocabReviewOutcome, type VocabStudyMode,
} from './api/client'
import { useAuth } from './auth'
import { PronunciationProvider, PronunciationButton } from './pronunciation-controls'
import { normalizeTagsInput } from './vocab-book'
import { VocabFlashcardPanel } from './vocab-flashcard'
import { VocabBookFormModal, VocabBooksShelf, VocabCatalogAndImportModal } from './vocab-shelf'
import { English1000hPanel } from './english1000h'
import { parseBoolFlag, parseLanguageTab, type LanguageTab } from './dashboard-navigation'

const { Title, Paragraph, Text } = Typography

const cefrLevels = [
  { value: 'A1', label: 'A1 入门级' },
  { value: 'A2', label: 'A2 基础级' },
  { value: 'B1', label: 'B1 中级' },
  { value: 'B2', label: 'B2 中高级' },
  { value: 'C1', label: 'C1 流利级' },
  { value: 'C2', label: 'C2 精通级' },
]

const languageOptions = [
  { value: 'zh', label: '中文 (Chinese)' },
  { value: 'en', label: '英语 (English)' },
  { value: 'ru', label: '俄语 (Русский язык)' },
  { value: 'ja', label: '日语 (日本語)' },
  { value: 'fr', label: '法语 (Français)' },
  { value: 'de', label: '德语 (Deutsch)' },
  { value: 'es', label: '西班牙语 (Español)' },
]

const vocabStatusMeta: Record<string, { label: string; color: string }> = {
  new: { label: '生词', color: 'default' },
  learning: { label: '学习中', color: 'orange' },
  familiar: { label: '熟悉', color: 'blue' },
  mastered: { label: '已掌握', color: 'green' },
}

function errorText(error: unknown) {
  return error instanceof ApiError ? error.message : '操作失败，请稍后重试'
}

function PageTitle({ title, description, action }: { title: string; description: string; action?: React.ReactNode }) {
  return <div className="page-title"><div><Title level={2}>{title}</Title><Paragraph>{description}</Paragraph></div>{action}</div>
}

export function LanguageLearningPage() {
  const { activeUser } = useAuth()
  return <LanguageWorkspace key={activeUser?.id} />
}

function LanguageWorkspace() {
  const { activeUser, canWrite } = useAuth()
  const { message } = AntApp.useApp()
  const queryClient = useQueryClient()
  const [params, setParams] = useSearchParams()
  const requestedLang = params.get('lang')
  const requestedTab = params.get('tab')
  const requestedDue = parseBoolFlag(params.get('due'))

  const [selectedCode, setSelectedCode] = useState<string>(requestedLang || '')
  const [activeTab, setActiveTab] = useState<LanguageTab>(() => parseLanguageTab(requestedTab, requestedLang || undefined))
  const [selectedBookId, setSelectedBookId] = useState<number>()
  const [selectedTag, setSelectedTag] = useState<string>()
  const [vocabPage, setVocabPage] = useState(1)
  const [vocabStatus, setVocabStatus] = useState<string>()
  const [vocabKeyword, setVocabKeyword] = useState<string>('')
  const [dueOnly, setDueOnly] = useState(requestedDue)
  const [selectedVocabIds, setSelectedVocabIds] = useState<number[]>([])
  const [grammarCategory, setGrammarCategory] = useState<string>()

  // Flashcard study state
  const [studyScope, setStudyScope] = useState<{ open: boolean; bookId?: number; tag?: string; nonce: number }>({
    open: false,
    nonce: 0,
  })
  const [studyMode, setStudyMode] = useState<VocabStudyMode>('due_and_new')

  // Modals
  const [profileModal, setProfileModal] = useState<{ open: boolean; creating?: boolean }>({ open: false })
  const [vocabModal, setVocabModal] = useState<{ open: boolean; editing?: LanguageVocabItem }>({ open: false })
  const [grammarModal, setGrammarModal] = useState<{ open: boolean; editing?: LanguageGrammarTopic }>({ open: false })
  const [bookModal, setBookModal] = useState<{ open: boolean; editing?: LanguageVocabBook }>({ open: false })
  const [libraryOpen, setLibraryOpen] = useState(false)
  const [batchBookModalOpen, setBatchBookModalOpen] = useState(false)
  const [batchTagModalOpen, setBatchTagModalOpen] = useState(false)
  const [subscribingCode, setSubscribingCode] = useState<string>()

  const [profileForm] = Form.useForm()
  const [vocabForm] = Form.useForm()
  const [grammarForm] = Form.useForm()
  const [batchBookForm] = Form.useForm()
  const [batchTagForm] = Form.useForm()

  const overview = useQuery({
    queryKey: ['language-overview', activeUser?.id],
    queryFn: api.languageOverview,
  })

  useEffect(() => {
    const list = overview.data || []
    if (list.length === 0) {
      setSelectedCode('')
      return
    }
    if (requestedLang && list.some((item) => item.profile.language_code === requestedLang)) {
      if (selectedCode !== requestedLang) {
        setSelectedCode(requestedLang)
      }
      return
    }
    if (!selectedCode || !list.some((item) => item.profile.language_code === selectedCode)) {
      setSelectedCode(list[0].profile.language_code)
    }
  }, [overview.data, requestedLang, selectedCode])

  useEffect(() => {
    const nextTab = parseLanguageTab(requestedTab, selectedCode || requestedLang || undefined)
    setActiveTab(nextTab)
  }, [requestedTab, selectedCode, requestedLang])

  useEffect(() => {
    setDueOnly(requestedDue)
    setVocabPage(1)
  }, [requestedDue])

  const currentSummary: LanguageSummary | undefined = useMemo(
    () => (overview.data || []).find((item) => item.profile.language_code === selectedCode),
    [overview.data, selectedCode],
  )

  const wordbooks = useQuery({
    queryKey: ['language-wordbooks', activeUser?.id, selectedCode],
    queryFn: () => api.languageWordbooks(selectedCode),
    enabled: Boolean(selectedCode),
  })

  const catalogBooks = useQuery({
    queryKey: ['language-catalog-books', activeUser?.id, selectedCode],
    queryFn: () => api.languageCatalogBooks(selectedCode),
    enabled: Boolean(selectedCode) && libraryOpen,
  })

  const datasetPresets = useQuery({
    queryKey: ['language-dataset-presets', selectedCode],
    queryFn: () => api.languageDatasetPresets(selectedCode),
    enabled: Boolean(selectedCode) && libraryOpen,
  })

  const vendorDatasets = useQuery({
    queryKey: ['language-vendor-datasets', selectedCode],
    queryFn: () => api.languageVendorDatasets(selectedCode),
    enabled: Boolean(selectedCode) && libraryOpen,
  })

  const tagsSummary = useQuery({
    queryKey: ['language-tags', activeUser?.id, selectedCode],
    queryFn: () => api.languageTags(selectedCode),
    enabled: Boolean(selectedCode),
  })

  const vocabList = useQuery({
    queryKey: ['language-vocab', activeUser?.id, selectedCode, selectedBookId, selectedTag, vocabPage, vocabStatus, vocabKeyword, dueOnly],
    queryFn: () =>
      api.languageVocab({
        language_code: selectedCode,
        book_id: selectedBookId,
        tag: selectedTag,
        page: vocabPage,
        page_size: 10,
        status: vocabStatus,
        keyword: vocabKeyword || undefined,
        due_only: dueOnly || undefined,
      }),
    enabled: Boolean(selectedCode),
  })

  const studySession = useQuery({
    queryKey: ['language-study-session', activeUser?.id, selectedCode, studyScope.bookId, studyScope.tag, studyMode, studyScope.nonce],
    queryFn: () =>
      api.languageStudySession({
        language_code: selectedCode,
        book_id: studyScope.bookId,
        tag: studyScope.tag,
        mode: studyMode,
      }),
    enabled: Boolean(selectedCode) && studyScope.open,
  })

  const grammarList = useQuery({
    queryKey: ['language-grammar', activeUser?.id, selectedCode, grammarCategory],
    queryFn: () =>
      api.languageGrammar({
        language_code: selectedCode,
        category: grammarCategory || undefined,
      }),
    enabled: Boolean(selectedCode),
  })

  const refreshAll = () => {
    queryClient.invalidateQueries({ queryKey: ['language-overview'] })
    queryClient.invalidateQueries({ queryKey: ['language-wordbooks'] })
    queryClient.invalidateQueries({ queryKey: ['language-catalog-books'] })
    queryClient.invalidateQueries({ queryKey: ['language-tags'] })
    queryClient.invalidateQueries({ queryKey: ['language-vocab'] })
    queryClient.invalidateQueries({ queryKey: ['language-grammar'] })
  }

  const switchLanguage = (code: string) => {
    const nextTab = parseLanguageTab(activeTab, code)
    setSelectedCode(code)
    setActiveTab(nextTab)
    setSelectedBookId(undefined)
    setSelectedTag(undefined)
    setSelectedVocabIds([])
    setVocabPage(1)
    setGrammarCategory(undefined)
    setStudyScope({ open: false, nonce: 0 })
    setParams((previous) => {
      const next = new URLSearchParams(previous)
      next.set('lang', code)
      next.set('tab', nextTab)
      return next
    }, { replace: true })
  }

  const applyTpl = useMutation({
    mutationFn: (tpl: 'en_kid' | 'en_adult' | 'ru_foundation') => api.applyLanguageTemplate(tpl),
    onSuccess: (sum, tpl) => {
      const label = tpl === 'ru_foundation' ? '俄语 (发音/六格变格/动词变位/核心词汇)' : tpl === 'en_kid' ? '少儿英语 (自然拼读/核心语法/词汇)' : '成人英语 (职场架构/外刊论文词汇/高阶语法)'
      message.success(`已导入 ${label} 课程包与衡量基线`)
      switchLanguage(sum.profile.language_code)
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const subscribeCatalog = useMutation({
    mutationFn: (code: string) => {
      setSubscribingCode(code)
      return api.subscribeLanguageCatalogBook(code)
    },
    onSuccess: (book) => {
      message.success(`已加入单词本《${book.name}》（共 ${book.total_count} 词）`)
      setSelectedBookId(book.id)
      setVocabPage(1)
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
    onSettled: () => setSubscribingCode(undefined),
  })

  const saveBook = useMutation({
    mutationFn: (values: Record<string, unknown>) =>
      bookModal.editing
        ? api.updateLanguageWordbook(bookModal.editing.id, values)
        : api.createLanguageWordbook({ ...values, language_code: selectedCode }),
    onSuccess: (book) => {
      message.success(`单词本《${book.name}》已保存`)
      setBookModal({ open: false })
      setSelectedBookId(book.id)
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const deleteBook = async (bookId: number) => {
    try {
      await api.deleteLanguageWordbook(bookId)
      message.success('已从书架移除该单词本（已背词条与熟练度保留在总词库）')
      if (selectedBookId === bookId) setSelectedBookId(undefined)
      refreshAll()
    } catch (e) {
      message.error(errorText(e))
    }
  }

  const onImportFinished = (res: { created_count: number; merged_count: number; skipped_count: number; book: LanguageVocabBook | null }) => {
    const bookTip = res.book ? `至《${res.book.name}》` : ''
    message.success(`成功导入词表${bookTip}：新增 ${res.created_count} 词，合并已有 ${res.merged_count} 词`)
    if (res.book) {
      setSelectedBookId(res.book.id)
    }
    setVocabPage(1)
    setLibraryOpen(false)
    refreshAll()
  }

  const importFileMutation = useMutation({
    mutationFn: (fd: FormData) => api.importLanguageVocabFile(fd),
    onSuccess: onImportFinished,
    onError: (e) => message.error(errorText(e)),
  })

  const importRemoteMutation = useMutation({
    mutationFn: (body: Record<string, unknown>) => api.importLanguageVocabRemote(body),
    onSuccess: onImportFinished,
    onError: (e) => message.error(errorText(e)),
  })

  const importVendorMutation = useMutation({
    mutationFn: (body: Record<string, unknown>) => api.importLanguageVocabVendor(body),
    onSuccess: onImportFinished,
    onError: (e) => message.error(errorText(e)),
  })

  const importPasteMutation = useMutation({
    mutationFn: (body: Record<string, unknown>) => api.importLanguageVocab(body),
    onSuccess: onImportFinished,
    onError: (e) => message.error(errorText(e)),
  })

  const batchAddToBook = useMutation({
    mutationFn: (bookId: number) => api.addLanguageWordbookItems(bookId, selectedVocabIds),
    onSuccess: (book) => {
      message.success(`已将 ${selectedVocabIds.length} 个单词加入《${book.name}》`)
      setBatchBookModalOpen(false)
      setSelectedVocabIds([])
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const batchTagsMutation = useMutation({
    mutationFn: (values: { add_tags?: string[]; remove_tags?: string[] }) =>
      api.batchLanguageVocabTags({
        vocab_ids: selectedVocabIds,
        add_tags: normalizeTagsInput(values.add_tags || []),
        remove_tags: normalizeTagsInput(values.remove_tags || []),
      }),
    onSuccess: (res) => {
      message.success(`已批量更新 ${res.updated_count} 个单词的标签`)
      setBatchTagModalOpen(false)
      batchTagForm.resetFields()
      setSelectedVocabIds([])
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const removeFromCurrentBook = async (vocabId: number) => {
    if (!selectedBookId) return
    try {
      await api.removeLanguageWordbookItem(selectedBookId, vocabId)
      message.success('已移出当前单词本')
      refreshAll()
    } catch (e) {
      message.error(errorText(e))
    }
  }

  const saveProfile = useMutation({
    mutationFn: (values: Record<string, unknown>) =>
      profileModal.creating
        ? api.createLanguageProfile(values)
        : api.updateLanguageProfile(selectedCode, values),
    onSuccess: (sum) => {
      message.success('语种档案与能力指标已更新')
      setProfileModal({ open: false })
      switchLanguage(sum.profile.language_code)
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const saveVocab = useMutation({
    mutationFn: (values: Record<string, unknown>) => {
      const payload = {
        ...values,
        language_code: selectedCode,
        tags: normalizeTagsInput((values.tags as string[]) || []),
        book_ids: (values.book_ids as number[]) || [],
      }
      return vocabModal.editing
        ? api.updateLanguageVocab(vocabModal.editing.id, payload)
        : api.createLanguageVocab(payload)
    },
    onSuccess: () => {
      message.success('单词已保存')
      setVocabModal({ open: false })
      vocabForm.resetFields()
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const reviewVocab = useMutation({
    mutationFn: ({ id, outcome }: { id: number; outcome: VocabReviewOutcome }) =>
      api.reviewLanguageVocab(id, outcome),
    onSuccess: (updated) => {
      message.success(`已记录：${updated.term} → ${vocabStatusMeta[updated.status]?.label || updated.status}`)
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const deleteVocab = async (id: number) => {
    try {
      await api.deleteLanguageVocab(id)
      message.success('已删除单词')
      setSelectedVocabIds((prev) => prev.filter((item) => item !== id))
      refreshAll()
    } catch (e) {
      message.error(errorText(e))
    }
  }

  const saveGrammar = useMutation({
    mutationFn: (values: Record<string, unknown>) =>
      grammarModal.editing
        ? api.updateLanguageGrammar(grammarModal.editing.id, { ...values, language_code: selectedCode })
        : api.createLanguageGrammar({ ...values, language_code: selectedCode }),
    onSuccess: () => {
      message.success('语法专题已保存')
      setGrammarModal({ open: false })
      grammarForm.resetFields()
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const quickScoreGrammar = useMutation({
    mutationFn: ({ item, score }: { item: LanguageGrammarTopic; score: number }) =>
      api.updateLanguageGrammar(item.id, {
        language_code: item.language_code,
        category: item.category,
        title: item.title,
        summary: item.summary,
        example_note: item.example_note,
        difficulty: item.difficulty,
        mastery_score: score,
      }),
    onSuccess: () => {
      message.success('语法掌握度已更新')
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const deleteGrammar = async (id: number) => {
    try {
      await api.deleteLanguageGrammar(id)
      message.success('语法专题已删除')
      refreshAll()
    } catch (e) {
      message.error(errorText(e))
    }
  }

  const radarOption = useMemo(() => {
    if (!currentSummary) return null
    const { profile: p, metrics: m } = currentSummary
    return {
      tooltip: {},
      radar: {
        indicator: [
          { name: '词汇量达标率', max: 100 },
          { name: '语法掌握度', max: 100 },
          { name: '听力 (Listening)', max: 100 },
          { name: '口语 (Speaking)', max: 100 },
          { name: '阅读 (Reading)', max: 100 },
          { name: '写作 (Writing)', max: 100 },
        ],
        splitNumber: 4,
        axisName: { color: '#334155', fontWeight: 500 },
      },
      series: [
        {
          type: 'radar',
          data: [
            {
              value: [
                m.vocab_progress_pct,
                m.avg_grammar_score,
                p.listening_score,
                p.speaking_score,
                p.reading_score,
                p.writing_score,
              ],
              name: p.language_name,
              areaStyle: { color: 'rgba(14,165,233,.24)' },
              lineStyle: { color: '#0284c7', width: 2 },
              itemStyle: { color: '#0284c7' },
            },
          ],
        },
      ],
    }
  }, [currentSummary])

  const grammarCategories = useMemo(() => {
    const set = new Set((grammarList.data || []).map((g) => g.category))
    return Array.from(set)
  }, [grammarList.data])

  const allTagNames = useMemo(
    () => (tagsSummary.data || []).map((t) => t.tag),
    [tagsSummary.data],
  )

  const selectedBook = useMemo(
    () => (wordbooks.data || []).find((b) => b.id === selectedBookId),
    [wordbooks.data, selectedBookId],
  )

  const studyScopeTitle = useMemo(() => {
    if (studyScope.bookId) {
      const found = (wordbooks.data || []).find((b) => b.id === studyScope.bookId)
      if (found) return `《${found.name}》${studyScope.tag ? ` · 标签 #${studyScope.tag}` : ''}`
    }
    if (studyScope.tag) return `标签 #${studyScope.tag}`
    return `${currentSummary?.profile.language_name || ''} 全部词库`
  }, [studyScope, wordbooks.data, currentSummary])

  const anyModalOpen =
    profileModal.open || vocabModal.open || grammarModal.open ||
    bookModal.open || libraryOpen || batchBookModalOpen || batchTagModalOpen

  const openEditProfile = (creating = false) => {
    setProfileModal({ open: true, creating })
    if (creating) {
      profileForm.resetFields()
      profileForm.setFieldsValue({
        language_code: 'ru',
        current_level: 'A1',
        target_level: 'B2',
        base_vocab_size: 200,
        target_vocab_size: 3000,
        listening_score: 50,
        speaking_score: 45,
        reading_score: 60,
        writing_score: 45,
        immersion_minutes: 0,
      })
    } else if (currentSummary) {
      profileForm.setFieldsValue(currentSummary.profile)
    }
  }

  const startFlashcardStudy = (bookId?: number, tag?: string) => {
    setStudyScope((prev) => ({
      open: true,
      bookId: bookId ?? selectedBookId,
      tag: tag ?? selectedTag,
      nonce: prev.nonce + 1,
    }))
  }

  return <>
    <PageTitle
      title={`多语种学习与能力衡量 · ${activeUser?.display_name || activeUser?.username || ''}`}
      description="围绕单词本（四六级·托福·雅思·工作·俄语词频库与自定义词本）、多标签、闪卡复习与语法听说读写六维指标量化语言习得进展。"
      action={canWrite && (
        <Space wrap>
          <Button icon={<ThunderboltOutlined />} loading={applyTpl.isPending} onClick={() => applyTpl.mutate(activeUser?.learner_stage && activeUser.learner_stage !== 'adult' ? 'en_kid' : 'en_adult')}>
            导入{activeUser?.learner_stage && activeUser.learner_stage !== 'adult' ? '少儿' : '成人'}英语包
          </Button>
          <Button icon={<ThunderboltOutlined />} loading={applyTpl.isPending} onClick={() => applyTpl.mutate('ru_foundation')}>
            导入俄语 (Русский) 基础包
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={() => openEditProfile(true)}>
            新增学习语种
          </Button>
        </Space>
      )}
    />

    {!overview.isLoading && !(overview.data || []).length && (
      <section className="panel" style={{ textAlign: 'center', padding: '48px 24px' }}>
        <GlobalOutlined style={{ fontSize: 42, color: '#0f766e', marginBottom: 12 }} />
        <Title level={4}>尚未开启语言学习档案</Title>
        <Paragraph type="secondary">您可以一键导入英语（少儿或成人）或俄语基础体系，随后订阅四级、六级、托福、雅思、工作英语词书或导入开源大词库。</Paragraph>
        {canWrite && (
          <Space wrap style={{ marginTop: 12 }}>
            <Button type="primary" onClick={() => applyTpl.mutate('en_adult')}>开启成人英语 (English)</Button>
            <Button type="primary" onClick={() => applyTpl.mutate('ru_foundation')}>开启俄语 (Русский язык)</Button>
            <Button onClick={() => applyTpl.mutate('en_kid')}>开启少儿英语 (Kids English)</Button>
          </Space>
        )}
      </section>
    )}

    {currentSummary && (
      <PronunciationProvider key={`${activeUser?.id}-${selectedCode}`} code={selectedCode}>
        <Flex justify="space-between" align="center" wrap="wrap" gap={12} style={{ marginBottom: 16 }}>
          <Tabs
            activeKey={selectedCode}
            onChange={switchLanguage}
            items={(overview.data || []).map((item) => ({
              key: item.profile.language_code,
              label: (
                <Space size={6}>
                  <strong>{item.profile.language_name}</strong>
                  <Tag color="blue">{item.profile.current_level} → {item.profile.target_level}</Tag>
                  <Tag color="teal">{item.metrics.effective_vocab_size} 词</Tag>
                </Space>
              ),
            }))}
            style={{ marginBottom: 0 }}
          />
          {canWrite && (
            <Button icon={<SettingOutlined />} onClick={() => openEditProfile(false)}>
              调整 {currentSummary.profile.language_name} 指标与目标
            </Button>
          )}
        </Flex>

        {/* Core Quantitative Metrics Bar */}
        <div className="metric-grid">
          <Statistic
            title={`综合有效词汇量 (目标 ${currentSummary.profile.target_vocab_size} 词)`}
            value={currentSummary.metrics.effective_vocab_size}
            suffix={`词 (${currentSummary.metrics.vocab_progress_pct}%)`}
          />
          <Statistic
            title="语法专题平均掌握度"
            value={currentSummary.metrics.avg_grammar_score}
            suffix={`% (${currentSummary.metrics.grammar_mastered}/${currentSummary.metrics.grammar_total} 精通)`}
            precision={1}
          />
          <Statistic
            title="词库掌握 / 待复习生词"
            value={currentSummary.metrics.mastered_vocab_count}
            suffix={`/ ${currentSummary.metrics.tracked_vocab_total} (待复习 ${currentSummary.metrics.due_vocab_count})`}
            prefix={<BookOutlined />}
          />
          <Statistic
            title={`CEFR 等级 (${currentSummary.profile.current_level} → ${currentSummary.profile.target_level})`}
            value={currentSummary.metrics.overall_proficiency}
            suffix="分 (综合指数)"
            prefix={<ClockCircleOutlined />}
          />
        </div>

        <Row gutter={[20, 20]} style={{ marginBottom: 20 }}>
          <Col xs={24} lg={10}>
            <section className="panel">
              <div className="section-heading">
                <Title level={4}>语言六维能力画像</Title>
                <Text type="secondary">词汇 · 语法 · 听 · 说 · 读 · 写</Text>
              </div>
              {radarOption && <ReactECharts option={radarOption} className="chart-lg" />}
            </section>
          </Col>
          <Col xs={24} lg={14}>
            <section className="panel">
              <div className="section-heading">
                <Title level={4}>分项衡量指标明细</Title>
                <Tag color="cyan">累计听说读写沉浸 {currentSummary.profile.immersion_minutes} 分钟</Tag>
              </div>
              <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
                <Col xs={24} sm={12}>
                  <Card size="small" title="词汇量结构 (Vocabulary)">
                    <Progress percent={Math.round(currentSummary.metrics.vocab_progress_pct)} strokeColor="#0f766e" />
                    <Space wrap size={6} style={{ marginTop: 8 }}>
                      <Tag>基线词汇：{currentSummary.profile.base_vocab_size}</Tag>
                      <Tag color="green">已掌握：{currentSummary.metrics.mastered_vocab_count}</Tag>
                      <Tag color="blue">熟悉：{currentSummary.metrics.familiar_vocab_count}</Tag>
                      <Tag color="orange">学习中：{currentSummary.metrics.learning_vocab_count}</Tag>
                      <Tag>生词：{currentSummary.metrics.new_vocab_count}</Tag>
                    </Space>
                  </Card>
                </Col>
                <Col xs={24} sm={12}>
                  <Card size="small" title="语法掌握度 (Grammar Mastery)">
                    <Progress percent={Math.round(currentSummary.metrics.avg_grammar_score)} strokeColor="#0284c7" />
                    <Paragraph type="secondary" style={{ marginBottom: 0, marginTop: 8 }}>
                      共跟踪 <strong>{currentSummary.metrics.grammar_total}</strong> 个核心语法专题，其中 <strong>{currentSummary.metrics.grammar_mastered}</strong> 个达到精通（≥80%）。
                    </Paragraph>
                  </Card>
                </Col>
                <Col xs={12} sm={6}>
                  <Card size="small"><Statistic title="听力 Listening" value={currentSummary.profile.listening_score} suffix="/100" /></Card>
                </Col>
                <Col xs={12} sm={6}>
                  <Card size="small"><Statistic title="口语 Speaking" value={currentSummary.profile.speaking_score} suffix="/100" /></Card>
                </Col>
                <Col xs={12} sm={6}>
                  <Card size="small"><Statistic title="阅读 Reading" value={currentSummary.profile.reading_score} suffix="/100" /></Card>
                </Col>
                <Col xs={12} sm={6}>
                  <Card size="small"><Statistic title="写作 Writing" value={currentSummary.profile.writing_score} suffix="/100" /></Card>
                </Col>
              </Row>
            </section>
          </Col>
        </Row>

        {/* Vocabulary Books, Flashcards & Grammar Matrix Tabs */}
        <section className="panel table-panel">
          <Tabs
            activeKey={activeTab}
            onChange={(key) => {
              const nextTab = parseLanguageTab(key, selectedCode)
              setActiveTab(nextTab)
              setParams((previous) => {
                const next = new URLSearchParams(previous)
                if (selectedCode) next.set('lang', selectedCode)
                next.set('tab', nextTab)
                return next
              }, { replace: true })
            }}
            items={[
              {
                key: 'vocab',
                label: `单词本与间隔背词 (${currentSummary.metrics.tracked_vocab_total})`,
                children: studyScope.open ? (
                  <VocabFlashcardPanel
                    languageCode={selectedCode}
                    scopeTitle={studyScopeTitle}
                    mode={studyMode}
                    onModeChange={setStudyMode}
                    items={studySession.data?.items || []}
                    dueTotal={studySession.data?.due_total || 0}
                    newTotal={studySession.data?.new_total || 0}
                    totalInScope={studySession.data?.total_in_scope || 0}
                    loading={studySession.isLoading || studySession.isFetching}
                    canWrite={canWrite}
                    modalOpen={anyModalOpen}
                    onReview={(id, outcome) => api.reviewLanguageVocab(id, outcome).then((res) => { refreshAll(); return res })}
                    onReloadSession={() => setStudyScope((prev) => ({ ...prev, nonce: prev.nonce + 1 }))}
                    onExit={() => setStudyScope((prev) => ({ ...prev, open: false }))}
                  />
                ) : (
                  <>
                    <VocabBooksShelf
                      books={wordbooks.data || []}
                      totalVocab={currentSummary.metrics.tracked_vocab_total}
                      masteredVocab={currentSummary.metrics.mastered_vocab_count}
                      dueVocab={currentSummary.metrics.due_vocab_count}
                      selectedBookId={selectedBookId}
                      canWrite={canWrite}
                      onSelectBook={(bookId) => {
                        setSelectedBookId(bookId)
                        setSelectedVocabIds([])
                        setVocabPage(1)
                      }}
                      onStartStudy={(bookId) => startFlashcardStudy(bookId, selectedTag)}
                      onOpenLibrary={() => setLibraryOpen(true)}
                      onCreateBook={() => setBookModal({ open: true })}
                      onEditBook={(book) => setBookModal({ open: true, editing: book })}
                      onDeleteBook={deleteBook}
                    />

                    {/* Custom Tags Quick Filter Bar */}
                    {(tagsSummary.data || []).length > 0 && (
                      <div className="vocab-tags-bar">
                        <Space size={6} wrap align="center">
                          <Text type="secondary"><TagsOutlined /> 自定义标签：</Text>
                          <Tag.CheckableTag
                            checked={!selectedTag}
                            onChange={() => { setSelectedTag(undefined); setVocabPage(1) }}
                          >
                            全部
                          </Tag.CheckableTag>
                          {(tagsSummary.data || []).map((item) => (
                            <Tag.CheckableTag
                              key={item.tag}
                              checked={selectedTag === item.tag}
                              onChange={(checked) => {
                                setSelectedTag(checked ? item.tag : undefined)
                                setVocabPage(1)
                              }}
                            >
                              #{item.tag} ({item.count})
                            </Tag.CheckableTag>
                          ))}
                          {selectedTag && (
                            <Button
                              size="small"
                              type="link"
                              icon={<PlayCircleOutlined />}
                              onClick={() => startFlashcardStudy(selectedBookId, selectedTag)}
                            >
                              背 #{selectedTag} 标签词
                            </Button>
                          )}
                        </Space>
                      </div>
                    )}

                    {/* Filter & Batch Action Toolbar */}
                    <Flex justify="space-between" align="center" wrap="wrap" gap={12} style={{ marginBottom: 16 }}>
                      <Space wrap>
                        {selectedBook && (
                          <Tag
                            color={selectedBook.cover_color || 'blue'}
                            closable
                            onClose={() => { setSelectedBookId(undefined); setVocabPage(1) }}
                          >
                            当前词本：{selectedBook.name}
                          </Tag>
                        )}
                        <Input.Search
                          allowClear
                          placeholder="搜索单词、释义或例句"
                          onSearch={(v) => { setVocabPage(1); setVocabKeyword(v) }}
                          style={{ width: 230 }}
                        />
                        <Select
                          allowClear
                          placeholder="掌握状态"
                          value={vocabStatus}
                          onChange={(v) => { setVocabPage(1); setVocabStatus(v) }}
                          style={{ width: 125 }}
                          options={Object.entries(vocabStatusMeta).map(([k, v]) => ({ value: k, label: v.label }))}
                        />
                        <Checkbox
                          checked={dueOnly}
                          onChange={(e) => {
                            const checked = e.target.checked
                            setVocabPage(1)
                            setDueOnly(checked)
                            setParams((previous) => {
                              const next = new URLSearchParams(previous)
                              if (checked) next.set('due', '1')
                              else next.delete('due')
                              return next
                            }, { replace: true })
                          }}
                        >
                          仅看待复习
                        </Checkbox>
                      </Space>
                      {canWrite && (
                        <Space wrap>
                          {selectedVocabIds.length > 0 && (
                            <>
                              <Button
                                icon={<FolderAddOutlined />}
                                disabled={!(wordbooks.data || []).length}
                                onClick={() => {
                                  batchBookForm.resetFields()
                                  setBatchBookModalOpen(true)
                                }}
                              >
                                批量加入单词本 ({selectedVocabIds.length})
                              </Button>
                              <Button
                                icon={<TagsOutlined />}
                                onClick={() => {
                                  batchTagForm.resetFields()
                                  setBatchTagModalOpen(true)
                                }}
                              >
                                批量打标签 ({selectedVocabIds.length})
                              </Button>
                            </>
                          )}
                          <Button
                            type="primary"
                            icon={<PlusOutlined />}
                            onClick={() => {
                              setVocabModal({ open: true })
                              vocabForm.resetFields()
                              vocabForm.setFieldsValue({
                                status: 'new',
                                tags: selectedTag ? [selectedTag] : [],
                                book_ids: selectedBookId ? [selectedBookId] : [],
                              })
                            }}
                          >
                            录入新单词
                          </Button>
                        </Space>
                      )}
                    </Flex>

                    <Table<LanguageVocabItem>
                      rowKey="id"
                      loading={vocabList.isLoading}
                      dataSource={vocabList.data?.items || []}
                      pagination={false}
                      scroll={{ x: 940 }}
                      rowSelection={
                        canWrite
                          ? {
                              selectedRowKeys: selectedVocabIds,
                              onChange: (keys) => setSelectedVocabIds(keys.map(Number)),
                            }
                          : undefined
                      }
                      columns={[
                        {
                          title: '单词 / 发音重音',
                          dataIndex: 'term',
                          width: 220,
                          render: (v, row) => (
                            <div>
                              <strong style={{ fontSize: 16 }}>
                                <span lang={selectedCode}>{v}</span>
                              </strong>{' '}
                              <PronunciationButton text={row.term} label={`朗读 ${row.term}`} />
                              {row.phonetic && <Text type="secondary">{row.phonetic}</Text>}
                              {row.part_of_speech && <Tag style={{ marginLeft: 6 }}>{row.part_of_speech}</Tag>}
                            </div>
                          ),
                        },
                        {
                          title: '释义 · 单词本与自定义标签',
                          dataIndex: 'meaning',
                          render: (v, row) => (
                            <div>
                              <div>
                                <strong>{v}</strong>
                              </div>
                              <Space size={4} wrap style={{ marginTop: 4 }}>
                                {row.books?.map((b) => (
                                  <Tag key={`b-${b.id}`} color={b.cover_color || 'cyan'} style={{ fontSize: 11 }}>
                                    {b.name}
                                  </Tag>
                                ))}
                                {row.tags?.map((tg) => (
                                  <Tag key={`t-${tg}`} style={{ fontSize: 11 }}>#{tg}</Tag>
                                ))}
                                {row.topic && !row.tags?.includes(row.topic) && (
                                  <Tag color="default" style={{ fontSize: 11 }}>{row.topic}</Tag>
                                )}
                              </Space>
                              {row.example && (
                                <small className="table-subline" style={{ marginTop: 4 }}>
                                  <span lang={selectedCode}>{row.example}</span>{' '}
                                  <PronunciationButton text={row.example} label={`朗读例句 ${row.term}`} />
                                </small>
                              )}
                            </div>
                          ),
                        },
                        {
                          title: '熟练度',
                          dataIndex: 'status',
                          width: 135,
                          render: (st, row) => (
                            <div>
                              <Tag color={vocabStatusMeta[st]?.color}>{vocabStatusMeta[st]?.label || st}</Tag>
                              <small>{row.proficiency}% · 复习 {row.review_count} 次</small>
                            </div>
                          ),
                        },
                        ...(canWrite ? [{
                          title: '打卡复习 / 操作',
                          width: 295,
                          render: (_: unknown, row: LanguageVocabItem) => (
                            <Space size={4} wrap>
                              <Button size="small" type="primary" ghost icon={<CheckCircleOutlined />} onClick={() => reviewVocab.mutate({ id: row.id, outcome: 'known' })}>
                                认识
                              </Button>
                              <Button size="small" icon={<QuestionCircleOutlined />} onClick={() => reviewVocab.mutate({ id: row.id, outcome: 'fuzzy' })}>
                                模糊
                              </Button>
                              <Button size="small" danger ghost onClick={() => reviewVocab.mutate({ id: row.id, outcome: 'forgot' })}>
                                忘记
                              </Button>
                              {row.status !== 'mastered' && (
                                <Button
                                  size="small"
                                  title="直接标为已掌握"
                                  aria-label={`标熟斩词 ${row.term}`}
                                  onClick={() => reviewVocab.mutate({ id: row.id, outcome: 'mastered' })}
                                >
                                  斩
                                </Button>
                              )}
                              <Button
                                size="small"
                                type="text"
                                icon={<EditOutlined />}
                                aria-label={`编辑单词 ${row.term}`}
                                onClick={() => {
                                  setVocabModal({ open: true, editing: row })
                                  vocabForm.setFieldsValue({
                                    ...row,
                                    tags: row.tags || [],
                                    book_ids: (row.books || []).map((b) => b.id),
                                  })
                                }}
                              />
                              {selectedBookId && (
                                <Popconfirm title="仅从当前单词本移出该词？" onConfirm={() => removeFromCurrentBook(row.id)}>
                                  <Button
                                    size="small"
                                    type="text"
                                    icon={<DisconnectOutlined />}
                                    aria-label={`移出当前单词本 ${row.term}`}
                                  />
                                </Popconfirm>
                              )}
                              <Popconfirm title="从总词库彻底删除该单词？" onConfirm={() => deleteVocab(row.id)}>
                                <Button
                                  size="small"
                                  danger
                                  type="text"
                                  icon={<DeleteOutlined />}
                                  aria-label={`删除单词 ${row.term}`}
                                />
                              </Popconfirm>
                            </Space>
                          ),
                        }] : []),
                      ]}
                    />
                    <Pagination
                      current={vocabPage}
                      total={vocabList.data?.total}
                      pageSize={10}
                      showSizeChanger={false}
                      onChange={setVocabPage}
                    />
                  </>
                ),
              },
              {
                key: 'grammar',
                label: `语法专题掌握矩阵 (${currentSummary.metrics.grammar_total})`,
                children: (
                  <>
                    <Flex justify="space-between" align="center" wrap="wrap" gap={12} style={{ marginBottom: 16 }}>
                      <Space wrap>
                        <Text type="secondary">语法分类筛选：</Text>
                        <Select
                          allowClear
                          placeholder="全部语法分类"
                          value={grammarCategory}
                          onChange={setGrammarCategory}
                          style={{ width: 220 }}
                          options={grammarCategories.map((c) => ({ value: c, label: c }))}
                        />
                      </Space>
                      {canWrite && (
                        <Button
                          type="primary"
                          icon={<PlusOutlined />}
                          onClick={() => {
                            setGrammarModal({ open: true })
                            grammarForm.resetFields()
                            grammarForm.setFieldsValue({ difficulty: 2, mastery_score: 60 })
                          }}
                        >
                          新增语法专题
                        </Button>
                      )}
                    </Flex>
                    <div className="mastery-list">
                      {(grammarList.data || []).map((item) => (
                        <Card
                          key={item.id}
                          size="small"
                          title={<Space><Tag color="geekblue">{item.category}</Tag><span>{item.title}</span></Space>}
                          extra={canWrite && (
                            <Space size={2}>
                              <Button
                                size="small"
                                type="text"
                                icon={<EditOutlined />}
                                aria-label={`编辑语法专题 ${item.title}`}
                                onClick={() => { setGrammarModal({ open: true, editing: item }); grammarForm.setFieldsValue(item) }}
                              />
                              <Popconfirm title="删除该语法专题？" onConfirm={() => deleteGrammar(item.id)}>
                                <Button
                                  size="small"
                                  danger
                                  type="text"
                                  icon={<DeleteOutlined />}
                                  aria-label={`删除语法专题 ${item.title}`}
                                />
                              </Popconfirm>
                            </Space>
                          )}
                        >
                          <Paragraph style={{ marginBottom: 6 }}>{item.summary || '暂无语法规则摘要'}</Paragraph>
                          {item.example_note && (
                            <div style={{ background: '#f8fafc', padding: '6px 10px', borderRadius: 4, fontSize: 13, marginBottom: 8 }}>
                              <strong>例句/变形：</strong>{item.example_note}
                            </div>
                          )}
                          <Flex justify="space-between" align="center">
                            <Text type="secondary">难度 {item.difficulty}/5 · 练习 {item.review_count} 次</Text>
                            <Tag color={item.mastery_score >= 80 ? 'green' : item.mastery_score >= 60 ? 'blue' : 'orange'}>
                              掌握度 {item.mastery_score}%
                            </Tag>
                          </Flex>
                          {canWrite ? (
                            <Slider
                              min={0}
                              max={100}
                              step={5}
                              defaultValue={item.mastery_score}
                              onChangeComplete={(val) => quickScoreGrammar.mutate({ item, score: val })}
                            />
                          ) : (
                            <Progress percent={Math.round(item.mastery_score)} size="small" />
                          )}
                        </Card>
                      ))}
                    </div>
                    {!grammarList.isLoading && !(grammarList.data || []).length && (
                      <Empty description="当前语种暂无语法专题" />
                    )}
                  </>
                ),
              },
              ...(selectedCode === 'en' ? [{
                key: 'english-1000h',
                label: '一千小时 & 人人都能用英语',
                children: (
                  <English1000hPanel
                    wordbooks={wordbooks.data || []}
                    canWrite={canWrite}
                    onDataChanged={refreshAll}
                  />
                ),
              }] : []),
            ]}
          />
        </section>
      </PronunciationProvider>
    )}

    {/* Wordbook Library & Dataset Import Center Modal */}
    <VocabCatalogAndImportModal
      open={libraryOpen}
      languageCode={selectedCode}
      catalogBooks={catalogBooks.data || []}
      datasetPresets={datasetPresets.data || []}
      vendorCatalogs={vendorDatasets.data || []}
      userBooks={wordbooks.data || []}
      existingTags={allTagNames}
      subscribingCode={subscribingCode}
      importingFile={importFileMutation.isPending}
      importingRemote={importRemoteMutation.isPending}
      importingVendor={importVendorMutation.isPending}
      importingPaste={importPasteMutation.isPending}
      onClose={() => setLibraryOpen(false)}
      onSubscribeCatalog={(code) => subscribeCatalog.mutate(code)}
      onUploadFile={(fd) => importFileMutation.mutate(fd)}
      onImportRemote={(body) => importRemoteMutation.mutate(body)}
      onImportVendor={(body) => importVendorMutation.mutate(body)}
      onImportPaste={(body) => importPasteMutation.mutate(body)}
    />

    {/* Create / Edit Custom Wordbook Modal */}
    <VocabBookFormModal
      open={bookModal.open}
      editing={bookModal.editing}
      existingTags={allTagNames}
      loading={saveBook.isPending}
      onCancel={() => setBookModal({ open: false })}
      onSubmit={(values) => saveBook.mutate(values)}
    />

    {/* Batch Add to Wordbook Modal */}
    <Modal
      title={`将已选 ${selectedVocabIds.length} 个单词加入单词本`}
      open={batchBookModalOpen}
      onCancel={() => setBatchBookModalOpen(false)}
      onOk={() => batchBookForm.submit()}
      confirmLoading={batchAddToBook.isPending}
    >
      <Form form={batchBookForm} layout="vertical" onFinish={(v) => batchAddToBook.mutate(v.book_id)}>
        <Form.Item name="book_id" label="目标单词本" rules={[{ required: true, message: '请选择目标单词本' }]}>
          <Select
            placeholder="选择一个单词本"
            options={(wordbooks.data || []).map((b) => ({ value: b.id, label: `${b.name} (${b.total_count} 词)` }))}
          />
        </Form.Item>
      </Form>
    </Modal>

    {/* Batch Add / Remove Custom Tags Modal */}
    <Modal
      title={`批量管理已选 ${selectedVocabIds.length} 个单词的标签`}
      open={batchTagModalOpen}
      onCancel={() => setBatchTagModalOpen(false)}
      onOk={() => batchTagForm.submit()}
      confirmLoading={batchTagsMutation.isPending}
    >
      <Form form={batchTagForm} layout="vertical" onFinish={(v) => batchTagsMutation.mutate(v)}>
        <Form.Item name="add_tags" label="追加自定义标签">
          <Select
            mode="tags"
            placeholder="输入新标签或选择已有标签（如：高频、易混词、工作）"
            options={allTagNames.map((t) => ({ value: t, label: t }))}
          />
        </Form.Item>
        <Form.Item name="remove_tags" label="移除标签（可选）">
          <Select
            mode="tags"
            placeholder="选择要从所选单词上移除的标签"
            options={allTagNames.map((t) => ({ value: t, label: t }))}
          />
        </Form.Item>
      </Form>
    </Modal>

    {/* Language Profile & Metrics Modal */}
    <Modal
      title={profileModal.creating ? '新增学习语种档案' : `配置 ${currentSummary?.profile.language_name || ''} 衡量指标与目标`}
      open={profileModal.open}
      onCancel={() => setProfileModal({ open: false })}
      onOk={() => profileForm.submit()}
      confirmLoading={saveProfile.isPending}
    >
      <Form form={profileForm} layout="vertical" onFinish={(v) => saveProfile.mutate(v)}>
        {profileModal.creating && (
          <Row gutter={12}>
            <Col span={12}>
              <Form.Item name="language_code" label="选择或输入语种代码" rules={[{ required: true }]}>
                <Select
                  showSearch
                  options={languageOptions}
                  onChange={(code) => {
                    const found = languageOptions.find((o) => o.value === code)
                    if (found) profileForm.setFieldValue('language_name', found.label)
                  }}
                />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="language_name" label="语种显示名称">
                <Input placeholder="例如：俄语 (Русский)" />
              </Form.Item>
            </Col>
          </Row>
        )}
        <Row gutter={12}>
          <Col span={12}><Form.Item name="current_level" label="当前 CEFR 等级"><Select options={cefrLevels} /></Form.Item></Col>
          <Col span={12}><Form.Item name="target_level" label="目标 CEFR 等级"><Select options={cefrLevels} /></Form.Item></Col>
        </Row>
        <Row gutter={12}>
          <Col span={12}>
            <Form.Item name="base_vocab_size" label="已有基础词汇量基数" tooltip="词本之外已经掌握的基础词汇量">
              <InputNumber min={0} max={200000} style={{ width: '100%' }} suffix="词" />
            </Form.Item>
          </Col>
          <Col span={12}>
            <Form.Item name="target_vocab_size" label="目标总词汇量">
              <InputNumber min={50} max={200000} style={{ width: '100%' }} suffix="词" />
            </Form.Item>
          </Col>
        </Row>
        <Row gutter={12}>
          <Col span={6}><Form.Item name="listening_score" label="听力评分"><InputNumber min={0} max={100} style={{ width: '100%' }} /></Form.Item></Col>
          <Col span={6}><Form.Item name="speaking_score" label="口语评分"><InputNumber min={0} max={100} style={{ width: '100%' }} /></Form.Item></Col>
          <Col span={6}><Form.Item name="reading_score" label="阅读评分"><InputNumber min={0} max={100} style={{ width: '100%' }} /></Form.Item></Col>
          <Col span={6}><Form.Item name="writing_score" label="写作评分"><InputNumber min={0} max={100} style={{ width: '100%' }} /></Form.Item></Col>
        </Row>
        <Form.Item name="immersion_minutes" label="累计听说读写沉浸时长（分钟）">
          <InputNumber min={0} max={1000000} style={{ width: '100%' }} />
        </Form.Item>
        <Form.Item name="notes" label="学习计划与备注">
          <Input.TextArea rows={2} placeholder="例如：每周完成 3 篇 BBC 精听或俄语六格变格造句练习" />
        </Form.Item>
      </Form>
    </Modal>

    {/* Vocab Modal */}
    <Modal
      title={vocabModal.editing ? `编辑单词：${vocabModal.editing.term}` : '录入新单词 / 词组'}
      open={vocabModal.open}
      onCancel={() => setVocabModal({ open: false })}
      onOk={() => vocabForm.submit()}
      confirmLoading={saveVocab.isPending}
    >
      <Form form={vocabForm} layout="vertical" onFinish={(v) => saveVocab.mutate(v)}>
        <Row gutter={12}>
          <Col span={12}><Form.Item name="term" label="单词 / 词组" rules={[{ required: true }]}><Input placeholder="如 resilient 或 говорить" /></Form.Item></Col>
          <Col span={12}><Form.Item name="phonetic" label="音标 / 重音标注"><Input placeholder="如 /rɪˈzɪliənt/ 或 говори́ть" /></Form.Item></Col>
        </Row>
        <Row gutter={12}>
          <Col span={8}><Form.Item name="part_of_speech" label="词性"><Input placeholder="n. / v. / сущ. / гл." /></Form.Item></Col>
          <Col span={8}><Form.Item name="topic" label="主题分类"><Input placeholder="如 日常 / 科技 / 职场" /></Form.Item></Col>
          <Col span={8}>
            <Form.Item name="status" label="当前掌握状态">
              <Select options={Object.entries(vocabStatusMeta).map(([k, v]) => ({ value: k, label: v.label }))} />
            </Form.Item>
          </Col>
        </Row>
        <Form.Item name="meaning" label="核心释义与格位/变位提示" rules={[{ required: true }]}>
          <Input placeholder="中文释义及关键搭配" />
        </Form.Item>
        <Row gutter={12}>
          <Col span={12}>
            <Form.Item name="book_ids" label="所属单词本（可多选）">
              <Select
                mode="multiple"
                allowClear
                placeholder="选择加入的单词本"
                options={(wordbooks.data || []).map((b) => ({ value: b.id, label: b.name }))}
              />
            </Form.Item>
          </Col>
          <Col span={12}>
            <Form.Item name="tags" label="自定义标签（回车添加）">
              <Select
                mode="tags"
                placeholder="如：四级、工作、易错词"
                options={allTagNames.map((t) => ({ value: t, label: t }))}
              />
            </Form.Item>
          </Col>
        </Row>
        <Form.Item name="example" label="双语例句或变格/变位参考">
          <Input.TextArea rows={2} placeholder="包含该单词的典型例句或变形提示" />
        </Form.Item>
      </Form>
    </Modal>

    {/* Grammar Modal */}
    <Modal
      title={grammarModal.editing ? `编辑语法专题：${grammarModal.editing.title}` : '新增语法专题'}
      open={grammarModal.open}
      onCancel={() => setGrammarModal({ open: false })}
      onOk={() => grammarForm.submit()}
      confirmLoading={saveGrammar.isPending}
    >
      <Form form={grammarForm} layout="vertical" onFinish={(v) => saveGrammar.mutate(v)}>
        <Row gutter={12}>
          <Col span={10}><Form.Item name="category" label="语法分类" rules={[{ required: true }]}><Input placeholder="如 名词六格 / 动词变位 / 复合从句" /></Form.Item></Col>
          <Col span={14}><Form.Item name="title" label="语法点名称" rules={[{ required: true }]}><Input placeholder="如 第四格宾格变化规则" /></Form.Item></Col>
        </Row>
        <Form.Item name="summary" label="语法规则与变形规律说明">
          <Input.TextArea rows={3} placeholder="总结核心语法规则、词尾变化表或适用场景" />
        </Form.Item>
        <Form.Item name="example_note" label="典型例句与易错点笔记">
          <Input.TextArea rows={2} placeholder="记录代表性例句" />
        </Form.Item>
        <Row gutter={12}>
          <Col span={12}><Form.Item name="difficulty" label="难度 (1-5)"><InputNumber min={1} max={5} style={{ width: '100%' }} /></Form.Item></Col>
          <Col span={12}><Form.Item name="mastery_score" label="当前掌握度 (0-100%)"><InputNumber min={0} max={100} style={{ width: '100%' }} /></Form.Item></Col>
        </Row>
      </Form>
    </Modal>
  </>
}
