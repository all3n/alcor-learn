import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Button, Card, Checkbox, Empty, Flex, Input, Pagination, Popconfirm, Progress, Select, Space, Spin, Tag, Typography } from 'antd'
import { api, type AIArtifact, type AIKind } from './api/client'
import { useAuth } from './auth'

const kinds: { value: AIKind; label: string }[] = [
  { value: 'personal_report', label: '个人学情诊断报告' },
  { value: 'study_plan', label: '智能学习计划' },
  { value: 'language_coach', label: '语言词汇与语法突破' },
  { value: 'custom_analysis', label: '自定义分析' },
]

export default function AICopilotPage() {
  const { activeUser } = useAuth()
  return <Workspace key={activeUser?.id} />
}

function Workspace() {
  const { activeUser, canWrite } = useAuth()
  const { message } = App.useApp()
  const queryClient = useQueryClient()
  const [model, setModel] = useState<string>()
  const [kind, setKind] = useState<AIKind>('personal_report')
  const [focus, setFocus] = useState('')
  const [days, setDays] = useState<7 | 14 | 30>(7)
  const [filter, setFilter] = useState<AIKind>()
  const [page, setPage] = useState(1)
  const [selected, setSelected] = useState<number>()
  const perspective = activeUser?.id
  const models = useQuery({ queryKey: ['ai-models'], queryFn: api.aiModels })
  const context = useQuery({ queryKey: ['ai-context', perspective], queryFn: api.aiContext })
  const history = useQuery({ queryKey: ['ai-history', perspective, filter, page], queryFn: () => api.aiArtifacts({ kind: filter, page }) })
  useEffect(() => {
    if (!history.data || history.isFetching) return
    const lastPage = Math.max(1, Math.ceil(history.data.total / history.data.page_size))
    if (page > lastPage) setPage(lastPage)
  }, [history.data, history.isFetching, page])
  const detail = useQuery({ queryKey: ['ai-artifact', perspective, selected], queryFn: () => api.aiArtifact(selected!), enabled: selected !== undefined })
  const fail = (error: Error) => { void message.error(error.message) }
  const refresh = () => queryClient.invalidateQueries({ queryKey: ['ai-history', perspective] })
  const generate = useMutation({
    mutationFn: () => api.aiGenerate({ kind, model: model || models.data?.default_model, focus, days }),
    onSuccess: async (artifact) => {
      queryClient.setQueryData(['ai-artifact', perspective, artifact.id], artifact)
      setFilter(artifact.kind)
      setPage(1)
      setSelected(artifact.id)
      await refresh()
      void message.success('已生成并保存')
    },
    onError: fail,
  })
  const update = useMutation({
    mutationFn: ({ artifact, index, done, record }: { artifact: AIArtifact; index: number; done: boolean; record?: boolean }) => api.aiUpdateItem(artifact.id, index, done, record),
    onSuccess: async (artifact, input) => {
      queryClient.setQueryData(['ai-artifact', perspective, artifact.id], artifact)
      const updates = [refresh()]
      if (input.record) {
        updates.push(
          queryClient.invalidateQueries({ queryKey: ['ai-context', perspective] }),
          queryClient.invalidateQueries({ queryKey: ['overview', perspective] }),
          queryClient.invalidateQueries({ queryKey: ['logs', perspective] }),
        )
      }
      await Promise.all(updates)
      void message.success(input.record ? '已完成并记入学习记录' : '任务状态已保存')
    },
    onError: fail,
  })
  const remove = useMutation({
    mutationFn: api.aiDelete,
    onSuccess: async (_, id) => {
      setSelected((current) => current === id ? undefined : current)
      queryClient.removeQueries({ queryKey: ['ai-artifact', perspective, id], exact: true })
      await refresh()
      void message.success('报告已删除')
    },
    onError: fail,
  })
  const snapshot = context.data
  const artifact = detail.data
  const error = models.error || context.error || history.error || detail.error
  return <Space orientation="vertical" size="large" style={{ width: '100%' }}>
    <div className="page-title"><div><Typography.Title level={2}>AI 导师与计划</Typography.Title><Typography.Paragraph>结合当前视角的真实学情，生成诊断、学习计划和专项训练建议。</Typography.Paragraph></div></div>
    {error && <Alert type="error" showIcon title={error.message} action={<Button onClick={() => { void models.refetch(); void context.refetch(); void history.refetch(); if (selected) void detail.refetch() }}>重试</Button>} />}
    {models.data && !models.data.enabled && <Alert type="info" showIcon title="尚未配置 AI 模型" description="请在服务配置中添加 LLM Provider 和可用模型，重启后即可生成。历史报告仍可查看。" />}
    {!canWrite && <Alert type="info" title="当前为陪伴只读视角，可查看报告和计划。" />}
    <Card title={`${activeUser?.display_name || activeUser?.username || '当前用户'} · 学情摘要`} loading={context.isPending}>
      {snapshot && <Space orientation="vertical" style={{ width: '100%' }}>
        <Flex wrap gap="small"><Tag>{snapshot.profile.age == null ? '年龄未设置' : `${snapshot.profile.age} 岁`}</Tag><Tag>{snapshot.profile.learner_stage || '阶段未设置'}</Tag><Tag>{snapshot.profile.grade_or_title || '年级 / 职业未设置'}</Tag></Flex>
        <Typography.Text>目标：{snapshot.profile.learning_goal || '尚未填写'}</Typography.Text>
        <Typography.Text>知识平均掌握度 {snapshot.dashboard.avg_mastery ?? 0} · 到期复习 {snapshot.dashboard.due_reviews ?? 0} 项 · 近 7 天 {snapshot.dashboard.learning?.minutes_7d ?? 0} 分钟 · 连续 {snapshot.dashboard.learning?.streak_days ?? 0} 天</Typography.Text>
        {snapshot.languages.map((language) => <Typography.Text key={language.profile.language_code}>{language.profile.language_name}：{language.profile.current_level || '未定级'} → {language.profile.target_level || '未设目标'}，有效词汇 {language.metrics.effective_vocab_size} / {language.profile.target_vocab_size}，语法 {language.metrics.avg_grammar_score}，待复习单词 {language.metrics.due_vocab_count}</Typography.Text>)}
      </Space>}
    </Card>
    <Card title="生成建议">
      <Space orientation="vertical" style={{ width: '100%' }} size="middle">
        <Flex wrap gap="small">
          <Select aria-label="AI 模型" style={{ minWidth: 240, maxWidth: '100%' }} placeholder="选择 provider/model" value={model || models.data?.default_model || undefined} options={models.data?.models.map((entry) => ({ value: entry.id, label: entry.id }))} onChange={setModel} disabled={generate.isPending || !canWrite} />
          <Select aria-label="报告类型" value={kind} options={kinds} onChange={setKind} style={{ minWidth: 210 }} disabled={generate.isPending || !canWrite} />
          {kind === 'study_plan' && <Select aria-label="计划天数" value={days} options={[7, 14, 30].map((value) => ({ value, label: `${value} 天` }))} onChange={setDays} disabled={generate.isPending || !canWrite} />}
        </Flex>
        <Input.TextArea aria-label="关注重点" placeholder="可选：希望重点解决什么问题，例如英语听力、俄语六格或每天 30 分钟的学习安排" value={focus} onChange={(event) => setFocus(event.target.value)} maxLength={512} showCount rows={3} disabled={!canWrite || generate.isPending} />
        <Typography.Text type="secondary">生成时会把此处学情摘要、近期学习记录及关注重点发送给所选模型服务。AI 建议供学习参考。</Typography.Text>
        <Button type="primary" loading={generate.isPending} disabled={!canWrite || !models.data?.enabled || !context.data} onClick={() => generate.mutate()}>生成并保存</Button>
      </Space>
    </Card>
    <Card title="历史报告与学习计划" extra={<Select aria-label="历史类型筛选" allowClear placeholder="全部类型" value={filter} options={kinds} onChange={(value) => { setFilter(value); setPage(1) }} style={{ width: 220 }} />}>
      {history.isPending ? <Spin /> : history.data?.items.length ? <Space orientation="vertical" style={{ width: '100%' }}>
        {history.data.items.map((entry) => <Flex key={entry.id} wrap gap="small" justify="space-between" align="center">
          <Button type="link" style={{ height: 'auto', whiteSpace: 'normal', textAlign: 'left' }} onClick={() => setSelected(entry.id)}>{entry.title}</Button>
          <Space wrap><Tag>{entry.model_full_name}</Tag><Typography.Text type="secondary">{new Date(entry.created_at).toLocaleString()}</Typography.Text>{canWrite && <Popconfirm title="删除此报告？" onConfirm={() => remove.mutate(entry.id)}><Button danger size="small" loading={remove.isPending}>删除</Button></Popconfirm>}</Space>
        </Flex>)}
        <Pagination current={page} total={history.data.total} pageSize={history.data.page_size} showSizeChanger={false} onChange={setPage} />
      </Space> : <Empty description="暂无历史记录" />}
    </Card>
    {selected !== undefined && <Card title={artifact?.title || '正在读取报告'} loading={detail.isPending}>
      {artifact && <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
        <Space wrap><Tag>{artifact.model_full_name}</Tag><Tag>{kinds.find((entry) => entry.value === artifact.kind)?.label}</Tag></Space>
        <Typography.Paragraph style={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>{artifact.content_markdown}</Typography.Paragraph>
        {artifact.plan_items.length > 0 && <>
          <Progress percent={Math.round(artifact.plan_items.filter((item) => item.done).length / artifact.plan_items.length * 100)} />
          {artifact.plan_items.map((item, index) => <Flex key={index} wrap gap="small" justify="space-between" align="center">
            <Checkbox checked={item.done} disabled={!canWrite || update.isPending} onChange={(event) => update.mutate({ artifact, index, done: event.target.checked })}>第 {item.day} 天 · {item.title} · {item.duration_minutes} 分钟</Checkbox>
            <Button size="small" disabled={!canWrite || Boolean(item.learning_log_id)} loading={update.isPending} onClick={() => update.mutate({ artifact, index, done: true, record: true })}>{item.learning_log_id ? '已记入学习记录' : '完成并记入学习记录'}</Button>
          </Flex>)}
        </>}
      </Space>}
    </Card>}
  </Space>
}
