import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Alert, Breadcrumb, Button, Card, Drawer, Empty, Flex, Segmented, Select, Space, Spin, Switch, Tag, Tree, Typography } from 'antd'
import ReactECharts from 'echarts-for-react'
import { api } from './api/client'
import { useAuth } from './auth'
import {
  ancestorPath,
  buildForest,
  buildRelationSubgraph,
  collectRelatedNeighborhood,
  countRelatedStats,
  mapPositions,
  mapRadialPositions,
  NON_CONTAINS_RELATIONS,
  relationLabels,
  visibleMap,
  type RelationKind,
} from './knowledge-map'
import { KnowledgeDetail } from './knowledge-detail'
import { parseKnowledgeTab, parsePoint, type KnowledgeTab } from './study-plan'
import { parsePositiveInt } from './dashboard-navigation'

type NavigationNode = { key: string; title: string; children: NavigationNode[] }

const ALL_REL_TYPES: RelationKind[] = ['contains', ...NON_CONTAINS_RELATIONS]

export default function KnowledgePage() {
  const { activeUser } = useAuth()
  return <KnowledgeWorkspace key={activeUser?.id} />
}

function KnowledgeWorkspace() {
  const { activeUser } = useAuth()
  const [params, setParams] = useSearchParams()
  const requestedDomain = parsePositiveInt(params.get('domain'))
  const [detailTab, setDetailTab] = useState<KnowledgeTab>('read')
  const [navigationError, setNavigationError] = useState('')
  const [domainId, setDomainId] = useState<number | undefined>(requestedDomain)
  const [mode, setMode] = useState('层级脑图')
  const [expandedByDomain, setExpandedByDomain] = useState<Record<string, string[]>>({})
  const [pinnedByDomain, setPinnedByDomain] = useState<Record<string, string[]>>({})
  const [activeRelTypes, setActiveRelTypes] = useState<RelationKind[]>(ALL_REL_TYPES)
  const [focusSubgraph, setFocusSubgraph] = useState(false)
  const [focusHops, setFocusHops] = useState<1 | 2>(1)
  const [selected, setSelected] = useState<string>()
  const [open, setOpen] = useState(false)
  const [viewKey, setViewKey] = useState(0)
  const domains = useQuery({ queryKey: ['domains', activeUser?.id], queryFn: api.domains })
  const graph = useQuery({ queryKey: ['graph', activeUser?.id, domainId], queryFn: () => api.graph(domainId) })
  const forest = useMemo(() => buildForest(graph.data || { nodes: [], links: [], categories: [] }), [graph.data])
  const domainKey = String(domainId || 'all')
  const expanded = useMemo(
    () => new Set(expandedByDomain[domainKey] || [...forest.values()].filter(node => !node.parent).map(node => node.id)),
    [expandedByDomain, domainKey, forest],
  )
  const pinned = useMemo(
    () => new Set(pinnedByDomain[domainKey] || []),
    [pinnedByDomain, domainKey],
  )
  const activeNonContains = useMemo(
    () => activeRelTypes.filter((t): t is Exclude<RelationKind, 'contains'> => t !== 'contains'),
    [activeRelTypes],
  )
  const node = selected ? forest.get(selected) : undefined

  const subgraph = useMemo(() => {
    if (!focusSubgraph || !node?.pointId || !graph.data) return null
    return buildRelationSubgraph(graph.data, forest, node.pointId, {
      hops: focusHops,
      types: activeNonContains,
      includeContains: activeRelTypes.includes('contains'),
    })
  }, [focusSubgraph, focusHops, node?.pointId, graph.data, forest, activeNonContains, activeRelTypes])

  const visible = useMemo(
    () => visibleMap(forest, expanded, 160, selected, pinned),
    [forest, expanded, selected, pinned],
  )
  const treePositions = useMemo(() => mapPositions(visible.nodes), [visible.nodes])
  const radialPositions = useMemo(() => (subgraph ? mapRadialPositions(subgraph.nodes) : new Map()), [subgraph])

  const path = selected ? ancestorPath(forest, selected) : []
  const setExpanded = (keys: string[]) => setExpandedByDomain(previous => ({ ...previous, [domainKey]: keys }))
  const addPinned = (ids: string[]) => setPinnedByDomain(previous => ({
    ...previous,
    [domainKey]: [...new Set([...(previous[domainKey] || []), ...ids])],
  }))

  const navigate = (id: string) => {
    setDetailTab('read')
    setSelected(id)
    setExpanded([...new Set([...expanded, ...ancestorPath(forest, id).slice(0, -1)])])
    setOpen(Boolean(forest.get(id)?.pointId))
  }

  const expandRelations = (pointId: number, hops: 1 | 2, enableFocus?: boolean) => {
    if (!graph.data) return
    const relTypes = activeNonContains.length ? activeNonContains : NON_CONTAINS_RELATIONS
    const { nodeIds } = collectRelatedNeighborhood(graph.data, pointId, { hops, types: relTypes })
    const expandedWithAncestors = new Set(expanded)
    for (const nid of nodeIds) {
      for (const anc of ancestorPath(forest, nid).slice(0, -1)) {
        expandedWithAncestors.add(anc)
      }
    }
    setExpanded([...expandedWithAncestors])
    addPinned([...nodeIds])
    setSelected(String(pointId))
    setFocusHops(hops)
    if (enableFocus !== undefined) {
      setFocusSubgraph(enableFocus)
    }
    if (mode === '目录') {
      setMode('关系图谱')
    }
    setViewKey(prev => prev + 1)
  }

  const requestedPoint = params.get('point')
  const requestedTab = params.get('tab')
  useEffect(() => {
    if (requestedDomain !== undefined) {
      setDomainId(requestedDomain)
    }
  }, [requestedDomain])
  useEffect(() => {
    if (domainId === undefined || !domains.data) return
    if (!domains.data.some(d => d.id === domainId)) {
      setNavigationError('该知识领域不存在或当前学习者无法访问，已展示全部领域。')
      setDomainId(undefined)
      setParams(previous => { const next = new URLSearchParams(previous); next.delete('domain'); return next }, { replace: true })
    }
  }, [domainId, domains.data, setParams])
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

  const renderedNodes = subgraph ? subgraph.nodes.map(e => ({ node: e.node })) : visible.nodes
  const visibleIds = useMemo(() => new Set(renderedNodes.map(entry => entry.node.id)), [renderedNodes])

  const selectedRelStats = useMemo(() => {
    if (!node?.pointId || !graph.data) return { total: 0, hidden: 0 }
    return countRelatedStats(graph.data, node.pointId, visibleIds, activeNonContains)
  }, [node?.pointId, graph.data, visibleIds, activeNonContains])

  const allNodeRelCounts = useMemo(() => {
    const counts = new Map<string, number>()
    if (!graph.data) return counts
    const allow = new Set<string>(activeNonContains)
    for (const link of graph.data.links) {
      if (link.type === 'contains' || !allow.has(link.type)) continue
      counts.set(String(link.source), (counts.get(String(link.source)) || 0) + 1)
      counts.set(String(link.target), (counts.get(String(link.target)) || 0) + 1)
    }
    return counts
  }, [graph.data, activeNonContains])

  const activeTypesSet = useMemo(() => new Set<string>(activeRelTypes), [activeRelTypes])

  const containsLinks = useMemo(() => {
    if (!activeTypesSet.has('contains')) return []
    if (subgraph) {
      return subgraph.links
        .filter(l => l.type === 'contains')
        .map(l => ({ source: String(l.source), target: String(l.target), name: '层级', lineStyle: { color: '#9db9b3' } }))
    }
    return visible.nodes.flatMap(({ node: entry }) =>
      entry.parent && visibleIds.has(entry.parent)
        ? [{ source: entry.parent, target: entry.id, name: '层级', lineStyle: { color: '#9db9b3' } }]
        : [],
    )
  }, [activeTypesSet, subgraph, visible.nodes, visibleIds])

  const relationLinks = useMemo(() => {
    const srcLinks = subgraph ? subgraph.links : (graph.data?.links || [])
    return srcLinks
      .filter(link => link.type !== 'contains' && activeTypesSet.has(link.type) && visibleIds.has(String(link.source)) && visibleIds.has(String(link.target)))
      .map(link => ({
        source: String(link.source),
        target: String(link.target),
        name: relationLabels[link.type],
        symbol: ['none', link.type === 'related' ? 'none' : 'arrow'],
        lineStyle: {
          type: link.type === 'related' ? 'dashed' : 'solid',
          color: link.type === 'extends' ? '#b28bca' : link.type === 'related' ? '#0ea5e9' : '#dcaa65',
          width: 2,
          curveness: mode === '层级脑图' && !subgraph ? 0.24 : 0.15,
        },
      }))
  }, [subgraph, graph.data?.links, activeTypesSet, visibleIds, mode])

  const option = {
    animation: !window.matchMedia('(prefers-reduced-motion: reduce)').matches,
    tooltip: { renderMode: 'richText', formatter: ({ data }: { data: { name?: string } }) => data.name || '' },
    series: [{
      type: 'graph',
      layout: mode === '关系图谱' ? 'force' : 'none',
      roam: true,
      draggable: mode === '关系图谱',
      force: { repulsion: 520, edgeLength: [110, 200] },
      data: renderedNodes.map(({ node: entry }) => {
        const pos = subgraph ? radialPositions.get(entry.id) : treePositions.get(entry.id)
        const relCount = allNodeRelCounts.get(entry.id) || 0
        const childBadge = !subgraph && entry.children.length ? `  ${expanded.has(entry.id) ? '−' : '+'}${entry.children.length}` : ''
        const relBadge = relCount > 0 ? ` · 🔗${relCount}` : ''
        return {
          id: entry.id,
          name: `${entry.name}${childBadge}${relBadge}`,
          ...pos,
          symbol: 'roundRect',
          symbolSize: [164, 44],
          itemStyle: {
            color: entry.id === selected ? '#0f766e' : pinned.has(entry.id) ? '#fffbeb' : entry.pointId ? '#f0f8f5' : '#e4eeef',
            borderColor: entry.id === selected ? '#0f766e' : entry.color,
            borderWidth: entry.id === selected ? 3 : 1,
          },
          label: { show: true, color: entry.id === selected ? '#fff' : '#234341', width: 148, overflow: 'truncate' },
        }
      }),
      links: [...containsLinks, ...relationLinks],
      emphasis: { focus: 'adjacency' },
    }],
  }

  const toggleRelType = (kind: RelationKind, checked: boolean) => {
    setActiveRelTypes((prev) => {
      if (checked) return [...new Set([...prev, kind])]
      return prev.filter(k => k !== kind)
    })
  }

  const treeNodes = (ids: string[], seen = new Set<string>()): NavigationNode[] => ids.filter(id => !seen.has(id)).map(id => {
    const entry = forest.get(id)!
    const next = new Set([...seen, id])
    return { key: id, title: entry.name, children: treeNodes(entry.children, next) }
  })

  return <>
    {navigationError && <Alert type="warning" title={navigationError} closable onClose={() => setNavigationError('')} />}
    <div className="page-title">
      <div>
        <Typography.Title level={2}>知识学习工作台</Typography.Title>
        <Typography.Paragraph>从全局找到方向，按层级或跨分支关联逐层展开，再用练习巩固。</Typography.Paragraph>
      </div>
      <Select
        aria-label="选择知识领域"
        allowClear
        placeholder="全部领域"
        value={domainId}
        onChange={value => {
          setDomainId(value)
          setSelected(undefined)
          setFocusSubgraph(false)
          setOpen(false)
          setParams(previous => {
            const next = new URLSearchParams(previous)
            if (value) next.set('domain', String(value))
            else next.delete('domain')
            return next
          }, { replace: true })
        }}
        options={domains.data?.map(domain => ({ value: domain.id, label: domain.name }))}
        style={{ minWidth: 180 }}
      />
    </div>
    <Card className="knowledge-toolbar">
      <Flex wrap gap="small" justify="space-between">
        <Segmented value={mode} onChange={setMode} options={['层级脑图', '关系图谱', '目录']} />
        <Select
          showSearch
          aria-label="搜索并定位知识点"
          placeholder="搜索知识点，自动展开路径"
          value={undefined}
          optionFilterProp="label"
          style={{ minWidth: 220 }}
          options={[...forest.values()].filter(entry => entry.pointId).map(entry => ({ value: entry.id, label: entry.name }))}
          onChange={navigate}
        />
      </Flex>
      <Flex wrap gap="small" align="center" className="knowledge-actions">
        <Button
          disabled={!node?.children.length || focusSubgraph}
          onClick={() => node && setExpanded(expanded.has(node.id) ? [...expanded].filter(id => id !== node.id) : [...expanded, node.id])}
        >
          {node && expanded.has(node.id) ? '收起子树' : '展开下一级'}
        </Button>
        <Button
          disabled={!node?.pointId}
          type={pinned.has(selected || '') ? 'primary' : 'default'}
          ghost={pinned.has(selected || '')}
          onClick={() => node?.pointId && expandRelations(node.pointId, 1)}
        >
          展开 1 跳关联{selectedRelStats.hidden > 0 ? ` (+${selectedRelStats.hidden})` : selectedRelStats.total > 0 ? ` (${selectedRelStats.total})` : ''}
        </Button>
        <Button
          disabled={!node?.pointId}
          onClick={() => node?.pointId && expandRelations(node.pointId, 2)}
        >
          展开 2 跳关联
        </Button>
        <Space size={6}>
          <Typography.Text type="secondary">仅看关联子图</Typography.Text>
          <Switch
            size="small"
            disabled={!node?.pointId}
            checked={focusSubgraph}
            onChange={(checked) => {
              if (checked && node?.pointId) {
                expandRelations(node.pointId, focusHops, true)
              } else {
                setFocusSubgraph(false)
                setViewKey(prev => prev + 1)
              }
            }}
          />
        </Space>
        <Button disabled={!node?.parent || focusSubgraph} onClick={() => node?.parent && navigate(node.parent)}>返回上层</Button>
        <Button
          onClick={() => {
            setExpanded([...forest.values()].filter(entry => !entry.parent).map(entry => entry.id))
            setPinnedByDomain(prev => ({ ...prev, [domainKey]: [] }))
            setFocusSubgraph(false)
            setSelected(undefined)
            setViewKey(previous => previous + 1)
          }}
        >
          重置视图
        </Button>
        <Typography.Text type="secondary">单击节点阅读 · 双击展开关联 · 拖动缩放</Typography.Text>
      </Flex>
      <Breadcrumb items={[{ title: <Button type="link" onClick={() => { setSelected(undefined); setFocusSubgraph(false); setOpen(false) }}>知识全景</Button> }, ...path.map(id => ({ title: <Button type="link" onClick={() => navigate(id)}>{forest.get(id)?.name}</Button> }))]} />
    </Card>
    {graph.isError ? <Alert type="error" title="图谱读取失败" action={<Button onClick={() => void graph.refetch()}>重试</Button>} /> : graph.isPending ? <div className="knowledge-loading"><Spin description="正在整理知识脉络" /></div> : !forest.size ? <Empty description="当前领域还没有知识点，可以在知识管理中添加" /> : <Card className="knowledge-canvas">
      {!subgraph && visible.truncated && <Alert type="info" title="当前只展示前 160 个节点，展开的关联节点已优先保留；可开启「仅看关联子图」或选择单一领域。" />}
      {mode === '目录' && !subgraph ? (
        <Tree
          blockNode
          showLine
          expandedKeys={[...expanded]}
          selectedKeys={selected ? [selected] : []}
          onExpand={keys => setExpanded(keys.map(String))}
          onSelect={keys => keys[0] && navigate(String(keys[0]))}
          treeData={treeNodes([...forest.values()].filter(entry => !entry.parent).map(entry => entry.id))}
        />
      ) : (
        <ReactECharts
          key={`${domainKey}-${viewKey}-${mode}-${focusSubgraph ? `sub-${selected}-${focusHops}` : 'full'}`}
          option={option}
          className="knowledge-chart"
          onEvents={{
            click: (event: { dataType: string; data: { id?: string } }) => {
              if (event.dataType === 'node' && event.data.id) navigate(event.data.id)
            },
            dblclick: (event: { dataType: string; data: { id?: string } }) => {
              if (event.dataType === 'node' && event.data.id) {
                const pt = forest.get(event.data.id)?.pointId
                if (pt) {
                  expandRelations(pt, 1)
                  setOpen(false)
                }
              }
            },
          }}
        />
      )}
      <Space wrap className="knowledge-legend">
        <Typography.Text type="secondary">显示关系：</Typography.Text>
        <Tag.CheckableTag checked={activeTypesSet.has('contains')} onChange={c => toggleRelType('contains', c)}>
          层级连接
        </Tag.CheckableTag>
        <Tag.CheckableTag checked={activeTypesSet.has('prerequisite')} onChange={c => toggleRelType('prerequisite', c)}>
          <span style={{ color: activeTypesSet.has('prerequisite') ? '#fff' : '#b45309' }}>前置知识 →</span>
        </Tag.CheckableTag>
        <Tag.CheckableTag checked={activeTypesSet.has('related')} onChange={c => toggleRelType('related', c)}>
          <span style={{ color: activeTypesSet.has('related') ? '#fff' : '#0284c7' }}>虚线：相关</span>
        </Tag.CheckableTag>
        <Tag.CheckableTag checked={activeTypesSet.has('extends')} onChange={c => toggleRelType('extends', c)}>
          <span style={{ color: activeTypesSet.has('extends') ? '#fff' : '#7e22ce' }}>延伸学习 →</span>
        </Tag.CheckableTag>
        <Typography.Text type="secondary">已展示 {renderedNodes.length} 个节点 · {relationLinks.length} 条关联边</Typography.Text>
      </Space>
    </Card>}
    <Drawer
      title="知识点阅读"
      size="large"
      open={open}
      onClose={() => setOpen(false)}
      className="knowledge-drawer"
      extra={
        <Space>
          {node?.pointId && (
            <Button onClick={() => { expandRelations(node.pointId!, 1, true); setOpen(false) }}>
              聚焦关联子图
            </Button>
          )}
          {node?.children.length ? (
            <Button onClick={() => { setExpanded([...expanded, node.id]); setOpen(false) }}>
              展开子知识点
            </Button>
          ) : null}
        </Space>
      }
    >
      {node?.pointId && graph.data && (
        <KnowledgeDetail
          key={`${node.id}-${detailTab}`}
          id={node.pointId}
          graph={graph.data}
          initialTab={detailTab}
          onNavigate={id => navigate(String(id))}
          onExpandRelations={(pointId, hops, focus) => {
            expandRelations(pointId, hops, focus)
            setOpen(false)
          }}
        />
      )}
    </Drawer>
  </>
}
