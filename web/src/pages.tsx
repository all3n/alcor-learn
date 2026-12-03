import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  App as AntApp, Button, Card, Checkbox, Col, DatePicker, Descriptions, Drawer, Empty, Flex, Form, Input, InputNumber,
  Modal, Pagination, Popconfirm, Progress, Row, Select, Space, Statistic, Table, Tabs, Tag, Typography,
} from 'antd'
import {
  CheckCircleOutlined, ClockCircleOutlined, DeleteOutlined, EditOutlined, PlusOutlined, RightOutlined, SafetyCertificateOutlined,
} from '@ant-design/icons'
import ReactECharts from 'echarts-for-react'
import dayjs from 'dayjs'
import { api, ApiError, type Domain, type LearningLog, type Mastery, type Point, type Relation, type User } from './api/client'
import { useAuth } from './auth'
import { KnowledgeImageAdmin } from './knowledge-visual'
import {
  computeUnlearnedPoints, dashboardLinks, filterMasteriesByLevel, parseBoolFlag,
  parseMasteryLevel, parsePositiveInt, resolvePieLevel, resolveRadarDomainId, type MasteryLevel,
} from './dashboard-navigation'

const { Title, Text, Paragraph } = Typography
const levelMeta = [
  { name: '未学习', color: '#94a3b8' }, { name: '入门', color: '#ef4444' }, { name: '理解', color: '#f59e0b' },
  { name: '熟练', color: '#0ea5e9' }, { name: '精通', color: '#0f766e' },
]
const logTypes = [
  { value: 'reading', label: '阅读' }, { value: 'video', label: '视频' }, { value: 'course', label: '课程' },
  { value: 'practice', label: '练习' }, { value: 'project', label: '项目' }, { value: 'other', label: '其他' },
]

function errorText(error: unknown) {
  return error instanceof ApiError ? error.message : '操作失败，请稍后重试'
}

function PageTitle({ title, description, action }: { title: string; description: React.ReactNode; action?: React.ReactNode }) {
  return <div className="page-title"><div><Title level={2}>{title}</Title><Paragraph>{description}</Paragraph></div>{action}</div>
}

export function LoginPage() {
  const { signIn } = useAuth()
  const { message } = AntApp.useApp()
  const [submitting, setSubmitting] = useState(false)
  return <main className="login-page">
    <section className="login-identity">
      <span className="login-symbol">A</span>
      <Title>Alcor Learn</Title>
      <Paragraph>把学习记录、知识关系与掌握变化放在一个安静、持续的工作台里。</Paragraph>
      <div className="login-signal"><SafetyCertificateOutlined /><span>个人档案独立存储<br /><small>掌握度模型可解释、可回溯</small></span></div>
    </section>
    <section className="login-panel">
      <div className="login-form-wrap">
        <Text type="secondary">欢迎回来</Text><Title level={2}>登录学习档案</Title>
        <Form layout="vertical" size="large" initialValues={{ username: 'admin' }} onFinish={async ({ username, password }) => {
          setSubmitting(true)
          try { await signIn(username, password) } catch (error) { message.error(errorText(error)) } finally { setSubmitting(false) }
        }}>
          <Form.Item name="username" label="用户名" rules={[{ required: true, message: '请输入用户名' }]}><Input autoComplete="username" /></Form.Item>
          <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }]}><Input.Password autoComplete="current-password" /></Form.Item>
          <Button type="primary" htmlType="submit" block loading={submitting}>登录</Button>
        </Form>
      </div>
    </section>
  </main>
}

