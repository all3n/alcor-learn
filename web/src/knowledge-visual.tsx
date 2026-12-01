import { useId, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { App, Button, Card, Form, Image, Input, Modal, Space, Typography } from 'antd'
import { api, type Point, type Schema } from './api/client'

export function safeImageURL(value: string) {
  try { const url = new URL(value); return url.protocol === 'https:' && !url.username && !url.password ? url.href : undefined } catch { return undefined }
}

export function KnowledgeImages({ images }: { images: Schema['KnowledgeImage'][] }) {
  return <div className="knowledge-images">{images.map((image, index) => <KnowledgeImage key={`${image.url}-${index}`} image={image} />)}</div>
}
function KnowledgeImage({ image }: { image: Schema['KnowledgeImage'] }) {
  const [loaded, setLoaded] = useState(false)
  const [failed, setFailed] = useState(false)
  const url = safeImageURL(image.url)
  return <figure className="knowledge-image"><Card size="small">
    {loaded && url && !failed ? <Image src={url} alt={image.alt} referrerPolicy="no-referrer" onError={() => setFailed(true)} /> : <div className="knowledge-image-placeholder"><Typography.Text>{failed ? `图片未能加载：${image.alt}` : image.alt}</Typography.Text><Button disabled={!url} onClick={() => { setFailed(false); setLoaded(true) }}>{failed ? '重试加载' : '加载配图（外部资源）'}</Button></div>}
    <figcaption>{image.caption || image.alt}{image.source && <small>来源：{image.source}</small>}</figcaption>
  </Card></figure>
}

export function KnowledgeDiagram({ diagram }: { diagram: NonNullable<Schema['StudyDiagram']> }) {
  const markerId = useId().replaceAll(':', '')
  const [zoom, setZoom] = useState(1)
  const positions = new Map(diagram.nodes.map((node, index) => [node.id, { x: 40 + index % 3 * 300, y: 40 + Math.floor(index / 3) * 160 }]))
  const height = Math.ceil(diagram.nodes.length / 3) * 160 + 40
  return <figure className="knowledge-diagram"><Space wrap><Typography.Text strong>{diagram.title || '知识示意图'}</Typography.Text><Button size="small" aria-label="缩小示意图" disabled={zoom <= .5} onClick={() => setZoom(zoom - .25)}>−</Button><Button size="small" onClick={() => setZoom(1)}>{Math.round(zoom * 100)}%</Button><Button size="small" aria-label="放大示意图" disabled={zoom >= 2} onClick={() => setZoom(zoom + .25)}>＋</Button></Space>
    <div className="knowledge-diagram-scroll" tabIndex={0} role="region" aria-label="可缩放知识示意图"><svg role="img" aria-label={diagram.title || '知识示意图'} viewBox={`0 0 940 ${height}`} style={{ width: `${940 * zoom}px`, maxWidth: 'none', height: `${height * zoom}px` }}>
      <defs><marker id={markerId} markerWidth="8" markerHeight="8" refX="7" refY="3" orient="auto"><path d="M0,0 L0,6 L8,3 z" fill="#90aaa4" /></marker></defs>
      {diagram.edges.map((edge, index) => {
        const start = positions.get(edge.source), end = positions.get(edge.target)
        if (!start || !end) return null
        const downward = end.y !== start.y
        const sourceX = start.x + (downward ? 120 : end.x > start.x ? 240 : 0)
        const targetX = end.x + (downward ? 120 : end.x > start.x ? 0 : 240)
        const sourceY = start.y + (downward ? (end.y > start.y ? 90 : 0) : 45)
        const targetY = end.y + (downward ? (end.y > start.y ? 0 : 90) : 45)
        return <g key={index}><line x1={sourceX} y1={sourceY} x2={targetX} y2={targetY} stroke="#90aaa4" strokeWidth="2" markerEnd={`url(#${markerId})`} /><text x={(sourceX + targetX) / 2} y={(sourceY + targetY) / 2 - 7} textAnchor="middle" fontSize="12" fill="#526c65">{edge.label}</text></g>
      })}
      {diagram.nodes.map(node => { const position = positions.get(node.id)!; const lines = node.label.match(/.{1,16}/gu) || []; return <g key={node.id}><rect x={position.x} y={position.y} width="240" height="90" rx="14" fill="#edf7f2" stroke="#6da38f" /><text x={position.x + 120} y={position.y + 24} textAnchor="middle" fill="#23483c" fontSize="14"><title>{node.label}</title>{lines.slice(0, 3).map((line, index) => <tspan key={index} x={position.x + 120} dy={index ? 20 : 0}>{line}{index === 2 && lines.length > 3 ? '…' : ''}</tspan>)}</text></g> })}
    </svg></div>
    <details><summary>查看文字版示意图</summary><ul>{diagram.nodes.map(node => <li key={node.id}>{node.label}</li>)}</ul><ul>{diagram.edges.map((edge, index) => <li key={index}>{diagram.nodes.find(node => node.id === edge.source)?.label} → {edge.label} → {diagram.nodes.find(node => node.id === edge.target)?.label}</li>)}</ul></details>
  </figure>
}

export function KnowledgeImagesEditor() {
  return <Form.List name="images">{(fields, { add, remove }) => <><Typography.Paragraph type="secondary">可配置最多 6 张 HTTPS 配图。填写替代文字和来源；阅读时由用户点击加载。</Typography.Paragraph>{fields.map(field => <Card size="small" key={field.key} style={{ marginBottom: 8 }} extra={<Button danger size="small" onClick={() => remove(field.name)}>移除图片</Button>}>
    <Form.Item name={[field.name, 'url']} label="HTTPS 图片地址" rules={[{ required: true }, { validator: (_, value) => !value || safeImageURL(value) ? Promise.resolve() : Promise.reject(new Error('请输入 HTTPS 图片地址')) }]}><Input maxLength={2048} /></Form.Item>
    <Form.Item name={[field.name, 'alt']} label="替代文字" rules={[{ required: true, whitespace: true }]}><Input maxLength={512} /></Form.Item>
    <Form.Item name={[field.name, 'caption']} label="图注"><Input maxLength={1024} /></Form.Item><Form.Item name={[field.name, 'source']} label="来源 / 版权说明"><Input maxLength={512} /></Form.Item>
  </Card>)}<Button onClick={() => add({ url: '', alt: '', caption: '', source: '' })} disabled={fields.length >= 6}>添加知识配图</Button></>}</Form.List>
}

export function KnowledgeImageAdmin({ point }: { point: Point }) {
  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [form] = Form.useForm()
  const cache = useQueryClient()
  const { message } = App.useApp()
  const save = async ({ images }: { images: Schema['KnowledgeImage'][] }) => {
    setSaving(true)
    try {
      await api.updatePoint(point.id, { domain_id: point.domain_id, parent_id: point.parent_id, name: point.name, summary: point.summary, content: point.content, difficulty: point.difficulty, tags: point.tags, images })
      await Promise.all(['points-admin', 'knowledge-point'].map(key => cache.invalidateQueries({ queryKey: [key] })))
      setOpen(false)
      void message.success('配图已保存')
    } catch (error) { void message.error(error instanceof Error ? error.message : '保存失败') } finally { setSaving(false) }
  }
  return <><Button size="small" onClick={() => { form.setFieldsValue({ images: point.images }); setOpen(true) }}>配图</Button><Modal title={`${point.name} · 知识配图`} open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={saving}><Form form={form} layout="vertical" onFinish={save}><KnowledgeImagesEditor /></Form></Modal></>
}
