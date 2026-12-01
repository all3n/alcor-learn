import { Alert, Button, Card, Checkbox, Flex, Input, InputNumber, Progress, Select, Space, Tag, Typography } from 'antd'
import { Link } from 'react-router-dom'
import type { AIArtifact, Graph } from './api/client'
import { actionLabels, groupPlan, taskLink } from './study-plan'

export function AIPlanForm({ goal, onGoal, pointIds, onPoints, dailyMinutes, onMinutes, graph, disabled, loading }: {
  goal: string; onGoal: (value: string) => void; pointIds: number[]; onPoints: (value: number[]) => void
  dailyMinutes: number; onMinutes: (value: number) => void; graph?: Graph; disabled: boolean; loading: boolean
}) {
  const domainNames = new Map(graph?.categories.map(domain => [domain.id, domain.name]))
  return <Space orientation="vertical" className="ai-plan-form">
    <label><Typography.Text strong>这次希望学会什么</Typography.Text><Input.TextArea aria-label="学习目标" value={goal} onChange={event => onGoal(event.target.value)} placeholder="例如：理解分数含义，能独立完成简单分数计算" rows={2} maxLength={512} showCount disabled={disabled} /></label>
    <label><Typography.Text strong>围绕哪些知识点学习</Typography.Text><Select aria-label="计划知识点" mode="multiple" showSearch optionFilterProp="label" value={pointIds} onChange={onPoints} maxCount={12} loading={loading} disabled={disabled || !graph} placeholder="可选，最多 12 个；留空则按目标和学情制定" options={graph?.nodes.map(point => ({ value: point.id, label: `${domainNames.get(point.domain_id) || '知识'} · ${point.name}` }))} /></label>
    <Flex wrap gap="small" align="center"><Typography.Text strong>每天可用时间</Typography.Text><InputNumber aria-label="每日可用分钟" min={5} max={240} precision={0} value={dailyMinutes} onChange={value => { if (value !== null) onMinutes(value) }} disabled={disabled} suffix="分钟" /><Typography.Text type="secondary">每天所有任务合计不超过这个时间</Typography.Text></Flex>
  </Space>
}

export function AIPlanTasks({ artifact, graph, canWrite, pending, onUpdate }: {
  artifact: AIArtifact; graph?: Graph; canWrite: boolean; pending: boolean
  onUpdate: (index: number, done: boolean, record?: boolean) => void
}) {
  const settings = artifact.plan_settings
  const visible = new Map(graph?.nodes.map(point => [point.id, point.name]))
  const groups = groupPlan(artifact.plan_items)
  return <Space orientation="vertical" size="middle" className="ai-plan-tasks">
    {settings && <Alert type="info" title={settings.goal || '根据当前学情制定的学习计划'} description={<Space wrap><Tag>{settings.days} 天</Tag>{settings.daily_minutes > 0 && <Tag>每天最多 {settings.daily_minutes} 分钟</Tag>}{settings.points.map(point => <Tag key={point.id}>{point.name}</Tag>)}</Space>} />}
    <Progress percent={Math.round(artifact.plan_items.filter(item => item.done).length / Math.max(1, artifact.plan_items.length) * 100)} />
    {groups.map(group => <Card key={group.day} size="small" className="ai-plan-day" title={`第 ${group.day} 天`} extra={<Typography.Text type="secondary">{group.minutes}{settings?.daily_minutes ? ` / ${settings.daily_minutes}` : ''} 分钟 · {group.completed}/{group.items.length} 完成</Typography.Text>}>
      <Space orientation="vertical" size="middle" style={{ width: '100%' }}>{group.items.map(({ item, index }) => {
        const link = taskLink(item)
        const accessible = Boolean(item.point_id && visible.has(item.point_id))
        return <div className="ai-plan-task" key={index}>
          <Checkbox checked={item.done} disabled={!canWrite || pending} onChange={event => onUpdate(index, event.target.checked)}>{item.title}</Checkbox>
          <Flex wrap gap="small" align="center" className="ai-plan-task-actions">
            <Tag>{item.duration_minutes} 分钟</Tag>{item.action && <Tag color="cyan">{actionLabels[item.action]}</Tag>}
            {item.point_id && <Typography.Text type="secondary">{visible.get(item.point_id) || (graph ? '知识点已删除或不可访问' : '正在核对知识点')}</Typography.Text>}
            {link && (accessible ? <Link to={link} className="ai-plan-start">开始学习</Link> : <Button size="small" disabled>暂不可开始</Button>)}
            <Button size="small" disabled={!canWrite || Boolean(item.learning_log_id)} loading={pending} onClick={() => onUpdate(index, true, true)}>{item.learning_log_id ? '已记入学习记录' : '完成并记入学习记录'}</Button>
          </Flex>
        </div>
      })}</Space>
    </Card>)}
  </Space>
}