export function DashboardPage() {
  const { activeUser } = useAuth()
  const navigate = useNavigate()
  const { data, isLoading } = useQuery({ queryKey: ['overview', activeUser?.id], queryFn: api.overview })
  const languages = useQuery({ queryKey: ['language-overview', activeUser?.id], queryFn: api.languageOverview })
  const pointOptions = useQuery({ queryKey: ['point-options', activeUser?.id], queryFn: () => api.pointOptions() })
  if (isLoading) return <div className="page-loading">正在整理学习档案…</div>
  if (!data) return <Empty description="暂无概览数据" />

  const pointMap = new Map(pointOptions.data?.map((p) => [p.id, p]))
  const domainMap = new Map(data.domains.map((d) => [d.domain_id, d]))
  const focusSet = new Set(activeUser?.focus_domain_ids || [])
  const focusedDomains = focusSet.size > 0 ? data.domains.filter((d) => focusSet.has(d.domain_id)) : data.domains
  const radarDomains = focusedDomains.length > 0 ? focusedDomains : data.domains
  const radar = {
    tooltip: {},
    radar: {
      triggerEvent: true,
      indicator: radarDomains.map((item) => ({ name: item.name, max: 100 })),
      splitNumber: 4,
      axisName: { color: '#475569' },
    },
    series: [{
      type: 'radar',
      data: [{
        value: radarDomains.map((item) => item.avg_mastery),
        name: '掌握度',
        areaStyle: { color: 'rgba(15,118,110,.22)' },
        lineStyle: { color: '#0f766e' },
        itemStyle: { color: '#0f766e' },
      }],
    }],
  }
  const levelNames = levelMeta.map((meta) => meta.name)
  const distribution = {
    tooltip: { trigger: 'item' },
    series: [{
      type: 'pie',
      radius: ['55%', '78%'],
      label: { formatter: '{b}\n{c}' },
      cursor: 'pointer',
      data: levelMeta.map((meta, level) => ({
        name: meta.name,
        level,
        value: data.level_distribution[String(level)] || 0,
        itemStyle: { color: meta.color },
      })),
    }],
  }
  const profileSummary = [
    activeUser?.display_name || activeUser?.username,
    activeUser?.age != null ? `${activeUser.age} 岁` : '',
    activeUser?.grade_or_title || '',
    activeUser?.learning_goal ? `目标：${activeUser.learning_goal}` : '关注知识覆盖、掌握变化和今天需要处理的复习。',
  ].filter(Boolean).join(' · ')

  const metricCards = [
    {
      key: 'avg-mastery',
      to: dashboardLinks.mastery(),
      hint: '查看掌握度明细',
      stat: <Statistic title="平均掌握度" value={data.avg_mastery} suffix="%" precision={1} />,
    },
    {
      key: 'due-reviews',
      to: dashboardLinks.mastery({ due: true }),
      hint: '查看待复习清单',
      stat: <Statistic title="待复习" value={data.due_reviews} prefix={<ClockCircleOutlined />} />,
    },
    {
      key: 'weekly-learning',
      to: dashboardLinks.learning(),
      hint: '查看学习记录',
      stat: <Statistic title="本周学习" value={data.learning.minutes_7d} suffix="分钟" />,
    },
    {
      key: 'covered-points',
      to: dashboardLinks.graph(),
      hint: '打开知识图谱',
      stat: <Statistic title="已覆盖知识点" value={data.tracked_points} suffix={`/ ${data.total_points}`} />,
    },
  ]

  return <>
    <PageTitle
      title={`学习概览 · ${activeUser?.display_name || activeUser?.username || ''}`}
      description={
        <button
          type="button"
          className="dashboard-profile-link"
          onClick={() => navigate(dashboardLinks.profile('profile'))}
        >
          <span>{profileSummary}</span>
          <RightOutlined />
        </button>
      }
      action={
        <Space wrap>
          <Button size="small" onClick={() => navigate(dashboardLinks.profile('profile'))}>个人档案</Button>
          <Button size="small" onClick={() => navigate(dashboardLinks.profile('subjects'))}>关注领域</Button>
        </Space>
      }
    />
    <div className="metric-grid">
      {metricCards.map((card) => (
        <button
          key={card.key}
          type="button"
          className="metric-card"
          onClick={() => navigate(card.to)}
        >
          {card.stat}
          <span className="metric-card-hint">{card.hint} <RightOutlined /></span>
        </button>
      ))}
    </div>
    <Row gutter={[20, 20]} className="dashboard-grid">
      <Col xs={24} xl={14}>
        <section className="panel">
          <div className="section-heading">
            <Title level={4}>领域掌握画像</Title>
            <Space size={4}>
              <Button type="link" size="small" onClick={() => navigate(dashboardLinks.profile('subjects'))}>关注领域</Button>
              <Button type="link" size="small" onClick={() => navigate(dashboardLinks.graph())}>打开图谱 <RightOutlined /></Button>
            </Space>
          </div>
          {radarDomains.length ? (
            <>
              <ReactECharts
                option={radar}
                className="chart-lg"
                onEvents={{
                  click: (params: Record<string, unknown>) => {
                    const id = resolveRadarDomainId(params, radarDomains)
                    navigate(id ? dashboardLinks.graph({ domainId: id }) : dashboardLinks.graph())
                  },
                }}
              />
              <div className="dashboard-chip-list" aria-label="快速进入各领域图谱">
                {radarDomains.map((item) => (
                  <button
                    key={item.domain_id}
                    type="button"
                    className="dashboard-chip"
                    onClick={() => navigate(dashboardLinks.graph({ domainId: item.domain_id }))}
                  >
                    <span className="color-dot" style={{ background: item.color || '#0f766e' }} />
                    <span>{item.name}</span>
                    <small>{item.avg_mastery.toFixed(0)}% · {item.tracked_count}/{item.point_count}</small>
                  </button>
                ))}
              </div>
            </>
          ) : (
            <Empty description="暂未配置关注领域">
              <Button type="primary" size="small" onClick={() => navigate(dashboardLinks.profile('subjects'))}>
                前往“个人与家庭”启用学科模板
              </Button>
            </Empty>
          )}
        </section>
      </Col>
      <Col xs={24} xl={10}>
        <section className="panel">
          <div className="section-heading">
            <Title level={4}>掌握等级</Title>
            <Button type="link" size="small" onClick={() => navigate(dashboardLinks.mastery())}>
              共 {data.total_points} 个知识点 <RightOutlined />
            </Button>
          </div>
          <ReactECharts
            option={distribution}
            className="chart-lg"
            onEvents={{
              click: (params: Record<string, unknown>) => {
                const lvl = resolvePieLevel(params as { data?: { level?: unknown }; name?: unknown }, levelNames)
                navigate(dashboardLinks.mastery({ level: lvl }))
              },
            }}
          />
          <div className="dashboard-chip-list" aria-label="按掌握等级查看知识点">
            {levelMeta.map((meta, level) => (
              <button
                key={meta.name}
                type="button"
                className="dashboard-chip"
                onClick={() => navigate(dashboardLinks.mastery({ level: level as MasteryLevel }))}
              >
                <span className="color-dot" style={{ background: meta.color }} />
                <span>{meta.name}</span>
                <small>{data.level_distribution[String(level)] || 0}</small>
              </button>
            ))}
          </div>
        </section>
      </Col>
      <Col xs={24} lg={12}>
        <section className="panel">
          <div className="section-heading">
            <Title level={4}>到期复习</Title>
            <Button type="link" size="small" onClick={() => navigate(dashboardLinks.mastery({ due: true }))}>
              全部待复习 <RightOutlined />
            </Button>
          </div>
          {data.due_list.length ? (
            <div className="compact-list">
              {data.due_list.map((item) => {
                const pt = pointMap.get(item.point_id)
                const dom = pt ? domainMap.get(pt.domain_id) : undefined
                return (
                  <button
                    key={item.point_id}
                    type="button"
                    className="compact-list-item"
                    onClick={() => navigate(dashboardLinks.graph({ pointId: item.point_id }))}
                  >
                    <span className="compact-list-main">
                      <strong><CheckCircleOutlined /> {pt?.name || `知识点 #${item.point_id}`}</strong>
                      <small>{dom?.name ? `${dom.name} · ` : ''}复习 {item.review_count} 次 · 保持率 {Math.round(item.retention * 100)}%</small>
                    </span>
                    <Space size={6}>
                      <Tag color={levelMeta[item.level].color}>{levelMeta[item.level].name} · {item.effective_score.toFixed(0)}%</Tag>
                      <RightOutlined className="compact-list-arrow" />
                    </Space>
                  </button>
                )
              })}
            </div>
          ) : (
            <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前没有到期复习">
              <Button size="small" type="link" onClick={() => navigate(dashboardLinks.mastery())}>查看全部掌握度</Button>
            </Empty>
          )}
        </section>
      </Col>
      <Col xs={24} lg={12}>
        <section className="panel">
          <div className="section-heading">
            <Title level={4}>近期学习</Title>
            <Button type="link" size="small" onClick={() => navigate(dashboardLinks.learning())}>
              连续 {data.learning.streak_days} 天 · 查看全部 <RightOutlined />
            </Button>
          </div>
          {data.recent_logs.length ? (
            <div className="compact-list">
              {data.recent_logs.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  className="compact-list-item"
                  onClick={() => navigate(dashboardLinks.learning(item.id))}
                >
                  <span className="compact-list-main">
                    <strong>{item.title}</strong>
                    <small>{dayjs(item.studied_at).format('MM月DD日')} · {item.duration_minutes} 分钟</small>
                  </span>
                  <Space size={6}>
                    <Tag>{logTypes.find((x) => x.value === item.type)?.label}</Tag>
                    <RightOutlined className="compact-list-arrow" />
                  </Space>
                </button>
              ))}
            </div>
          ) : (
            <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="还没有学习记录">
              <Button size="small" type="link" onClick={() => navigate(dashboardLinks.learning())}>去记录学习</Button>
            </Empty>
          )}
        </section>
      </Col>
      {Boolean(languages.data?.length) && (
        <Col xs={24}>
          <section className="panel">
            <div className="section-heading">
              <Title level={4}>多语种学习衡量指标 (英语 / 俄语等)</Title>
              <Button type="link" size="small" onClick={() => navigate(dashboardLinks.language())}>
                进入语言学习 <RightOutlined />
              </Button>
            </div>
            <Row gutter={[16, 16]}>
              {languages.data!.map((lang) => {
                const code = lang.profile.language_code
                const openLanguage = () => navigate(dashboardLinks.language({ lang: code }))
                return (
                  <Col xs={24} md={12} xl={8} key={code}>
                    <Card
                      size="small"
                      hoverable
                      className="lang-overview-card"
                      role="link"
                      tabIndex={0}
                      onClick={openLanguage}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter' || e.key === ' ') {
                          e.preventDefault()
                          openLanguage()
                        }
                      }}
                      title={<strong>{lang.profile.language_name}</strong>}
                      extra={<Tag color="blue">{lang.profile.current_level} → {lang.profile.target_level}</Tag>}
                    >
                      <Flex justify="space-between" style={{ marginBottom: 6 }}>
                        <Text>有效词汇量：<strong>{lang.metrics.effective_vocab_size}</strong> / {lang.profile.target_vocab_size} 词</Text>
                        <Text>语法掌握：<strong>{lang.metrics.avg_grammar_score}%</strong></Text>
                      </Flex>
                      <Progress percent={Math.round(lang.metrics.vocab_progress_pct)} size="small" strokeColor="#0f766e" />
                      <Flex justify="space-between" style={{ marginTop: 6 }}>
                        <Text type="secondary">词本已掌握 {lang.metrics.mastered_vocab_count} · 待复习 {lang.metrics.due_vocab_count}</Text>
                        <Text type="secondary">综合指数 {lang.metrics.overall_proficiency}</Text>
                      </Flex>
                      <Space wrap size={6} className="lang-overview-actions" style={{ marginTop: 10 }}>
                        <Button
                          size="small"
                          onClick={(e) => { e.stopPropagation(); navigate(dashboardLinks.language({ lang: code, tab: 'vocab' })) }}
                        >
                          词本与背词
                        </Button>
                        <Button
                          size="small"
                          danger={lang.metrics.due_vocab_count > 0}
                          onClick={(e) => { e.stopPropagation(); navigate(dashboardLinks.language({ lang: code, tab: 'vocab', due: true })) }}
                        >
                          待复习 ({lang.metrics.due_vocab_count})
                        </Button>
                        <Button
                          size="small"
                          onClick={(e) => { e.stopPropagation(); navigate(dashboardLinks.language({ lang: code, tab: 'grammar' })) }}
                        >
                          语法矩阵
                        </Button>
                        {code === 'en' && (
                          <Button
                            size="small"
                            onClick={(e) => { e.stopPropagation(); navigate(dashboardLinks.language({ lang: 'en', tab: 'english-1000h' })) }}
                          >
                            1000h 英语
                          </Button>
                        )}
                      </Space>
                    </Card>
                  </Col>
                )
              })}
            </Row>
          </section>
        </Col>
      )}
    </Row>
  </>
}

