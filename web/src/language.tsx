import { useEffect, useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  App as AntApp, Button, Card, Checkbox, Col, Empty, Flex, Form, Input, InputNumber,
  Modal, Pagination, Popconfirm, Progress, Row, Select, Slider, Space, Statistic, Table, Tabs, Tag, Typography,
} from 'antd'
import {
  BookOutlined, CheckCircleOutlined, ClockCircleOutlined, DeleteOutlined, EditOutlined,
  GlobalOutlined, PlusOutlined, QuestionCircleOutlined, SettingOutlined, ThunderboltOutlined,
} from '@ant-design/icons'
import ReactECharts from 'echarts-for-react'
import dayjs from 'dayjs'
import {
  api, ApiError, type LanguageGrammarTopic, type LanguageSummary, type LanguageVocabItem,
} from './api/client'
import { useAuth } from './auth'
import { PronunciationProvider, PronunciationButton } from './pronunciation-controls'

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

  const [selectedCode, setSelectedCode] = useState<string>('')
  const [vocabPage, setVocabPage] = useState(1)
  const [vocabStatus, setVocabStatus] = useState<string>()
  const [vocabKeyword, setVocabKeyword] = useState<string>('')
  const [dueOnly, setDueOnly] = useState(false)
  const [grammarCategory, setGrammarCategory] = useState<string>()

  const [profileModal, setProfileModal] = useState<{ open: boolean; creating?: boolean }>({ open: false })
  const [vocabModal, setVocabModal] = useState<{ open: boolean; editing?: LanguageVocabItem }>({ open: false })
  const [grammarModal, setGrammarModal] = useState<{ open: boolean; editing?: LanguageGrammarTopic }>({ open: false })

  const [profileForm] = Form.useForm()
  const [vocabForm] = Form.useForm()
  const [grammarForm] = Form.useForm()

  const overview = useQuery({
    queryKey: ['language-overview', activeUser?.id],
    queryFn: api.languageOverview,
  })

  useEffect(() => {
    const list = overview.data || []
    if (list.length > 0 && (!selectedCode || !list.some((item) => item.profile.language_code === selectedCode))) {
      setSelectedCode(list[0].profile.language_code)
    } else if (list.length === 0) {
      setSelectedCode('')
    }
  }, [overview.data, selectedCode])

  const currentSummary: LanguageSummary | undefined = useMemo(
    () => (overview.data || []).find((item) => item.profile.language_code === selectedCode),
    [overview.data, selectedCode],
  )

  const vocabList = useQuery({
    queryKey: ['language-vocab', activeUser?.id, selectedCode, vocabPage, vocabStatus, vocabKeyword, dueOnly],
    queryFn: () =>
      api.languageVocab({
        language_code: selectedCode,
        page: vocabPage,
        page_size: 10,
        status: vocabStatus,
        keyword: vocabKeyword || undefined,
        due_only: dueOnly || undefined,
      }),
    enabled: Boolean(selectedCode),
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
    queryClient.invalidateQueries({ queryKey: ['language-vocab'] })
    queryClient.invalidateQueries({ queryKey: ['language-grammar'] })
  }

  const applyTpl = useMutation({
    mutationFn: (tpl: 'en_kid' | 'en_adult' | 'ru_foundation') => api.applyLanguageTemplate(tpl),
    onSuccess: (sum, tpl) => {
      const label = tpl === 'ru_foundation' ? '俄语 (发音/六格变格/动词变位/核心词汇)' : tpl === 'en_kid' ? '少儿英语 (自然拼读/核心语法/词汇)' : '成人英语 (职场架构/外刊论文词汇/高阶语法)'
      message.success(`已导入 ${label} 课程包与衡量基线`)
      setSelectedCode(sum.profile.language_code)
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const saveProfile = useMutation({
    mutationFn: (values: Record<string, unknown>) =>
      profileModal.creating
        ? api.createLanguageProfile(values)
        : api.updateLanguageProfile(selectedCode, values),
    onSuccess: (sum) => {
      message.success('语种档案与能力指标已更新')
      setProfileModal({ open: false })
      setSelectedCode(sum.profile.language_code)
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const saveVocab = useMutation({
    mutationFn: (values: Record<string, unknown>) =>
      vocabModal.editing
        ? api.updateLanguageVocab(vocabModal.editing.id, { ...values, language_code: selectedCode })
        : api.createLanguageVocab({ ...values, language_code: selectedCode }),
    onSuccess: () => {
      message.success('单词已保存')
      setVocabModal({ open: false })
      vocabForm.resetFields()
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const reviewVocab = useMutation({
    mutationFn: ({ id, outcome }: { id: number; outcome: 'known' | 'fuzzy' | 'forgot' }) =>
      api.reviewLanguageVocab(id, outcome),
    onSuccess: (updated) => {
      message.success(`已记录复习：${updated.term} → ${vocabStatusMeta[updated.status]?.label || updated.status}`)
      refreshAll()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const deleteVocab = async (id: number) => {
    try {
      await api.deleteLanguageVocab(id)
      message.success('已删除单词')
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

  return <>
    <PageTitle
      title={`多语种学习与能力衡量 · ${activeUser?.display_name || activeUser?.username || ''}`}
      description="围绕词汇量（基线 + 词本掌握）、语法专题掌握度、听说读写四维能力与 CEFR 等级量化英语、俄语等语言习得进展。"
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
        <Paragraph type="secondary">您可以一键导入英语（少儿或成人）或俄语（西里尔字母发音、名词六格变格、动词变位与高频词）内置体系，开始量化跟踪词汇量与语法掌握度。</Paragraph>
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
            onChange={(code) => { setSelectedCode(code); setVocabPage(1); setGrammarCategory(undefined) }}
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
            title="词本掌握 / 待复习生词"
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

        {/* Vocabulary Bank & Grammar Matrix Tabs */}
        <section className="panel table-panel">
          <Tabs
            items={[
              {
                key: 'vocab',
                label: `单词本与间隔复习 (${currentSummary.metrics.tracked_vocab_total})`,
                children: (
                  <>
                    <Flex justify="space-between" align="center" wrap="wrap" gap={12} style={{ marginBottom: 16 }}>
                      <Space wrap>
                        <Input.Search
                          allowClear
                          placeholder="搜索单词、释义或例句"
                          onSearch={(v) => { setVocabPage(1); setVocabKeyword(v) }}
                          style={{ width: 240 }}
                        />
                        <Select
                          allowClear
                          placeholder="掌握状态"
                          value={vocabStatus}
                          onChange={(v) => { setVocabPage(1); setVocabStatus(v) }}
                          style={{ width: 130 }}
                          options={Object.entries(vocabStatusMeta).map(([k, v]) => ({ value: k, label: v.label }))}
                        />
                        <Checkbox checked={dueOnly} onChange={(e) => { setVocabPage(1); setDueOnly(e.target.checked) }}>
                          仅看待复习 ({currentSummary.metrics.due_vocab_count})
                        </Checkbox>
                      </Space>
                      {canWrite && (
                        <Button
                          type="primary"
                          icon={<PlusOutlined />}
                          onClick={() => {
                            setVocabModal({ open: true })
                            vocabForm.resetFields()
                            vocabForm.setFieldsValue({ status: 'new' })
                          }}
                        >
                          录入新单词
                        </Button>
                      )}
                    </Flex>
                    <Table<LanguageVocabItem>
                      rowKey="id"
                      loading={vocabList.isLoading}
                      dataSource={vocabList.data?.items || []}
                      pagination={false}
                      scroll={{ x: 860 }}
                      columns={[
                        {
                          title: '单词 / 发音重音',
                          dataIndex: 'term',
                          width: 220,
                          render: (v, row) => (
                            <div>
                              <strong style={{ fontSize: 16 }}>{v}</strong>{' '}
                              <PronunciationButton text={row.term} label={`朗读 ${row.term}`} />
                              {row.phonetic && <Text type="secondary">{row.phonetic}</Text>}
                              {row.part_of_speech && <Tag style={{ marginLeft: 6 }}>{row.part_of_speech}</Tag>}
                            </div>
                          ),
                        },
                        {
                          title: '释义与双语例句',
                          dataIndex: 'meaning',
                          render: (v, row) => (
                            <div>
                              <div><strong>{v}</strong> {row.topic ? <Tag color="cyan">{row.topic}</Tag> : null}</div>
                              {row.example && <small className="table-subline">{row.example} <PronunciationButton text={row.example} label="朗读例句" /></small>}
                            </div>
                          ),
                        },
                        {
                          title: '熟练度',
                          dataIndex: 'status',
                          width: 140,
                          render: (st, row) => (
                            <div>
                              <Tag color={vocabStatusMeta[st]?.color}>{vocabStatusMeta[st]?.label || st}</Tag>
                              <small>{row.proficiency}% · 复习 {row.review_count} 次</small>
                            </div>
                          ),
                        },
                        ...(canWrite ? [{
                          title: '打卡复习 / 操作',
                          width: 250,
                          render: (_: unknown, row: LanguageVocabItem) => (
                            <Space size={4}>
                              <Button size="small" type="primary" ghost icon={<CheckCircleOutlined />} onClick={() => reviewVocab.mutate({ id: row.id, outcome: 'known' })}>
                                认识
                              </Button>
                              <Button size="small" icon={<QuestionCircleOutlined />} onClick={() => reviewVocab.mutate({ id: row.id, outcome: 'fuzzy' })}>
                                模糊
                              </Button>
                              <Button size="small" danger ghost onClick={() => reviewVocab.mutate({ id: row.id, outcome: 'forgot' })}>
                                忘记
                              </Button>
                              <Button size="small" type="text" icon={<EditOutlined />} onClick={() => { setVocabModal({ open: true, editing: row }); vocabForm.setFieldsValue(row) }} />
                              <Popconfirm title="删除该单词？" onConfirm={() => deleteVocab(row.id)}>
                                <Button size="small" danger type="text" icon={<DeleteOutlined />} />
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
                              <Button size="small" type="text" icon={<EditOutlined />} onClick={() => { setGrammarModal({ open: true, editing: item }); grammarForm.setFieldsValue(item) }} />
                              <Popconfirm title="删除该语法专题？" onConfirm={() => deleteGrammar(item.id)}>
                                <Button size="small" danger type="text" icon={<DeleteOutlined />} />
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
            ]}
          />
        </section>
      </PronunciationProvider>
    )}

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
              <InputNumber min={0} max={200000} style={{ width: '100%' }} addonAfter="词" />
            </Form.Item>
          </Col>
          <Col span={12}>
            <Form.Item name="target_vocab_size" label="目标总词汇量">
              <InputNumber min={50} max={200000} style={{ width: '100%' }} addonAfter="词" />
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
        <Form.Item name="example" label="双语例句">
          <Input.TextArea rows={2} placeholder="包含该单词的典型例句" />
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
