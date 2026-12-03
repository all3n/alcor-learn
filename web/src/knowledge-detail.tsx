import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App as AntApp, Button, Card, Empty, Flex, Popconfirm, Select, Space, Spin, Tabs, Tag, Typography } from 'antd'
import { DeleteOutlined, NodeIndexOutlined, PlusOutlined } from '@ant-design/icons'
import { api, ApiError, type Graph } from './api/client'
import { useAuth } from './auth'
import { AIReport } from './ai-report'
import { relationLabels } from './knowledge-map'
import { KnowledgeImages } from './knowledge-visual'
import { KnowledgeExplanation } from './knowledge-study'
import { KnowledgePractice } from './knowledge-practice'
import { Link } from 'react-router-dom'
import type { KnowledgeTab } from './study-plan'

type RelationDirection = 'prereq_before' | 'prereq_after' | 'related' | 'extends'

export function KnowledgeDetail({
  id,
  graph,
  onNavigate,
  onExpandRelations,
  initialTab = 'read',
}: {
  id: number
  graph: Graph
  onNavigate: (id: number) => void
  onExpandRelations?: (pointId: number, hops: 1 | 2, focus?: boolean) => void
  initialTab?: KnowledgeTab
}) {
  const { user, activeUser, canWrite } = useAuth()
  const { message } = AntApp.useApp()
  const queryClient = useQueryClient()
  const [addOpen, setAddOpen] = useState(false)
  const [direction, setDirection] = useState<RelationDirection>('related')
  const [targetId, setTargetId] = useState<number>()

  const detail = useQuery({ queryKey: ['knowledge-point', activeUser?.id, id], queryFn: () => api.point(id) })

  const createRelMutation = useMutation({
    mutationFn: () => {
      if (!targetId) throw new Error('请选择目标知识点')
      let source_id = id
      let target_id = targetId
      let type: 'prerequisite' | 'related' | 'extends' = 'related'
      if (direction === 'prereq_before') {
        source_id = targetId
        target_id = id
        type = 'prerequisite'
      } else if (direction === 'prereq_after') {
        type = 'prerequisite'
      } else if (direction === 'extends') {
        type = 'extends'
      }
      return api.createUserRelation({ source_id, target_id, type })
    },
    onSuccess: () => {
      setTargetId(undefined)
      setAddOpen(false)
      void queryClient.invalidateQueries({ queryKey: ['graph'] })
      void queryClient.invalidateQueries({ queryKey: ['relations'] })
      message.success('知识关联已建立')
    },
    onError: (err) => {
      message.error(err instanceof ApiError ? err.message : '添加关联失败')
    },
  })

  const deleteRelMutation = useMutation({
    mutationFn: (relId: number) => api.deleteUserRelation(relId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['graph'] })
      void queryClient.invalidateQueries({ queryKey: ['relations'] })
      message.success('已移除该知识关联')
    },
    onError: (err) => {
      message.error(err instanceof ApiError ? err.message : '删除关联失败')
    },
  })

  const targetOptions = useMemo(() => {
    const categoryName = new Map(graph.categories.map(c => [c.id, c.name]))
    return graph.nodes
      .filter(n => n.id !== id)
      .map(n => ({
        value: n.id,
        label: `${categoryName.get(n.domain_id) || '领域'} · ${n.name}`,
      }))
  }, [graph.nodes, graph.categories, id])

  if (detail.isPending) return <Spin />
  if (detail.isError) return <Alert type="error" title="知识点读取失败" action={<Button onClick={() => void detail.refetch()}>重试</Button>} />
  const point = detail.data
  const node = graph.nodes.find(entry => entry.id === id)
  const links = graph.links.filter(link => link.source === id || link.target === id)
  const hasNonContainsLinks = links.some(link => link.type !== 'contains')

  return <div className="knowledge-detail">
    <Space wrap><Tag color="cyan">难度 {point.difficulty}/5</Tag><Tag>{node?.mastery == null ? '尚未评估' : `掌握度 ${node.mastery.toFixed(0)}%`}</Tag>{point.tags.map(tag => <Tag key={tag}>{tag}</Tag>)}</Space>
    <Typography.Title level={3}>{point.name}</Typography.Title>
    {canWrite && <Link to={`/ai?point=${id}&learner=${activeUser?.id}`} className="ai-plan-start">围绕这个知识点制定学习计划</Link>}
    <Tabs defaultActiveKey={initialTab} items={[{ key: 'read', label: '知识与关联', children: <>
      {point.summary && <Typography.Paragraph className="knowledge-summary">{point.summary}</Typography.Paragraph>}
      <AIReport content={point.content || '这个知识点还没有详细正文，可以先浏览关联知识。'} />
      <KnowledgeImages images={point.images} />
      <Flex wrap justify="space-between" align="center" gap={8} style={{ marginTop: 18, marginBottom: 10 }}>
        <Typography.Title level={4} style={{ margin: 0 }}>知识连接</Typography.Title>
        <Space wrap size={6}>
          {hasNonContainsLinks && onExpandRelations && (
            <>
              <Button size="small" icon={<NodeIndexOutlined />} onClick={() => onExpandRelations(id, 1, false)}>
                画布展开关联
              </Button>
              <Button size="small" onClick={() => onExpandRelations(id, 1, true)}>
                仅看关联子图
              </Button>
            </>
          )}
          {canWrite && (
            <Button size="small" type="primary" ghost icon={<PlusOutlined />} onClick={() => setAddOpen(v => !v)}>
              {addOpen ? '收起添加' : '添加关联'}
            </Button>
          )}
        </Space>
      </Flex>

      {canWrite && addOpen && (
        <Card size="small" style={{ marginBottom: 12, background: '#f8fbfa' }}>
          <Flex vertical gap={8}>
            <Select
              value={direction}
              onChange={(v) => setDirection(v)}
              options={[
                { value: 'prereq_before', label: '先学基础（所选知识点 → 当前）' },
                { value: 'prereq_after', label: '后续学习（当前 → 所选知识点）' },
                { value: 'related', label: '相关知识（双向关联）' },
                { value: 'extends', label: '延伸学习（当前 → 所选知识点）' },
              ]}
            />
            <Flex gap={8}>
              <Select
                showSearch
                style={{ flex: 1 }}
                placeholder="搜索选择要关联的知识点"
                optionFilterProp="label"
                value={targetId}
                onChange={setTargetId}
                options={targetOptions}
              />
              <Button
                type="primary"
                disabled={!targetId}
                loading={createRelMutation.isPending}
                onClick={() => createRelMutation.mutate()}
              >
                建立关联
              </Button>
            </Flex>
            <Typography.Text type="secondary" style={{ fontSize: 12 }}>
              说明：可在个人专属知识点之间，或个人知识点与公共知识点之间建立关联。
            </Typography.Text>
          </Flex>
        </Card>
      )}

      {links.length ? <Space orientation="vertical" style={{ width: '100%' }}>{links.map((link, index) => {
        const otherId = link.source === id ? link.target : link.source
        const other = graph.nodes.find(entry => entry.id === otherId)
        const label = link.type === 'contains' ? (link.target === id ? '所属主题' : '子知识点') : link.type === 'prerequisite' ? (link.target === id ? '先学基础' : '后续学习') : relationLabels[link.type]
        const canRemove = canWrite && link.type !== 'contains' && Boolean(link.id) && (Boolean(link.editable) || user?.role === 'admin')
        return other && (
          <Flex key={`${link.type}-${otherId}-${index}`} gap={6} align="center">
            <Button block className="knowledge-link" onClick={() => onNavigate(otherId)}><Tag>{label}</Tag>{other.name} →</Button>
            {canRemove && link.id && (
              <Popconfirm title="移除这条知识关联？" onConfirm={() => deleteRelMutation.mutate(link.id!)}>
                <Button size="small" danger type="text" aria-label={`移除关联 ${other.name}`} icon={<DeleteOutlined />} />
              </Popconfirm>
            )}
          </Flex>
        )
      })}</Space> : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂时没有关联知识" />}
    </> }, { key: 'explain', label: 'AI 理解与图解', children: <KnowledgeExplanation key={`${activeUser?.id}-${id}`} pointId={id} /> }, { key: 'practice', label: '练习与巩固', children: <KnowledgePractice key={`${activeUser?.id}-${id}`} pointId={id} /> }]} />
  </div>
}
