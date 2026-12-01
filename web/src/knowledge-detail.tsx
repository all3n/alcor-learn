import { useQuery } from '@tanstack/react-query'
import { Alert, Button, Empty, Space, Spin, Tabs, Tag, Typography } from 'antd'
import { api, type Graph } from './api/client'
import { useAuth } from './auth'
import { AIReport } from './ai-report'
import { relationLabels } from './knowledge-map'
import { KnowledgeImages } from './knowledge-visual'
import { KnowledgeExplanation } from './knowledge-study'
import { KnowledgePractice } from './knowledge-practice'
import { Link } from 'react-router-dom'
import type { KnowledgeTab } from './study-plan'

export function KnowledgeDetail({ id, graph, onNavigate, initialTab = 'read' }: { id: number; graph: Graph; onNavigate: (id: number) => void; initialTab?: KnowledgeTab }) {
  const { activeUser, canWrite } = useAuth()
  const detail = useQuery({ queryKey: ['knowledge-point', activeUser?.id, id], queryFn: () => api.point(id) })
  if (detail.isPending) return <Spin />
  if (detail.isError) return <Alert type="error" title="知识点读取失败" action={<Button onClick={() => void detail.refetch()}>重试</Button>} />
  const point = detail.data
  const node = graph.nodes.find(entry => entry.id === id)
  const links = graph.links.filter(link => link.source === id || link.target === id)
  return <div className="knowledge-detail">
    <Space wrap><Tag color="cyan">难度 {point.difficulty}/5</Tag><Tag>{node?.mastery == null ? '尚未评估' : `掌握度 ${node.mastery.toFixed(0)}%`}</Tag>{point.tags.map(tag => <Tag key={tag}>{tag}</Tag>)}</Space>
    <Typography.Title level={3}>{point.name}</Typography.Title>
    {canWrite && <Link to={`/ai?point=${id}&learner=${activeUser?.id}`} className="ai-plan-start">围绕这个知识点制定学习计划</Link>}
    <Tabs defaultActiveKey={initialTab} items={[{ key: 'read', label: '知识与关联', children: <>
    {point.summary && <Typography.Paragraph className="knowledge-summary">{point.summary}</Typography.Paragraph>}
    <AIReport content={point.content || '这个知识点还没有详细正文，可以先浏览关联知识。'} />
    <KnowledgeImages images={point.images} />
    <Typography.Title level={4}>知识连接</Typography.Title>
    {links.length ? <Space orientation="vertical" style={{ width: '100%' }}>{links.map((link, index) => {
      const otherId = link.source === id ? link.target : link.source
      const other = graph.nodes.find(entry => entry.id === otherId)
      const label = link.type === 'contains' ? (link.target === id ? '所属主题' : '子知识点') : link.type === 'prerequisite' ? (link.target === id ? '先学基础' : '后续学习') : relationLabels[link.type]
      return other && <Button key={index} block className="knowledge-link" onClick={() => onNavigate(otherId)}><Tag>{label}</Tag>{other.name} →</Button>
    })}</Space> : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂时没有关联知识" />}
    </> }, { key: 'explain', label: 'AI 理解与图解', children: <KnowledgeExplanation key={`${activeUser?.id}-${id}`} pointId={id} /> }, { key: 'practice', label: '练习与巩固', children: <KnowledgePractice key={`${activeUser?.id}-${id}`} pointId={id} /> }]} />
  </div>
}