export function LearningPage() {
  const { activeUser, canWrite } = useAuth()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const selectedLogId = parsePositiveInt(params.get('log'))
  const [page, setPage] = useState(1)
  const [open, setOpen] = useState(false)
  const [editingLog, setEditingLog] = useState<LearningLog | null>(null)
  const [form] = Form.useForm()
  const queryClient = useQueryClient()
  const { message } = AntApp.useApp()
  const logs = useQuery({ queryKey: ['logs', activeUser?.id, page], queryFn: () => api.logs({ page, page_size: 10 }) })
  const points = useQuery({ queryKey: ['point-options', activeUser?.id], queryFn: () => api.pointOptions() })
  const logDetail = useQuery({
    queryKey: ['log', activeUser?.id, selectedLogId],
    queryFn: () => api.log(selectedLogId!),
    enabled: Boolean(selectedLogId),
    retry: false,
  })
  const activeLog = logDetail.data || logs.data?.items.find((item) => item.id === selectedLogId)
  const pointNames = new Map(points.data?.map((p) => [p.id, p.name]))
  const invalidate = () => ['logs', 'log', 'overview'].forEach((key) => queryClient.invalidateQueries({ queryKey: [key] }))
  const save = useMutation({
    mutationFn: (values: Record<string, unknown>) =>
      editingLog ? api.updateLog(editingLog.id, values) : api.createLog(values),
    onSuccess: () => {
      message.success(editingLog ? '学习记录已更新' : '学习记录已保存')
      setOpen(false)
      setEditingLog(null)
      form.resetFields()
      invalidate()
    },
    onError: (e) => message.error(errorText(e)),
  })
  const remove = useMutation({
    mutationFn: api.deleteLog,
    onSuccess: (_, deletedId) => {
      message.success('记录已删除')
      if (selectedLogId === deletedId) {
        setParams((prev) => { const next = new URLSearchParams(prev); next.delete('log'); return next }, { replace: true })
      }
      invalidate()
    },
    onError: (e) => message.error(errorText(e)),
  })
  const openCreateModal = () => {
    setEditingLog(null)
    form.resetFields()
    form.setFieldsValue({ type: 'reading', duration_minutes: 30, studied_at: dayjs() })
    setOpen(true)
  }
  const openEditModal = (row: LearningLog) => {
    setEditingLog(row)
    form.setFieldsValue({
      title: row.title,
      type: row.type,
      duration_minutes: row.duration_minutes,
      studied_at: dayjs(row.studied_at),
      point_ids: row.point_ids,
      content: row.content,
    })
    setOpen(true)
  }
  const closeDrawer = () => {
    setParams((prev) => { const next = new URLSearchParams(prev); next.delete('log'); return next }, { replace: true })
  }
  return <>
    <PageTitle title="学习记录" description="记录真实投入，并把学习活动连接到对应知识点。" action={canWrite ? <Button type="primary" icon={<PlusOutlined />} onClick={openCreateModal}>记录学习</Button> : <Tag color="gold">只读视角</Tag>} />
    <section className="panel table-panel"><Table
      rowKey="id"
      loading={logs.isLoading}
      dataSource={logs.data?.items}
      pagination={false}
      scroll={{ x: 760 }}
      rowClassName={(row) => (row.id === selectedLogId ? 'selected-log-row' : 'clickable-table-row')}
      onRow={(row) => ({ onClick: () => setParams({ log: String(row.id) }, { replace: true }) })}
      columns={[
        { title: '学习内容', dataIndex: 'title', render: (value, row: LearningLog) => <div><strong>{value}</strong><small className="table-subline">{row.content || '暂无笔记'}</small></div> },
        { title: '类型', dataIndex: 'type', width: 100, render: (value) => <Tag>{logTypes.find((x) => x.value === value)?.label}</Tag> },
        { title: '时长', dataIndex: 'duration_minutes', width: 100, render: (value) => `${value} 分钟` },
        { title: '学习时间', dataIndex: 'studied_at', width: 160, render: (value) => dayjs(value).format('YYYY-MM-DD HH:mm') },
        ...(canWrite ? [{
          title: '操作',
          width: 110,
          render: (_: unknown, row: LearningLog) => (
            <Space size={4} onClick={(e) => e.stopPropagation()}>
              <Button type="text" icon={<EditOutlined />} aria-label="编辑" onClick={() => openEditModal(row)} />
              <Popconfirm title="删除这条学习记录？" onConfirm={() => remove.mutate(row.id)}>
                <Button danger type="text" icon={<DeleteOutlined />} aria-label="删除" />
              </Popconfirm>
            </Space>
          ),
        }] : []),
      ]}
    /><Pagination current={page} total={logs.data?.total} pageSize={10} showSizeChanger={false} onChange={setPage} /></section>
    <Drawer
      title={activeLog ? activeLog.title : '学习记录详情'}
      open={Boolean(selectedLogId)}
      onClose={closeDrawer}
      width={520}
      extra={activeLog && canWrite && (
        <Space>
          <Button size="small" icon={<EditOutlined />} onClick={() => openEditModal(activeLog)}>编辑</Button>
          <Popconfirm title="删除这条学习记录？" onConfirm={() => remove.mutate(activeLog.id)}>
            <Button size="small" danger icon={<DeleteOutlined />}>删除</Button>
          </Popconfirm>
        </Space>
      )}
    >
      {logDetail.isLoading && !activeLog ? (
        <div className="page-loading">正在加载记录详情…</div>
      ) : activeLog ? (
        <Space direction="vertical" size={16} style={{ width: '100%' }}>
          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label="类型"><Tag>{logTypes.find((x) => x.value === activeLog.type)?.label || activeLog.type}</Tag></Descriptions.Item>
            <Descriptions.Item label="时长">{activeLog.duration_minutes} 分钟</Descriptions.Item>
            <Descriptions.Item label="学习时间">{dayjs(activeLog.studied_at).format('YYYY-MM-DD HH:mm')}</Descriptions.Item>
            {activeLog.resource_url && (
              <Descriptions.Item label="参考链接">
                <a href={activeLog.resource_url} target="_blank" rel="noreferrer">{activeLog.resource_url}</a>
              </Descriptions.Item>
            )}
          </Descriptions>
          <div>
            <Text strong style={{ display: 'block', marginBottom: 8 }}>关联知识点</Text>
            {activeLog.point_ids.length ? (
              <Space wrap>
                {activeLog.point_ids.map((pid) => (
                  <Button key={pid} size="small" onClick={() => navigate(dashboardLinks.graph({ pointId: pid }))}>
                    {pointNames.get(pid) || `知识点 #${pid}`} <RightOutlined />
                  </Button>
                ))}
              </Space>
            ) : <Text type="secondary">未关联知识点</Text>}
          </div>
          <div>
            <Text strong style={{ display: 'block', marginBottom: 8 }}>学习笔记</Text>
            <Paragraph style={{ whiteSpace: 'pre-wrap', background: '#f8fafb', padding: 14, borderRadius: 8, border: '1px solid #e6ecee' }}>
              {activeLog.content || '暂无笔记'}
            </Paragraph>
          </div>
        </Space>
      ) : (
        <Empty description="未找到该学习记录，可能已被删除或无权查看" />
      )}
    </Drawer>
    <Modal title={editingLog ? '编辑学习记录' : '记录一次学习'} open={open} onCancel={() => { setOpen(false); setEditingLog(null) }} onOk={() => form.submit()} confirmLoading={save.isPending}>
      <Form form={form} layout="vertical" initialValues={{ type: 'reading', duration_minutes: 30, studied_at: dayjs() }} onFinish={(values) => save.mutate({ ...values, ...(editingLog?.resource_url ? { resource_url: editingLog.resource_url } : {}), studied_at: values.studied_at.toISOString() })}>
        <Form.Item name="title" label="学习内容" rules={[{ required: true }]}><Input maxLength={128} /></Form.Item>
        <Row gutter={12}><Col span={12}><Form.Item name="type" label="类型"><Select options={logTypes} /></Form.Item></Col><Col span={12}><Form.Item name="duration_minutes" label="时长（分钟）"><InputNumber min={0} max={1440} style={{ width: '100%' }} /></Form.Item></Col></Row>
        <Form.Item name="studied_at" label="学习时间"><DatePicker showTime style={{ width: '100%' }} /></Form.Item>
        <Form.Item name="point_ids" label="关联知识点"><Select mode="multiple" optionFilterProp="label" options={points.data?.map((p) => ({ value: p.id, label: p.name }))} /></Form.Item>
        <Form.Item name="content" label="学习笔记"><Input.TextArea rows={4} /></Form.Item>
      </Form>
    </Modal>
  </>
}

