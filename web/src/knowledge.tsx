import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Alert, Breadcrumb, Button, Card, Drawer, Empty, Flex, Segmented, Select, Space, Spin, Tag, Tree, Typography } from 'antd'
import ReactECharts from 'echarts-for-react'
import { api } from './api/client'
import { useAuth } from './auth'
import { ancestorPath, buildForest, mapPositions, relationLabels, visibleMap } from './knowledge-map'
import { KnowledgeDetail } from './knowledge-detail'
import { parseKnowledgeTab, parsePoint, type KnowledgeTab } from './study-plan'

type NavigationNode = { key: string; title: string; children: NavigationNode[] }

export default function KnowledgePage() {
  const { activeUser } = useAuth()
  return <KnowledgeWorkspace key={activeUser?.id} />
}

function KnowledgeWorkspace() {
  const { activeUser } = useAuth()
  const [params, setParams] = useSearchParams()
  const [detailTab, setDetailTab] = useState<KnowledgeTab>('read')
  const [navigationError, setNavigationError] = useState('')
  const [domainId, setDomainId] = useState<number>()
  const [mode, setMode] = useState('层级脑图')
  const [expandedByDomain, setExpandedByDomain] = useState<Record<string, string[]>>({})
  const [selected, setSelected] = useState<string>()
  const [open, setOpen] = useState(false)
  const [viewKey, setViewKey] = useState(0)
  const domains = useQuery({ queryKey: ['domains', activeUser?.id], queryFn: api.domains })
  const graph = useQuery({ queryKey: ['graph', activeUser?.id, domainId], queryFn: () => api.graph(domainId) })
  const forest = useMemo(() => buildForest(graph.data || { nodes: [], links: [], categories: [] }), [graph.data])
  const domainKey = String(domainId || 'all')
  const expanded = new Set(expandedByDomain[domainKey] || [...forest.values()].filter(node => !node.parent).map(node => node.id))
  const visible = visibleMap(forest, expanded, 160, selected)
  const positions = mapPositions(visible.nodes)
  const node = selected ? forest.get(selected) : undefined
  const path = selected ? ancestorPath(forest, selected) : []
  const setExpanded = (keys: string[]) => setExpandedByDomain(previous => ({ ...previous, [domainKey]: keys }))
  const navigate = (id: string) => {
    setDetailTab('read')
    setSelected(id)
    setExpanded([...new Set([...expanded, ...ancestorPath(forest, id).slice(0, -1)])])
    setOpen(Boolean(forest.get(id)?.pointId))
  }
  const requestedPoint = params.get('point')
  const requestedTab = params.get('tab')
  useEffect(() => {
    if (requestedPoint === null || !graph.data) return
    const id = parsePoint(requestedPoint)
    if (id && forest.has(String(id))) {
      navigate(String(id))
      setDetailTab(parseKnowledgeTab(requestedTab))
      setNavigationError('')
    } else {
      setNavigationError('这个知识点不存在或当前学习者无法访问，可以搜索其他知识点。')
      setOpen(false)
    }
    setParams(previous => { const next = new URLSearchParams(previous); next.delete('point'); next.delete('tab'); return next }, { replace: true })
  }, [requestedPoint, requestedTab, graph.data, setParams])
  const visibleIds = new Set(visible.nodes.map(entry => entry.node.id))
  const option = {
    animation: !window.matchMedia('(prefers-reduced-motion: reduce)').matches,
    tooltip: { renderMode: 'richText', formatter: ({ data }: { data: { name?: string } }) => data.name || '' },
    series: [{ type: 'graph', layout: mode === '关系图谱' ? 'force' : 'none', roam: true, draggable: mode === '关系图谱',
      force: { repulsion: 500, edgeLength: [100, 180] },
      data: visible.nodes.map(({ node: entry }) => ({ id: entry.id, name: `${entry.name}${entry.children.length ? `  ${expanded.has(entry.id) ? '−' : '+'}${entry.children.length}` : ''}`, ...positions.get(entry.id), symbol: 'roundRect', symbolSize: [150, 42], itemStyle: { color: entry.id === selected ? '#0f766e' : entry.pointId ? '#f0f8f5' : '#e4eeef', borderColor: entry.color, borderWidth: entry.id === selected ? 3 : 1 }, label: { show: true, color: entry.id === selected ? '#fff' : '#234341', width: 135, overflow: 'truncate' } })),
      links: [...visible.nodes.flatMap(({ node: entry }) => entry.parent && visibleIds.has(entry.parent) ? [{ source: entry.parent, target: entry.id, name: '层级', lineStyle: { color: '#9db9b3' } }] : []), ...(mode === '关系图谱' ? (graph.data?.links || []).filter(link => link.type !== 'contains' && visibleIds.has(String(link.source)) && visibleIds.has(String(link.target))).map(link => ({ source: String(link.source), target: String(link.target), name: relationLabels[link.type], symbol: ['none', link.type === 'prerequisite' ? 'arrow' : 'none'], lineStyle: { type: link.type === 'related' ? 'dashed' : 'solid', color: link.type === 'extends' ? '#b28bca' : '#dcaa65', curveness: .15 } })) : [])],
      emphasis: { focus: 'adjacency' },
    }],
  }
  const treeNodes = (ids: string[], seen = new Set<string>()): NavigationNode[] => ids.filter(id => !seen.has(id)).map(id => {
    const entry = forest.get(id)!
    const next = new Set([...seen, id])
    return { key: id, title: entry.name, children: treeNodes(entry.children, next) }
  })
  return <>
    {navigationError && <Alert type="warning" title={navigationError} closable onClose={() => setNavigationError('')} />}
    <div className="page-title"><div><Typography.Title level={2}>知识学习工作台</Typography.Title><Typography.Paragraph>从全局找到方向，逐层理解，再用练习巩固。</Typography.Paragraph></div><Select aria-label="选择知识领域" allowClear placeholder="全部领域" value={domainId} onChange={value => { setDomainId(value); setSelected(undefined); setOpen(false) }} options={domains.data?.map(domain => ({ value: domain.id, label: domain.name }))} style={{ minWidth: 180 }} /></div>
    <Card className="knowledge-toolbar"><Flex wrap gap="small" justify="space-between"><Segmented value={mode} onChange={setMode} options={['层级脑图', '关系图谱', '目录']} /><Select showSearch aria-label="搜索并定位知识点" placeholder="搜索知识点，自动展开路径" value={undefined} optionFilterProp="label" style={{ minWidth: 220 }} options={[...forest.values()].filter(entry => entry.pointId).map(entry => ({ value: entry.id, label: entry.name }))} onChange={navigate} /></Flex>
      <Flex wrap gap="small" align="center" className="knowledge-actions"><Button disabled={!node?.children.length} onClick={() => node && setExpanded(expanded.has(node.id) ? [...expanded].filter(id => id !== node.id) : [...expanded, node.id])}>{node && expanded.has(node.id) ? '收起子树' : '展开下一级'}</Button><Button disabled={!node?.parent} onClick={() => node?.parent && navigate(node.parent)}>返回上层</Button><Button onClick={() => { setExpanded([...forest.values()].filter(entry => !entry.parent).map(entry => entry.id)); setSelected(undefined); setViewKey(previous => previous + 1) }}>重置视图</Button><Typography.Text type="secondary">点节点阅读 · 选中后展开 · 拖动缩放</Typography.Text></Flex>
      <Breadcrumb items={[{ title: <Button type="link" onClick={() => { setSelected(undefined); setOpen(false) }}>知识全景</Button> }, ...path.map(id => ({ title: <Button type="link" onClick={() => navigate(id)}>{forest.get(id)?.name}</Button> }))]} />
    </Card>
    {graph.isError ? <Alert type="error" title="图谱读取失败" action={<Button onClick={() => void graph.refetch()}>重试</Button>} /> : graph.isPending ? <div className="knowledge-loading"><Spin description="正在整理知识脉络" /></div> : !forest.size ? <Empty description="当前领域还没有知识点，可以在知识管理中添加" /> : <Card className="knowledge-canvas">
      {visible.truncated && <Alert type="info" title="当前只展示前 160 个节点，请选择领域或收起部分分支后继续探索。" />}
      {mode === '目录' ? <Tree blockNode showLine expandedKeys={[...expanded]} selectedKeys={selected ? [selected] : []} onExpand={keys => setExpanded(keys.map(String))} onSelect={keys => keys[0] && navigate(String(keys[0]))} treeData={treeNodes([...forest.values()].filter(entry => !entry.parent).map(entry => entry.id))} /> : <ReactECharts key={`${domainKey}-${viewKey}-${mode}`} option={option} className="knowledge-chart" onEvents={{ click: (event: { dataType: string; data: { id?: string } }) => { if (event.dataType === 'node' && event.data.id) navigate(event.data.id) } }} />}
      <Space wrap className="knowledge-legend"><Tag color="cyan">层级连接</Tag><Tag color="gold">前置知识</Tag><Tag>虚线：相关</Tag><Tag color="purple">延伸学习</Tag><Typography.Text type="secondary">已展示 {visible.nodes.length} 个节点</Typography.Text></Space>
    </Card>}
    <Drawer title="知识点阅读" size="large" open={open} onClose={() => setOpen(false)} className="knowledge-drawer" extra={node?.children.length ? <Button onClick={() => { setExpanded([...expanded, node.id]); setOpen(false) }}>展开子知识点</Button> : undefined}>
      {node?.pointId && graph.data && <KnowledgeDetail key={`${node.id}-${detailTab}`} id={node.pointId} graph={graph.data} initialTab={detailTab} onNavigate={id => navigate(String(id))} />}
    </Drawer>
  </>
}
