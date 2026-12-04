import { useEffect, useState } from 'react'
import { useSearchParams, useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert, App as AntApp, Button, Card, Col, DatePicker, Descriptions, Empty, Flex, Form, Input, InputNumber,
  Modal, Popconfirm, Row, Select, Space, Table, Tabs, Tag, Typography,
} from 'antd'
import {
  CopyOutlined, DeleteOutlined, EditOutlined, LinkOutlined, PlusOutlined,
  ShareAltOutlined, SwapOutlined, TeamOutlined, UserOutlined, BookOutlined,
} from '@ant-design/icons'
import dayjs from 'dayjs'
import { api, ApiError, type Domain, type LinkedAccount, type Point, type ShareLink, type User } from './api/client'
import { KnowledgeImagesEditor } from './knowledge-visual'
import { useAuth } from './auth'
import { parseProfileTab } from './dashboard-navigation'
import { parseBirthDateString, resolveProfileAgeState } from './profile-age'

function toDayjsBirthDate(raw?: string | null) {
  return parseBirthDateString(raw) ? dayjs(raw!) : null
}

function normalizeBirthDateSubmit(values: Record<string, unknown>) {
  const state = resolveProfileAgeState(values.birth_date)
  return {
    ...values,
    birth_date: state.birthDate,
    ...(state.hasBirthDate && state.computedAge !== undefined ? { age: state.computedAge } : {}),
  }
}

const { Title, Paragraph, Text } = Typography

export const stageOptions = [
  { value: 'preschool', label: '学龄前儿童' },
  { value: 'primary', label: '小学生' },
  { value: 'middle', label: '初中生' },
  { value: 'high', label: '高中生' },
  { value: 'university', label: '大学生 / 研究生' },
  { value: 'adult', label: '成人 / 职场专业人士' },
]

export const topicOptions = [
  { value: 'english', label: '英语 / 听力阅读' },
  { value: 'math', label: '数学 / 逻辑思维' },
  { value: 'chinese', label: '语文 / 阅读写作' },
  { value: 'science', label: '科学 / 自然科学' },
  { value: 'algorithm', label: '算法 / 计算机论文' },
  { value: 'career', label: '工作业务 / 工程架构' },
]

export function stageLabel(stage?: string) {
  return stageOptions.find((item) => item.value === stage)?.label || stage || '成人'
}

function errorText(error: unknown) {
  return error instanceof ApiError ? error.message : '操作失败，请稍后重试'
}

function PageTitle({ title, description, action }: { title: string; description: string; action?: React.ReactNode }) {
  return <div className="page-title"><div><Title level={2}>{title}</Title><Paragraph>{description}</Paragraph></div>{action}</div>
}