export function MasteryPage() {
  const { activeUser, canWrite } = useAuth()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const dueOnly = parseBoolFlag(params.get('due'))
  const levelFilter = parseMasteryLevel(params.get('level'))
  const isUnlearnedView = levelFilter === 0
  const [open, setOpen] = useState(false)
  const [form] = Form.useForm()
  const queryClient = useQueryClient()
  const { message } = AntApp.useApp()
  const masteries = useQuery({
    queryKey: ['masteries', activeUser?.id, isUnlearnedView ? false : dueOnly],
    queryFn: () => api.masteries(isUnlearnedView ? false : dueOnly),
  })
  const points = useQuery({ queryKey: ['point-options', activeUser?.id], queryFn: () => api.pointOptions() })
  const domains = useQuery({ queryKey: ['domains', activeUser?.id], queryFn: api.domains, enabled: isUnlearnedView })
  const names = new Map(points.data?.map((p) => [p.id, p.name]))
  const domainNames = new Map(domains.data?.map((d) => [d.id, d.name]))
  const filteredMasteries = filterMasteriesByLevel(masteries.data || [], isUnlearnedView ? undefined : levelFilter)
  const unlearnedPoints = isUnlearnedView ? computeUnlearnedPoints(points.data || [], masteries.data || []) : []
  const assess = useMutation({
    mutationFn: api.assess,
    onSuccess: () => {
      message.success('评估已记录')
      setOpen(false)
      form.resetFields()
      ;['masteries', 'overview', 'graph'].forEach((key) => queryClient.invalidateQueries({ queryKey: [key] }))
    },
    onError: (e) => message.error(errorText(e)),
  })
  const updateFilter = (nextDue: boolean, nextLevel?: MasteryLevel) => {
    const next = new URLSearchParams()
    if (nextDue && nextLevel !== 0) next.set('due', '1')
    if (nextLevel !== undefined) next.set('level', String(nextLevel))
    setParams(next, { replace: true })
  }
  const openAssessFor = (pointId?: number) => {
    form.resetFields()
    form.setFieldsValue({ point_id: pointId, source: 'self', score: 60 })
    setOpen(true)
  }
  return <>
    <PageTitle
      title="掌握度"
      description="用评估更新知识状态，系统会依据遗忘曲线安排下一次复习。"
      action={
        <Space wrap>
          <Select
            aria-label="筛选掌握等级"
            allowClear
            placeholder="全部等级"
            value={levelFilter}
            style={{ width: 132 }}
            options={levelMeta.map((meta, idx) => ({ value: idx, label: meta.name }))}
            onChange={(val) => updateFilter(dueOnly, val as MasteryLevel | undefined)}
          />
          <Checkbox
            checked={dueOnly && !isUnlearnedView}
            disabled={isUnlearnedView}
            onChange={(e) => updateFilter(e.target.checked, levelFilter)}
          >
            仅看待复习
          </Checkbox>
          {canWrite && <Button type="primary" icon={<PlusOutlined />} onClick={() => openAssessFor()}>新增评估</Button>}
        </Space>
      }
    />
    {isUnlearnedView ? (
      <>
        <div className="mastery-list">
          {unlearnedPoints.map((point) => (
            <Card
              key={point.id}
              size="small"
              hoverable
              className="mastery-clickable-card"
              onClick={() => navigate(dashboardLinks.graph({ pointId: point.id }))}
            >
              <Flex justify="space-between" align="center" gap={8}>
                <div>
                  <strong>{point.name}</strong>
                  <small>{domainNames.get(point.domain_id) || '知识领域'}</small>
                </div>
                <Tag color={levelMeta[0].color}>{levelMeta[0].name}</Tag>
              </Flex>
              <Flex justify="space-between" align="center" style={{ marginTop: 14 }}>
                <Text type="secondary">前往图谱学习或完成评估</Text>
                {canWrite && (
                  <Button
                    size="small"
                    type="link"
                    onClick={(e) => { e.stopPropagation(); openAssessFor(point.id) }}
                  >
                    首次评估
                  </Button>
                )}
              </Flex>
            </Card>
          ))}
        </div>
        {!masteries.isLoading && !points.isLoading && !unlearnedPoints.length && <Empty description="所有可见知识点都已记录评估" />}
      </>
    ) : (
      <>
        <div className="mastery-list">
          {filteredMasteries.map((item) => (
            <Card
              key={item.point_id}
              size="small"
              hoverable
              className="mastery-clickable-card"
              onClick={() => navigate(dashboardLinks.graph({ pointId: item.point_id }))}
            >
              <Flex justify="space-between" align="center">
                <div>
                  <strong>{names.get(item.point_id) || `知识点 #${item.point_id}`}</strong>
                  <small>复习 {item.review_count} 次 · 稳定期 {item.stability_days.toFixed(1)} 天</small>
                </div>
                <Tag color={levelMeta[item.level].color}>{levelMeta[item.level].name}</Tag>
              </Flex>
              <Progress percent={Math.round(item.effective_score)} strokeColor={levelMeta[item.level].color} />
              <Flex justify="space-between" align="center">
                <Text type="secondary">保持率 {Math.round(item.retention * 100)}%</Text>
                <Space size={8}>
                  <Text type={item.due ? 'danger' : 'secondary'}>{item.due ? '已到复习时间' : `下次 ${dayjs(item.next_review_at).format('MM-DD')}`}</Text>
                  {canWrite && (
                    <Button
                      size="small"
                      type="link"
                      style={{ paddingInline: 0 }}
                      onClick={(e) => { e.stopPropagation(); openAssessFor(item.point_id) }}
                    >
                      评估
                    </Button>
                  )}
                </Space>
              </Flex>
            </Card>
          ))}
        </div>
        {!masteries.isLoading && !filteredMasteries.length && (
          <Empty description={dueOnly ? '没有待复习知识点' : levelFilter !== undefined ? `“${levelMeta[levelFilter].name}”等级暂无知识点` : '还没有掌握度评估'} />
        )}
      </>
    )}
    <Modal title="新增掌握度评估" open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={assess.isPending}>
      <Form form={form} layout="vertical" initialValues={{ source: 'self', score: 60 }} onFinish={(values) => assess.mutate(values)}>
        <Form.Item name="point_id" label="知识点" rules={[{ required: true }]}><Select showSearch optionFilterProp="label" options={points.data?.map((p) => ({ value: p.id, label: p.name }))} /></Form.Item>
        <Form.Item name="source" label="评估来源"><Select options={[{ value: 'self', label: '自我评估' }, { value: 'quiz', label: '测验' }, { value: 'practice', label: '实践' }, { value: 'review', label: '复习' }]} /></Form.Item>
        <Form.Item name="score" label="得分" rules={[{ required: true }]}><InputNumber min={0} max={100} addonAfter="/ 100" style={{ width: '100%' }} /></Form.Item>
        <Form.Item name="note" label="备注"><Input.TextArea rows={3} maxLength={512} /></Form.Item>
      </Form>
    </Modal>
  </>
}

export function AdminOverviewPage() {
  const { data } = useQuery({ queryKey: ['admin-stats'], queryFn: api.adminStats })
  const stats = data ? [['用户', data.users], ['知识领域', data.domains], ['知识点', data.points], ['知识关系', data.relations], ['学习记录', data.logs], ['评估记录', data.assessments]] : []
  return <><PageTitle title="后台概览" description="检查系统内容规模和核心数据是否持续增长。" /><div className="metric-grid admin-metrics">{stats.map(([label, value]) => <Statistic key={label} title={label} value={value} />)}</div><section className="panel admin-note"><Title level={4}>运行状态</Title><Paragraph><CheckCircleOutlined className="success-icon" /> API、数据库与权限模块正在提供服务。数据库迁移和构建版本可通过服务端 CLI 检查。</Paragraph></section></>
}

export function AdminUsersPage() {
  const [page, setPage] = useState(1)
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<User | null>(null)
  const [form] = Form.useForm()
  const queryClient = useQueryClient()
  const { message } = AntApp.useApp()
  const users = useQuery({ queryKey: ['users', page], queryFn: () => api.users({ page, page_size: 10 }) })
  const save = useMutation({
    mutationFn: (values: Record<string, unknown>) => editing ? api.updateUser(editing.id, values) : api.createUser(values),
    onSuccess: () => { message.success(editing ? '用户信息已更新' : '用户已创建'); setOpen(false); setEditing(null); form.resetFields(); queryClient.invalidateQueries({ queryKey: ['users'] }) },
    onError: (e) => message.error(errorText(e)),
  })
  const update = useMutation({ mutationFn: ({ user, status }: { user: User; status: string }) => api.updateUser(user.id, { status }), onSuccess: () => queryClient.invalidateQueries({ queryKey: ['users'] }), onError: (e) => message.error(errorText(e)) })
  const stageLabels: Record<string, string> = { preschool: '学龄前', primary: '小学', middle: '初中', high: '高中', university: '大学', adult: '成人' }
  return <><PageTitle title="用户管理" description="管理账号角色、个人档案（年龄/阶段/学习目标）与启用状态，服务端会保护最后一个管理员。" action={<Button type="primary" icon={<PlusOutlined />} onClick={() => { setEditing(null); form.resetFields(); form.setFieldsValue({ role: 'learner', learner_stage: 'adult' }); setOpen(true) }}>新建用户</Button>} /><section className="panel table-panel"><Table rowKey="id" dataSource={users.data?.items} loading={users.isLoading} pagination={false} scroll={{ x: 880 }} columns={[
    { title: '用户', dataIndex: 'username', render: (value, row: User) => <div><strong>{row.display_name || value}</strong> {row.managed_by_user_id ? <Tag color="purple">关联子账号</Tag> : null}<small className="table-subline">@{value} · {row.email || '未填写邮箱'}</small></div> },
    { title: '档案 / 阶段', render: (_, row: User) => <div><Tag color="cyan">{stageLabels[row.learner_stage] || row.learner_stage}</Tag>{row.age != null ? <Tag>{row.age} 岁</Tag> : null}<small className="table-subline">{row.grade_or_title || ''} {row.learning_goal ? `· ${row.learning_goal}` : ''}</small></div> },
    { title: '角色', dataIndex: 'role', width: 100, render: (value) => <Tag color={value === 'admin' ? 'gold' : 'blue'}>{value === 'admin' ? '管理员' : '学习者'}</Tag> },
    { title: '状态', dataIndex: 'status', width: 90, render: (value) => <Tag color={value === 'active' ? 'green' : 'default'}>{value === 'active' ? '启用' : '停用'}</Tag> },
    { title: '最近登录', dataIndex: 'last_login_at', width: 150, render: (value) => value ? dayjs(value).format('YYYY-MM-DD HH:mm') : '从未登录' },
    { title: '操作', width: 140, render: (_, row: User) => <Space size={4}><Button type="link" size="small" onClick={() => { setEditing(row); form.setFieldsValue(row); setOpen(true) }}>编辑</Button><Button type="link" size="small" onClick={() => update.mutate({ user: row, status: row.status === 'active' ? 'disabled' : 'active' })}>{row.status === 'active' ? '停用' : '启用'}</Button></Space> },
  ]} /><Pagination current={page} total={users.data?.total} pageSize={10} showSizeChanger={false} onChange={setPage} /></section><Modal title={editing ? `编辑用户：${editing.display_name || editing.username}` : '新建用户'} open={open} onCancel={() => { setOpen(false); setEditing(null) }} onOk={() => form.submit()} confirmLoading={save.isPending}><Form form={form} layout="vertical" onFinish={(v) => save.mutate(v)}><Row gutter={12}><Col span={12}><Form.Item name="username" label="用户名" rules={[{ required: !editing }, { min: 3 }]}><Input disabled={Boolean(editing)} /></Form.Item></Col><Col span={12}><Form.Item name="display_name" label="显示名称"><Input /></Form.Item></Col></Row><Row gutter={12}><Col span={12}><Form.Item name="password" label={editing ? '重置密码（留空不改）' : '初始密码'} rules={editing ? [] : [{ required: true }, { min: 8 }]}><Input.Password /></Form.Item></Col><Col span={12}><Form.Item name="role" label="角色"><Select options={[{ value: 'learner', label: '学习者' }, { value: 'admin', label: '管理员' }]} /></Form.Item></Col></Row><Row gutter={12}><Col span={8}><Form.Item name="age" label="年龄"><InputNumber min={0} max={130} style={{ width: '100%' }} /></Form.Item></Col><Col span={8}><Form.Item name="learner_stage" label="阶段"><Select options={[{ value: 'preschool', label: '学龄前' }, { value: 'primary', label: '小学' }, { value: 'middle', label: '初中' }, { value: 'high', label: '高中' }, { value: 'university', label: '大学' }, { value: 'adult', label: '成人' }]} /></Form.Item></Col><Col span={8}><Form.Item name="grade_or_title" label="年级/职业"><Input /></Form.Item></Col></Row><Form.Item name="learning_goal" label="学习目标"><Input.TextArea rows={2} /></Form.Item></Form></Modal></>
}