export function ProfileFamilyPage() {
  const { user, activeUser, actAsPermission, canWrite, refreshAuth, switchPerspective } = useAuth()
  const { message } = AntApp.useApp()
  const [params, setParams] = useSearchParams()
  const activeTab = parseProfileTab(params.get('tab'))
  const queryClient = useQueryClient()
  const [profileForm] = Form.useForm()
  const [childForm] = Form.useForm()
  const [shareForm] = Form.useForm()
  const [acceptForm] = Form.useForm()
  const [domainForm] = Form.useForm()
  const [pointForm] = Form.useForm()

  const profileBirthDate = Form.useWatch('birth_date', profileForm)
  const childBirthDate = Form.useWatch('birth_date', childForm)
  const profileAgeState = resolveProfileAgeState(profileBirthDate)
  const childAgeState = resolveProfileAgeState(childBirthDate)

  const [childModal, setChildModal] = useState<{ open: boolean; editing?: User; relationLabel?: string }>({ open: false })
  const [shareModal, setShareModal] = useState(false)
  const [createdShare, setCreatedShare] = useState<ShareLink | null>(null)
  const [domainModal, setDomainModal] = useState<{ open: boolean; editing?: Domain }>({ open: false })
  const [pointModal, setPointModal] = useState<{ open: boolean; editing?: Point }>({ open: false })

  const domains = useQuery({ queryKey: ['domains', activeUser?.id], queryFn: api.domains })
  const points = useQuery({ queryKey: ['points-custom', activeUser?.id], queryFn: () => api.points({ page_size: 200 }) })
  const linked = useQuery({ queryKey: ['linked-accounts'], queryFn: api.linkedAccounts })
  const shares = useQuery({ queryKey: ['share-links'], queryFn: api.shareLinks })

  useEffect(() => {
    if (activeUser) {
      const ageState = resolveProfileAgeState(activeUser.birth_date)
      profileForm.setFieldsValue({
        display_name: activeUser.display_name,
        email: activeUser.email,
        birth_date: toDayjsBirthDate(activeUser.birth_date),
        age: ageState.hasBirthDate ? ageState.computedAge : (activeUser.age ?? undefined),
        learner_stage: activeUser.learner_stage || 'adult',
        grade_or_title: activeUser.grade_or_title,
        learning_goal: activeUser.learning_goal,
        bio: activeUser.bio,
        focus_domain_ids: activeUser.focus_domain_ids || [],
        focus_topics: activeUser.focus_topics || [],
      })
    }
  }, [activeUser, profileForm])

  useEffect(() => {
    if (profileAgeState.hasBirthDate && profileAgeState.computedAge !== undefined) {
      profileForm.setFieldValue('age', profileAgeState.computedAge)
    }
  }, [profileAgeState.hasBirthDate, profileAgeState.computedAge, profileForm])

  useEffect(() => {
    if (childModal.open && childAgeState.hasBirthDate && childAgeState.computedAge !== undefined) {
      childForm.setFieldValue('age', childAgeState.computedAge)
    }
  }, [childModal.open, childAgeState.hasBirthDate, childAgeState.computedAge, childForm])

  const saveProfile = useMutation({
    mutationFn: (values: Record<string, unknown>) => api.updateProfile(values),
    onSuccess: async () => {
      message.success('个人档案与学习偏好已保存')
      await refreshAuth()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const applyTemplate = useMutation({
    mutationFn: (tpl: 'child_k12' | 'adult_career') => api.applyKnowledgeTemplate(tpl),
    onSuccess: async (newDomains, tpl) => {
      const ids = newDomains.filter((d) => d.owner_user_id === activeUser?.id).map((d) => d.id)
      const topics = tpl === 'child_k12' ? ['english', 'math', 'chinese'] : ['career', 'algorithm', 'english']
      if (canWrite) {
        await api.updateProfile({ focus_domain_ids: ids, focus_topics: topics }).catch(() => undefined)
      }
      message.success(tpl === 'child_k12' ? '已初始化少儿学科（英语、数学、语文）及基础知识点' : '已初始化成人领域（工作、算法、职场英语）及基础知识点')
      await refreshAuth()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const saveChild = useMutation({
    mutationFn: async (values: Record<string, unknown>) => {
      if (childModal.editing) {
        return api.updateChild(childModal.editing.id, values)
      }
      return api.createChild(values)
    },
    onSuccess: async (saved) => {
      message.success(childModal.editing ? '子账号信息已更新' : `已创建关联账号：${saved.display_name}`)
      setChildModal({ open: false })
      childForm.resetFields()
      await refreshAuth()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const removeRel = useMutation({
    mutationFn: (relationId: number) => api.removeRelation(relationId),
    onSuccess: async () => {
      message.success('已解除关联')
      await refreshAuth()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const createShare = useMutation({
    mutationFn: (values: Record<string, unknown>) => api.createShareLink(values),
    onSuccess: (link) => {
      message.success('分享授权链接已生成')
      setCreatedShare(link)
      queryClient.invalidateQueries({ queryKey: ['share-links'] })
    },
    onError: (e) => message.error(errorText(e)),
  })

  const revokeShare = useMutation({
    mutationFn: (id: number) => api.revokeShareLink(id),
    onSuccess: () => {
      message.success('分享链接已撤销')
      queryClient.invalidateQueries({ queryKey: ['share-links'] })
    },
    onError: (e) => message.error(errorText(e)),
  })

  const acceptShare = useMutation({
    mutationFn: (values: { token: string; relation_label?: string }) => api.acceptShareLink(values),
    onSuccess: async (rel) => {
      message.success(`成功关联 ${rel.user.display_name || rel.user.username}，现在可以在右上角切换视角了`)
      acceptForm.resetFields()
      await refreshAuth()
    },
    onError: (e) => message.error(errorText(e)),
  })

  const saveCustomDomain = useMutation({
    mutationFn: (values: Record<string, unknown>) =>
      domainModal.editing
        ? api.updateCustomDomain(domainModal.editing.id, values)
        : api.createCustomDomain(values),
    onSuccess: () => {
      message.success('自定义学科/领域已保存')
      setDomainModal({ open: false })
      domainForm.resetFields()
      queryClient.invalidateQueries({ queryKey: ['domains'] })
      queryClient.invalidateQueries({ queryKey: ['graph'] })
      queryClient.invalidateQueries({ queryKey: ['overview'] })
    },
    onError: (e) => message.error(errorText(e)),
  })

  const deleteCustomDomain = async (id: number) => {
    try {
      await api.deleteCustomDomain(id)
      message.success('学科/领域已删除')
      queryClient.invalidateQueries({ queryKey: ['domains'] })
      queryClient.invalidateQueries({ queryKey: ['graph'] })
    } catch (e) {
      message.error(errorText(e))
    }
  }

  const saveCustomPoint = useMutation({
    mutationFn: (values: Record<string, unknown>) => {
      const payload = {
        ...values,
        parent_id: pointModal.editing?.parent_id,
        tags: typeof values.tags === 'string' ? values.tags.split(',').map((s) => s.trim()).filter(Boolean) : values.tags || [],
      }
      return pointModal.editing
        ? api.updateCustomPoint(pointModal.editing.id, payload)
        : api.createCustomPoint(payload)
    },
    onSuccess: () => {
      message.success('知识点已保存')
      setPointModal({ open: false })
      pointForm.resetFields()
      queryClient.invalidateQueries({ queryKey: ['points-custom'] })
      queryClient.invalidateQueries({ queryKey: ['point-options'] })
      queryClient.invalidateQueries({ queryKey: ['domains'] })
      queryClient.invalidateQueries({ queryKey: ['graph'] })
      queryClient.invalidateQueries({ queryKey: ['overview'] })
    },
    onError: (e) => message.error(errorText(e)),
  })

  const deleteCustomPoint = async (id: number) => {
    try {
      await api.deleteCustomPoint(id)
      message.success('知识点已删除')
      queryClient.invalidateQueries({ queryKey: ['points-custom'] })
      queryClient.invalidateQueries({ queryKey: ['point-options'] })
      queryClient.invalidateQueries({ queryKey: ['domains'] })
      queryClient.invalidateQueries({ queryKey: ['graph'] })
    } catch (e) {
      message.error(errorText(e))
    }
  }

  const childAccounts = (linked.data || []).filter((item) => item.direction === 'child')
  const guardianAccounts = (linked.data || []).filter((item) => item.direction === 'guardian')
  const shareTargetOptions = [
    ...(user ? [{ value: user.id, label: `${user.display_name || user.username} (我自己)` }] : []),
    ...childAccounts
      .filter((item) => item.permission === 'guardian')
      .map((item) => ({ value: item.user.id, label: `${item.user.display_name || item.user.username} (子账号)` })),
  ]

  const copyShareUrl = (token: string) => {
    const url = `${window.location.origin}/family/accept?token=${encodeURIComponent(token)}`
    void navigator.clipboard?.writeText(url)
    message.success('已复制分享授权链接，可发送给家人')
  }

  const openCreateChild = () => {
    setChildModal({ open: true })
    childForm.resetFields()
    childForm.setFieldsValue({
      relation_label: '父母',
      learner_stage: 'primary',
      birth_date: null,
      age: 8,
      grade_or_title: '二年级',
      focus_topics: ['english', 'math', 'chinese'],
    })
  }

  const openEditChild = (item: LinkedAccount) => {
    setChildModal({ open: true, editing: item.user, relationLabel: item.relation_label })
    const ageState = resolveProfileAgeState(item.user.birth_date)
    childForm.setFieldsValue({
      username: item.user.username,
      display_name: item.user.display_name,
      relation_label: item.relation_label,
      birth_date: toDayjsBirthDate(item.user.birth_date),
      age: ageState.hasBirthDate ? ageState.computedAge : (item.user.age ?? undefined),
      learner_stage: item.user.learner_stage,
      grade_or_title: item.user.grade_or_title,
      learning_goal: item.user.learning_goal,
      focus_topics: item.user.focus_topics,
    })
  }

  const customDomains = (domains.data || []).filter((d) => d.owner_user_id === activeUser?.id)
  const domainNameMap = new Map((domains.data || []).map((d) => [d.id, d.name]))

  return <>
    <PageTitle
      title="个人档案、家庭关联与自定义学科"
      description="配置当前视角用户的年龄、学习阶段与自定义科目（如小孩的英语/数学/语文、大人的工作/专业技术），并管理家庭子账号与分享授权。"
      action={<Space>
        <Button icon={<BookOutlined />} disabled={!canWrite} loading={applyTemplate.isPending} onClick={() => applyTemplate.mutate('child_k12')}>一键启用少儿学科 (英/数/语)</Button>
        <Button icon={<BookOutlined />} disabled={!canWrite} loading={applyTemplate.isPending} onClick={() => applyTemplate.mutate('adult_career')}>一键启用成人领域 (工作/算法/英语)</Button>
      </Space>}
    />

    <Tabs
      activeKey={activeTab}
      onChange={(key) => setParams({ tab: key }, { replace: true })}
      items={[
        {
          key: 'profile',
          label: `个人档案与偏好 (${activeUser?.display_name || activeUser?.username})`,
          children: (
            <Row gutter={[20, 20]}>
              <Col xs={24} lg={15}>
                <section className="panel">
                  <div className="section-heading">
                    <Title level={4}><UserOutlined /> 当前视角用户档案：{activeUser?.display_name || activeUser?.username}</Title>
                    <Tag color={actAsPermission === 'self' ? 'teal' : actAsPermission === 'guardian' ? 'blue' : 'gold'}>
                      {actAsPermission === 'self' ? '本人视角' : actAsPermission === 'guardian' ? '协同管理视角' : '陪伴只读视角'}
                    </Tag>
                  </div>
                  <Form form={profileForm} layout="vertical" disabled={!canWrite} onFinish={(v) => saveProfile.mutate(normalizeBirthDateSubmit(v))}>
                    <Row gutter={16}>
                      <Col xs={24} sm={12}><Form.Item name="display_name" label="昵称 / 姓名" rules={[{ required: true }]}><Input placeholder="例如：小明 / 张工" /></Form.Item></Col>
                      <Col xs={24} sm={12}><Form.Item name="email" label="邮箱"><Input placeholder="可选" /></Form.Item></Col>
                      <Col xs={24} sm={8}>
                        <Form.Item name="birth_date" label="出生日期">
                          <DatePicker
                            format="YYYY-MM-DD"
                            allowClear
                            style={{ width: '100%' }}
                            placeholder="选择或输入 YYYY-MM-DD"
                            disabledDate={(d) => Boolean(d && d.isAfter(dayjs(), 'day'))}
                          />
                        </Form.Item>
                      </Col>
                      <Col xs={24} sm={8}>
                        <Form.Item name="age" label={profileAgeState.hasBirthDate ? '年龄（由生日自动计算）' : '年龄'}>
                          <InputNumber
                            min={0}
                            max={130}
                            style={{ width: '100%' }}
                            disabled={!canWrite || profileAgeState.hasBirthDate}
                            placeholder={profileAgeState.hasBirthDate ? '自动计算' : '例如 8 或 35'}
                          />
                        </Form.Item>
                      </Col>
                      <Col xs={24} sm={8}><Form.Item name="learner_stage" label="身份 / 学习阶段"><Select options={stageOptions} /></Form.Item></Col>
                      <Col xs={24} sm={12}><Form.Item name="grade_or_title" label="年级 / 职业方向"><Input placeholder="例如：小学二年级 / 后端架构师" /></Form.Item></Col>
                      <Col xs={24} sm={12}><Form.Item name="focus_topics" label="关注的学習主题标签"><Select mode="tags" options={topicOptions} placeholder="选择或输入自定义学习主题" /></Form.Item></Col>
                    </Row>
                    <Form.Item name="focus_domain_ids" label="重点关注的知识领域/科目（留空默认展示全部可见科目）">
                      <Select mode="multiple" allowClear placeholder="选择当前用户重点学习的科目" options={domains.data?.map((d) => ({ value: d.id, label: `${d.name}${d.owner_user_id ? ' (专属)' : ' (公共)'}` }))} />
                    </Form.Item>
                    <Form.Item name="learning_goal" label="近期学习目标"><Input.TextArea rows={2} placeholder="例如：每天坚持 20 分钟英语听力与数学应用题 / 掌握分布式一致性协议" /></Form.Item>
                    <Form.Item name="bio" label="个人简介与备注"><Input.TextArea rows={2} /></Form.Item>
                    {canWrite && <Button type="primary" htmlType="submit" loading={saveProfile.isPending}>保存档案与学习配置</Button>}
                  </Form>
                </section>
              </Col>
              <Col xs={24} lg={9}>
                <section className="panel">
                  <Title level={4}>档案摘要</Title>
                  <Descriptions column={1} bordered size="small">
                    <Descriptions.Item label="用户名">@{activeUser?.username}</Descriptions.Item>
                    <Descriptions.Item label="显示名称">{activeUser?.display_name}</Descriptions.Item>
                    <Descriptions.Item label="年龄">{activeUser?.age != null ? `${activeUser.age} 岁` : '未设置'}{activeUser?.birth_date ? ` (${activeUser.birth_date})` : ''}</Descriptions.Item>
                    <Descriptions.Item label="阶段 / 年级">{stageLabel(activeUser?.learner_stage)} {activeUser?.grade_or_title ? `· ${activeUser.grade_or_title}` : ''}</Descriptions.Item>
                    <Descriptions.Item label="关注主题">{activeUser?.focus_topics?.length ? activeUser.focus_topics.map((t) => <Tag key={t} color="cyan">{t}</Tag>) : '未指定'}</Descriptions.Item>
                    <Descriptions.Item label="学习目标">{activeUser?.learning_goal || '暂未设置'}</Descriptions.Item>
                    <Descriptions.Item label="独立登录密码">{activeUser?.has_password ? <Tag color="green">已设置（可独立登录）</Tag> : <Tag color="orange">免密代管子账号</Tag>}</Descriptions.Item>
                  </Descriptions>
                </section>
              </Col>
            </Row>
          ),
        },
        {
          key: 'subjects',
          label: `自定义科目与知识点 (${customDomains.length})`,
          children: (
            <Row gutter={[20, 20]}>
              <Col xs={24} lg={10}>
                <section className="panel table-panel">
                  <div className="section-heading">
                    <Title level={4}>当前视角专属科目 / 领域</Title>
                    {canWrite && <Button type="primary" size="small" icon={<PlusOutlined />} onClick={() => { setDomainModal({ open: true }); domainForm.setFieldsValue({ color: '#0ea5e9', sort_order: 1 }) }}>新建科目</Button>}
                  </div>
                  <Paragraph type="secondary">例如小孩可配置“英语、数学、语文”，大人可配置“工作业务、算法、职场英语”。</Paragraph>
                  <Table<Domain>
                    rowKey="id"
                    size="small"
                    pagination={false}
                    dataSource={domains.data || []}
                    columns={[
                      { title: '科目/领域', dataIndex: 'name', render: (v, row) => <Space><span className="color-dot" style={{ background: row.color || '#0f766e' }} /><strong>{v}</strong><Tag color={row.owner_user_id ? 'blue' : 'default'}>{row.owner_user_id ? '个人专属' : '系统公共'}</Tag></Space> },
                      { title: '知识点', dataIndex: 'point_count', width: 72 },
                      {
                        title: '操作',
                        width: 96,
                        render: (_, row) => row.owner_user_id === activeUser?.id && canWrite ? (
                          <Space size={2}>
                            <Button type="text" size="small" icon={<EditOutlined />} onClick={() => { setDomainModal({ open: true, editing: row }); domainForm.setFieldsValue(row) }} />
                            <Popconfirm title="删除该专属科目？" description="需先清空该科目下的知识点" onConfirm={() => deleteCustomDomain(row.id)}>
                              <Button danger type="text" size="small" icon={<DeleteOutlined />} />
                            </Popconfirm>
                          </Space>
                        ) : '-',
                      },
                    ]}
                  />
                </section>
              </Col>
              <Col xs={24} lg={14}>
                <section className="panel table-panel">
                  <div className="section-heading">
                    <Title level={4}>科目下的知识点清单</Title>
                    {canWrite && <Button type="primary" size="small" icon={<PlusOutlined />} onClick={() => { setPointModal({ open: true }); pointForm.setFieldsValue({ domain_id: customDomains[0]?.id || domains.data?.[0]?.id, difficulty: 2 }) }}>新建知识点</Button>}
                  </div>
                  <Table<Point>
                    rowKey="id"
                    size="small"
                    pagination={{ pageSize: 8 }}
                    dataSource={points.data?.items || []}
                    columns={[
                      { title: '知识点', dataIndex: 'name', render: (v, row) => <div><strong>{v}</strong><small className="table-subline">{row.summary || '暂无说明'}</small></div> },
                      { title: '所属科目', dataIndex: 'domain_id', width: 140, render: (v) => domainNameMap.get(v) || `#${v}` },
                      { title: '标签', dataIndex: 'tags', width: 150, render: (tags: string[]) => tags?.map((t) => <Tag key={t}>{t}</Tag>) },
                      {
                        title: '操作',
                        width: 80,
                        render: (_, row) => canWrite && (row.created_by === activeUser?.id || customDomains.some((d) => d.id === row.domain_id)) ? (
                          <Space><Button type="link" size="small" onClick={() => { setPointModal({ open: true, editing: row }); pointForm.setFieldsValue({ ...row, tags: row.tags.join(',') }) }}>编辑</Button><Popconfirm title="删除该知识点？" onConfirm={() => deleteCustomPoint(row.id)}>
                            <Button danger type="text" size="small" icon={<DeleteOutlined />} />
                          </Popconfirm></Space>
                        ) : '-',
                      },
                    ]}
                  />
                </section>
              </Col>
            </Row>
          ),
        },
        {
          key: 'family',
          label: `家庭子账号与分享授权 (${childAccounts.length})`,
          children: (
            <Row gutter={[20, 20]}>
              <Col xs={24} xl={14}>
                <section className="panel table-panel">
                  <div className="section-heading">
                    <Title level={4}><TeamOutlined /> 我管理或关联的小孩 / 子用户</Title>
                    <Space>
                      <Button icon={<ShareAltOutlined />} onClick={() => { setCreatedShare(null); shareForm.setFieldsValue({ target_user_id: childAccounts[0]?.user.id || user?.id, permission: 'viewer', default_relation_label: '家人', max_uses: 5, expires_in_hours: 72 }); setShareModal(true) }}>生成家人分享链接</Button>
                      <Button type="primary" icon={<PlusOutlined />} onClick={openCreateChild}>添加小孩 / 子用户</Button>
                    </Space>
                  </div>
                  <Paragraph type="secondary">创建或绑定小孩账号后，可一键切换到小孩视角查看或记录其英语、数学、语文等学习进展，也可生成分享链接发给家人共同关注。</Paragraph>
                  {childAccounts.length ? (
                    <Table<LinkedAccount>
                      rowKey="relation_id"
                      pagination={false}
                      dataSource={childAccounts}
                      columns={[
                        {
                          title: '关联用户',
                           render: (_, row) => (
                            <div>
                              <strong>{row.user.display_name || row.user.username}</strong>{' '}
                              <Tag color="cyan">{stageLabel(row.user.learner_stage)}</Tag>
                              {row.user.age != null && <Tag>{row.user.age} 岁</Tag>}
                              <small className="table-subline">@{row.user.username} · {row.user.grade_or_title || ''} · {row.user.learning_goal || '暂无学习目标'}</small>
                            </div>
                          ),
                        },
                        { title: '我的身份', dataIndex: 'relation_label', width: 100, render: (v) => <Tag>{v}</Tag> },
                        { title: '授权权限', dataIndex: 'permission', width: 110, render: (v) => <Tag color={v === 'guardian' ? 'green' : 'gold'}>{v === 'guardian' ? '协同管理' : '陪伴只读'}</Tag> },
                        {
                          title: '操作',
                          width: 240,
                          render: (_, row) => (
                            <Space size={4}>
                              <Button
                                type={activeUser?.id === row.user.id ? 'default' : 'primary'}
                                size="small"
                                icon={<SwapOutlined />}
                                onClick={() => void switchPerspective(activeUser?.id === row.user.id ? null : row.user.id)}
                              >
                                {activeUser?.id === row.user.id ? '切回本人' : '切换视角'}
                              </Button>
                              {row.permission === 'guardian' && (
                                <Button size="small" icon={<EditOutlined />} onClick={() => openEditChild(row)}>编辑</Button>
                              )}
                              <Popconfirm title="解除与该用户的关联？" onConfirm={() => removeRel.mutate(row.relation_id)}>
                                <Button danger type="text" size="small" icon={<DeleteOutlined />} />
                              </Popconfirm>
                            </Space>
                          ),
                        },
                      ]}
                    />
                  ) : (
                    <Empty description="暂未关联小孩或家庭成员，可点击右上角添加子用户或输入家人分享码" />
                  )}

                  {guardianAccounts.length > 0 && (
                    <div style={{ marginTop: 24 }}>
                      <Title level={5}>已授权访问的家人列表</Title>
                      <Table<LinkedAccount>
                        rowKey="relation_id"
                        size="small"
                        pagination={false}
                        dataSource={guardianAccounts}
                        columns={[
                          { title: '家人账号', render: (_, row) => `${row.user.display_name || row.user.username} (@${row.user.username})` },
                          { title: '关系称谓', dataIndex: 'relation_label', render: (v) => <Tag>{v}</Tag> },
                          { title: '权限级别', dataIndex: 'permission', render: (v) => <Tag color={v === 'guardian' ? 'green' : 'gold'}>{v === 'guardian' ? '协同管理' : '陪伴只读'}</Tag> },
                          { title: '操作', width: 90, render: (_, row) => <Popconfirm title="撤销该家人的访问权限？" onConfirm={() => removeRel.mutate(row.relation_id)}><Button danger type="link" size="small">撤销权限</Button></Popconfirm> },
                        ]}
                      />
                    </div>
                  )}
                </section>
              </Col>

              <Col xs={24} xl={10}>
                <Space direction="vertical" size={20} style={{ width: '100%' }}>
                  <section className="panel">
                    <Title level={4}><LinkOutlined /> 接受家人分享链接 / 授权码</Title>
                    <Paragraph type="secondary">如果家人分享了小孩账号的授权链接或 Token，在此粘贴即可绑定并在右上角切换小孩视角。</Paragraph>
                    <Form
                      form={acceptForm}
                      layout="vertical"
                      onFinish={(values) => {
                        let token = String(values.token || '').trim()
                        if (token.includes('token=')) {
                          try {
                            const u = new URL(token)
                            token = u.searchParams.get('token') || token
                          } catch {
                            token = token.split('token=')[1]?.split('&')[0] || token
                          }
                        }
                        acceptShare.mutate({ token, relation_label: values.relation_label })
                      }}
                    >
                      <Form.Item name="token" label="分享链接或授权 Token" rules={[{ required: true, message: '请输入分享链接或授权码' }]}>
                        <Input placeholder="粘贴完整分享链接或 48 位授权码" />
                      </Form.Item>
                      <Form.Item name="relation_label" label="我是孩子的（关系称谓）" initialValue="家人">
                        <Input placeholder="例如：爸爸 / 妈妈 / 爷爷 / 外婆" />
                      </Form.Item>
                      <Button type="primary" htmlType="submit" loading={acceptShare.isPending} block>确认绑定并授权</Button>
                    </Form>
                  </section>

                  <section className="panel table-panel">
                    <Title level={4}>已生成的分享授权链接</Title>
                    <Table<ShareLink>
                      rowKey="id"
                      size="small"
                      pagination={false}
                      dataSource={shares.data || []}
                      columns={[
                        { title: '被分享账号', dataIndex: 'target_display_name', render: (v, r) => <div><strong>{v || r.target_username}</strong><small className="table-subline">{r.permission === 'guardian' ? '协同管理' : '陪伴只读'} · 已用 {r.used_count}/{r.max_uses}</small></div> },
                        { title: '状态', dataIndex: 'active', width: 80, render: (v) => <Tag color={v ? 'green' : 'default'}>{v ? '有效' : '已失效'}</Tag> },
                        {
                          title: '操作',
                          width: 110,
                          render: (_, row) => (
                            <Space size={2}>
                              <Button type="text" size="small" icon={<CopyOutlined />} onClick={() => copyShareUrl(row.token)}>复制</Button>
                              {row.active && (
                                <Popconfirm title="立即作废该分享链接？" onConfirm={() => revokeShare.mutate(row.id)}>
                                  <Button danger type="text" size="small" icon={<DeleteOutlined />} />
                                </Popconfirm>
                              )}
                            </Space>
                          ),
                        },
                      ]}
                    />
                  </section>
                </Space>
              </Col>
            </Row>
          ),
        },
      ]}
    />

    {/* Create / Edit Child Modal */}
    <Modal
      title={childModal.editing ? `编辑子用户：${childModal.editing.display_name}` : '添加小孩 / 关联子用户'}
      open={childModal.open}
      onCancel={() => setChildModal({ open: false })}
      onOk={() => childForm.submit()}
      confirmLoading={saveChild.isPending}
    >
      <Form form={childForm} layout="vertical" onFinish={(v) => saveChild.mutate(normalizeBirthDateSubmit(v))}>
        <Row gutter={12}>
          <Col span={12}>
            <Form.Item name="username" label="子账号用户名" rules={[{ required: !childModal.editing, min: 3 }]}>
              <Input disabled={Boolean(childModal.editing)} placeholder="例如 xiaoming" />
            </Form.Item>
          </Col>
          <Col span={12}>
            <Form.Item name="display_name" label="小孩姓名 / 昵称" rules={[{ required: true }]}>
              <Input placeholder="例如 小明" />
            </Form.Item>
          </Col>
        </Row>
        <Row gutter={12}>
          <Col span={12}>
            <Form.Item name="relation_label" label="您是孩子的">
              <Input placeholder="例如 妈妈 / 爸爸" />
            </Form.Item>
          </Col>
          <Col span={12}>
            <Form.Item name="password" label={childModal.editing ? '重置登录密码（留空不改）' : '独立登录密码（可选，留空由家长代管）'}>
              <Input.Password placeholder="至少 8 位，留空则免密代管" />
            </Form.Item>
          </Col>
        </Row>
        <Row gutter={12}>
          <Col span={8}>
            <Form.Item name="birth_date" label="出生日期">
              <DatePicker
                format="YYYY-MM-DD"
                allowClear
                style={{ width: '100%' }}
                placeholder="YYYY-MM-DD"
                disabledDate={(d) => Boolean(d && d.isAfter(dayjs(), 'day'))}
              />
            </Form.Item>
          </Col>
          <Col span={8}>
            <Form.Item name="age" label={childAgeState.hasBirthDate ? '年龄（自动计算）' : '年龄'}>
              <InputNumber
                min={0}
                max={130}
                style={{ width: '100%' }}
                disabled={childAgeState.hasBirthDate}
                placeholder={childAgeState.hasBirthDate ? '自动计算' : '例如 8'}
              />
            </Form.Item>
          </Col>
          <Col span={8}><Form.Item name="learner_stage" label="阶段"><Select options={stageOptions} /></Form.Item></Col>
        </Row>
        <Form.Item name="grade_or_title" label="当前年级"><Input placeholder="例如：小学二年级" /></Form.Item>
        <Form.Item name="focus_topics" label="主要学习科目偏好"><Select mode="tags" options={topicOptions} /></Form.Item>
        <Form.Item name="learning_goal" label="阶段学习目标"><Input.TextArea rows={2} placeholder="例如：每天英语阅读与数学口算" /></Form.Item>
      </Form>
    </Modal>

    {/* Share Link Modal */}
    <Modal
      title="生成家人授权分享链接"
      open={shareModal}
      onCancel={() => setShareModal(false)}
      onOk={() => shareForm.submit()}
      okText="生成链接"
      confirmLoading={createShare.isPending}
    >
      <Form form={shareForm} layout="vertical" onFinish={(v) => createShare.mutate(v)}>
        <Form.Item name="target_user_id" label="要分享的学习档案账号" rules={[{ required: true }]}>
          <Select options={shareTargetOptions} />
        </Form.Item>
        <Form.Item name="permission" label="授予家人的权限级别" rules={[{ required: true }]}>
          <Select
            options={[
              { value: 'viewer', label: '陪伴只读（家人可切换到该视角查看概览、图谱和学习记录，不可修改）' },
              { value: 'guardian', label: '协同管理（家人可切换视角并代为记录学习、评估掌握度与配置科目）' },
            ]}
          />
        </Form.Item>
        <Row gutter={12}>
          <Col span={8}><Form.Item name="default_relation_label" label="默认称谓"><Input placeholder="如：爷爷/外婆" /></Form.Item></Col>
          <Col span={8}><Form.Item name="max_uses" label="可用次数"><InputNumber min={1} max={100} style={{ width: '100%' }} /></Form.Item></Col>
          <Col span={8}><Form.Item name="expires_in_hours" label="有效期(小时)"><InputNumber min={1} max={720} style={{ width: '100%' }} /></Form.Item></Col>
        </Row>
      </Form>
      {createdShare && (
        <Alert
          type="success"
          showIcon
          style={{ marginTop: 12 }}
          message={`已生成 ${createdShare.target_display_name} 的分享链接`}
          description={
            <Space direction="vertical" style={{ width: '100%' }}>
              <Text copyable>{`${window.location.origin}/family/accept?token=${createdShare.token}`}</Text>
              <Button size="small" type="primary" icon={<CopyOutlined />} onClick={() => copyShareUrl(createdShare.token)}>一键复制分享链接</Button>
            </Space>
          }
        />
      )}
    </Modal>

    {/* Custom Domain Modal */}
    <Modal
      title={domainModal.editing ? '编辑专属科目/领域' : '新建专属科目/领域'}
      open={domainModal.open}
      onCancel={() => setDomainModal({ open: false })}
      onOk={() => domainForm.submit()}
      confirmLoading={saveCustomDomain.isPending}
    >
      <Form form={domainForm} layout="vertical" onFinish={(v) => saveCustomDomain.mutate(v)}>
        <Form.Item name="name" label="科目 / 领域名称" rules={[{ required: true }]}>
          <Input placeholder="例如：三年级英语 / 数学奥数 / 云原生架构" />
        </Form.Item>
        <Form.Item name="description" label="学习内容说明">
          <Input.TextArea rows={2} placeholder="简要描述该科目的学习范围与目标" />
        </Form.Item>
        <Form.Item name="color" label="图谱标识颜色">
          <Input type="color" />
        </Form.Item>
      </Form>
    </Modal>

    {/* Custom Point Modal */}
    <Modal
      title={pointModal.editing ? '编辑知识点' : '新建科目知识点'}
      afterClose={() => pointForm.resetFields()}
      open={pointModal.open}
      onCancel={() => setPointModal({ open: false })}
      onOk={() => pointForm.submit()}
      confirmLoading={saveCustomPoint.isPending}
    >
      <Form form={pointForm} layout="vertical" onFinish={(v) => saveCustomPoint.mutate(v)}>
        <Form.Item name="domain_id" label="所属科目 / 领域" rules={[{ required: true }]}>
          <Select options={domains.data?.map((d) => ({ value: d.id, label: `${d.name}${d.owner_user_id ? ' (专属)' : ' (公共)'}` }))} />
        </Form.Item>
        <Form.Item name="name" label="知识点名称" rules={[{ required: true }]}>
          <Input placeholder="例如：一般过去时 / 分数加减法 / Raft 共识算法" />
        </Form.Item>
        <Form.Item name="summary" label="要点摘要">
          <Input.TextArea rows={2} />
        </Form.Item>
        <Form.Item name="content" label="知识正文（Markdown）"><Input.TextArea rows={5} /></Form.Item>
        <KnowledgeImagesEditor />
        <Row gutter={12}>
          <Col span={10}><Form.Item name="difficulty" label="难度 (1-5)"><InputNumber min={1} max={5} style={{ width: '100%' }} /></Form.Item></Col>
          <Col span={14}><Form.Item name="tags" label="标签（逗号分隔）"><Input placeholder="例如：英语,语法,必考" /></Form.Item></Col>
        </Row>
      </Form>
    </Modal>
  </>
}

export function FamilyAcceptPage() {
  const [params] = useSearchParams()
  const token = params.get('token') || ''
  const navigate = useNavigate()
  const { refreshAuth, switchPerspective } = useAuth()
  const { message } = AntApp.useApp()
  const [relationLabel, setRelationLabel] = useState('')

  const preview = useQuery({
    queryKey: ['share-preview', token],
    queryFn: () => api.previewShareLink(token),
    enabled: Boolean(token),
  })

  useEffect(() => {
    if (preview.data?.default_relation_label && !relationLabel) {
      setRelationLabel(preview.data.default_relation_label)
    }
  }, [preview.data, relationLabel])

  const accept = useMutation({
    mutationFn: () => api.acceptShareLink({ token, relation_label: relationLabel || '家人' }),
    onSuccess: async (linked) => {
      message.success(`已成功绑定 ${linked.user.display_name || linked.user.username} 的学习档案`)
      await refreshAuth()
      await switchPerspective(linked.user.id)
      navigate('/')
    },
    onError: (e) => message.error(errorText(e)),
  })

  if (!token) {
    return <Empty description="缺少分享链接参数" />
  }

  return (
    <div style={{ maxWidth: 540, margin: '40px auto' }}>
      <Card>
        <Title level={3}><ShareAltOutlined /> 接受家庭学习档案授权</Title>
        {preview.isLoading && <Paragraph>正在校验分享链接…</Paragraph>}
        {preview.isError && <Alert type="error" message="分享链接无效或不存在" />}
        {preview.data && (
          <Space direction="vertical" size={16} style={{ width: '100%' }}>
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label="被分享学习者">
                <strong>{preview.data.target_display_name}</strong> (@{preview.data.target_username})
              </Descriptions.Item>
              <Descriptions.Item label="学习阶段">{stageLabel(preview.data.target_stage)}</Descriptions.Item>
              <Descriptions.Item label="授权权限">
                <Tag color={preview.data.permission === 'guardian' ? 'green' : 'gold'}>
                  {preview.data.permission === 'guardian' ? '协同管理（可查看并代记学习记录）' : '陪伴只读（可切换视角查看学习进展）'}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label="有效期至">{dayjs(preview.data.expires_at).format('YYYY-MM-DD HH:mm')}</Descriptions.Item>
              <Descriptions.Item label="链接状态">
                {preview.data.active ? <Tag color="green">有效</Tag> : <Tag color="red">已过期或已撤销</Tag>}
              </Descriptions.Item>
            </Descriptions>
            <div>
              <Text>我的关系称谓：</Text>
              <Input
                style={{ marginTop: 6 }}
                value={relationLabel}
                onChange={(e) => setRelationLabel(e.target.value)}
                placeholder="例如：爸爸 / 妈妈 / 爷爷 / 外婆"
              />
            </div>
            <Flex gap={12}>
              <Button type="primary" disabled={!preview.data.active} loading={accept.isPending} onClick={() => accept.mutate()} block>
                确认接受并切换到该学习视角
              </Button>
              <Button onClick={() => navigate('/profile')}>返回个人中心</Button>
            </Flex>
          </Space>
        )}
      </Card>
    </div>
  )
}