export function AdminKnowledgePage() {
  const queryClient = useQueryClient()
  const { message } = AntApp.useApp()
  const domains = useQuery({ queryKey: ['domains'], queryFn: api.domains })
  const points = useQuery({ queryKey: ['points-admin'], queryFn: () => api.points({ page_size: 200 }) })
  const relations = useQuery({ queryKey: ['relations'], queryFn: api.relations })
  const [modal, setModal] = useState<'domain' | 'point' | 'relation' | null>(null)
  const [form] = Form.useForm()
  const refresh = () => ['domains', 'points-admin', 'point-options', 'relations', 'graph'].forEach((key) => queryClient.invalidateQueries({ queryKey: [key] }))
  const mutate = useMutation<unknown, Error, { kind: string; values: Record<string, unknown> }>({ mutationFn: ({ kind, values }) => kind === 'domain' ? api.createDomain(values) : kind === 'point' ? api.createPoint({ ...values, tags: typeof values.tags === 'string' ? values.tags.split(',').map((v) => v.trim()).filter(Boolean) : [] }) : api.createRelation(values), onSuccess: () => { message.success('已保存'); setModal(null); form.resetFields(); refresh() }, onError: (e) => message.error(errorText(e)) })
  const remove = async (kind: string, id: number) => { try { if (kind === 'domain') await api.deleteDomain(id); else if (kind === 'point') await api.deletePoint(id); else await api.deleteRelation(id); message.success('已删除'); refresh() } catch (e) { message.error(errorText(e)) } }
  const pointNames = new Map(points.data?.items.map((p) => [p.id, p.name]))
  const tabItems = [
    { key: 'domains', label: `领域 ${domains.data?.length || 0}`, children: <KnowledgeTable data={domains.data || []} kind="domain" onDelete={remove} /> },
    { key: 'points', label: `知识点 ${points.data?.total || 0}`, children: <KnowledgeTable data={points.data?.items || []} kind="point" domains={domains.data} onDelete={remove} /> },
    { key: 'relations', label: `关系 ${relations.data?.length || 0}`, children: <Table rowKey="id" dataSource={relations.data} pagination={false} columns={[{ title: '起点', dataIndex: 'source_id', render: (v) => pointNames.get(v) || `#${v}` }, { title: '关系', dataIndex: 'type', render: (v) => <Tag>{v}</Tag> }, { title: '终点', dataIndex: 'target_id', render: (v) => pointNames.get(v) || `#${v}` }, { title: '', width: 64, render: (_, row: Relation) => <Popconfirm title="删除该关系？" onConfirm={() => remove('relation', row.id)}><Button danger type="text" icon={<DeleteOutlined />} /></Popconfirm> }]} /> },
  ]
  return <><PageTitle title="知识库管理" description="维护领域、知识点及其结构关系；前置关系会进行环路校验。" action={<Space><Button onClick={() => setModal('domain')}>新建领域</Button><Button onClick={() => setModal('relation')}>新建关系</Button><Button type="primary" icon={<PlusOutlined />} onClick={() => setModal('point')}>新建知识点</Button></Space>} /><section className="panel table-panel"><Tabs items={tabItems} /></section><Modal title={modal === 'domain' ? '新建领域' : modal === 'point' ? '新建知识点' : '新建关系'} open={Boolean(modal)} onCancel={() => setModal(null)} onOk={() => form.submit()} confirmLoading={mutate.isPending}><Form form={form} layout="vertical" initialValues={modal === 'domain' ? { color: '#0f766e', sort_order: 0 } : modal === 'point' ? { difficulty: 1 } : { type: 'prerequisite' }} onFinish={(values) => mutate.mutate({ kind: modal!, values })}>{modal === 'domain' && <><Form.Item name="name" label="领域名称" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="description" label="说明"><Input.TextArea /></Form.Item><Form.Item name="color" label="标识色"><Input type="color" /></Form.Item></>}{modal === 'point' && <><Form.Item name="domain_id" label="所属领域" rules={[{ required: true }]}><Select options={domains.data?.map((d) => ({ value: d.id, label: d.name }))} /></Form.Item><Form.Item name="name" label="知识点名称" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="summary" label="摘要"><Input.TextArea rows={2} /></Form.Item><Form.Item name="difficulty" label="难度"><InputNumber min={1} max={5} /></Form.Item><Form.Item name="tags" label="标签（逗号分隔）"><Input /></Form.Item></>}{modal === 'relation' && <><Form.Item name="source_id" label="起点" rules={[{ required: true }]}><Select showSearch optionFilterProp="label" options={points.data?.items.map((p) => ({ value: p.id, label: p.name }))} /></Form.Item><Form.Item name="type" label="关系"><Select options={[{ value: 'prerequisite', label: '前置' }, { value: 'related', label: '相关' }, { value: 'extends', label: '延伸' }]} /></Form.Item><Form.Item name="target_id" label="终点" rules={[{ required: true }]}><Select showSearch optionFilterProp="label" options={points.data?.items.map((p) => ({ value: p.id, label: p.name }))} /></Form.Item></>}</Form></Modal></>
}

function KnowledgeTable({ data, kind, domains, onDelete }: { data: (Domain | Point)[]; kind: string; domains?: Domain[]; onDelete: (kind: string, id: number) => void }) {
  const domainNames = new Map(domains?.map((d) => [d.id, d.name]))
  if (kind === 'domain') return <Table<Domain> rowKey="id" dataSource={data as Domain[]} pagination={false} scroll={{ x: 620 }} columns={[
    { title: '领域', dataIndex: 'name', render: (v, row) => <Space><span className="color-dot" style={{ background: row.color }} /> <strong>{v}</strong></Space> }, { title: '说明', dataIndex: 'description' }, { title: '知识点', dataIndex: 'point_count', width: 100 }, { title: '', width: 64, render: (_, row) => <Popconfirm title="删除该领域？" onConfirm={() => onDelete(kind, row.id)}><Button danger type="text" icon={<DeleteOutlined />} /></Popconfirm> },
  ]} />
  return <Table<Point> rowKey="id" dataSource={data as Point[]} pagination={false} scroll={{ x: 620 }} columns={[
    { title: '配图', width: 80, render: (_, row) => <KnowledgeImageAdmin point={row} /> },
    { title: '知识点', dataIndex: 'name', render: (v, row) => <div><strong>{v}</strong><small className="table-subline">{row.summary || '暂无摘要'}</small></div> }, { title: '领域', dataIndex: 'domain_id', width: 130, render: (v) => domainNames.get(v) }, { title: '难度', dataIndex: 'difficulty', width: 100, render: (v) => `${v} / 5` }, { title: '标签', dataIndex: 'tags', render: (tags: string[]) => tags.map((tag) => <Tag key={tag}>{tag}</Tag>) }, { title: '', width: 64, render: (_, row) => <Popconfirm title="删除该知识点？" onConfirm={() => onDelete(kind, row.id)}><Button danger type="text" icon={<DeleteOutlined />} /></Popconfirm> },
  ]} />
}
