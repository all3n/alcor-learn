import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  App as AntApp, Button, Form, Input, InputNumber, Modal, Pagination, Popconfirm, Select,
  Space, Switch, Table, Tag, Tooltip, Typography,
} from 'antd'
import {
  CloudDownloadOutlined, DeleteOutlined, ExportOutlined, HistoryOutlined, PlusOutlined,
  ReloadOutlined, RollbackOutlined, SyncOutlined,
} from '@ant-design/icons'
import dayjs from 'dayjs'
import {
  api, ApiError, type ContentChannel, type ContentItem, type PluginInstallation,
} from './api/client'
import { useAuth } from './auth'

const { Title, Paragraph, Text } = Typography

function PageTitle({ title, description, action }: { title: string; description: string; action?: React.ReactNode }) {
  return <div className="page-title"><div><Title level={2}>{title}</Title><Paragraph>{description}</Paragraph></div>{action}</div>
}

function errorText(error: unknown) { return error instanceof ApiError ? error.message : '操作失败' }

export function ContentDiscoveryPage() {
  const { activeUser, canWrite } = useAuth()
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState<Record<string, unknown>>({})
  const [selected, setSelected] = useState<ContentItem>()
  const [form] = Form.useForm()
  const { message } = AntApp.useApp()
  const queryClient = useQueryClient()
  const channels = useQuery({ queryKey: ['content-channels'], queryFn: () => api.contentChannels(false) })
  const items = useQuery({ queryKey: ['content-items', page, filters], queryFn: () => api.contentItems({ page, page_size: 12, ...filters }) })
  const createLog = useMutation({ mutationFn: (values: Record<string, unknown>) => api.createLogFromContent(selected!.id!, values), onSuccess: () => { message.success('已加入学习记录'); setSelected(undefined); form.resetFields(); queryClient.invalidateQueries({ queryKey: ['logs'] }) }, onError: (error) => message.error(errorText(error)) })
  return <>
    <PageTitle
      title="内容发现"
      description="浏览最新英语新闻、论文与其他外部学习素材，并将有价值的内容纳入学习记录。"
      action={activeUser?.focus_topics?.length ? (
        <Space wrap size={6}>
          <Text type="secondary">关注主题：</Text>
          {activeUser.focus_topics.map((topic) => (
            <Tag.CheckableTag
              key={topic}
              checked={filters.topic === topic}
              onChange={(checked) => { setPage(1); setFilters((cur) => ({ ...cur, topic: checked ? topic : undefined })) }}
            >
              {topic}
            </Tag.CheckableTag>
          ))}
        </Space>
      ) : undefined}
    />
    <section className="panel content-toolbar"><Input.Search allowClear placeholder="搜索标题或摘要" onSearch={(keyword) => { setPage(1); setFilters((current) => ({ ...current, keyword })) }} /><Select allowClear placeholder="全部渠道" options={channels.data?.map((channel) => ({ value: channel.id, label: channel.name }))} onChange={(channel_id) => { setPage(1); setFilters((current) => ({ ...current, channel_id })) }} /><Select allowClear placeholder="全部类型" options={[{ value: 'article', label: '文章' }, { value: 'audio', label: '音频' }, { value: 'paper', label: '论文' }, { value: 'video', label: '视频' }]} onChange={(content_type) => { setPage(1); setFilters((current) => ({ ...current, content_type })) }} /></section>
    <section className="panel table-panel"><Table<ContentItem> rowKey="id" loading={items.isLoading} dataSource={items.data?.items} pagination={false} scroll={{ x: 920 }} columns={[
      { title: '内容', dataIndex: 'title', render: (value, row) => <div className="content-title"><strong>{value}</strong><small>{row.summary || '暂无摘要'}</small></div> },
      { title: '类型', dataIndex: 'content_type', width: 86, render: (value) => <Tag>{value || 'article'}</Tag> },
      { title: '作者', dataIndex: 'authors', width: 160, render: (value: string[]) => value?.join(', ') || '-' },
      { title: '发布时间', dataIndex: 'published_at', width: 150, render: (value) => value ? dayjs(value).format('YYYY-MM-DD HH:mm') : '-' },
      { title: '音频', dataIndex: 'audio_url', width: 230, render: (value) => value ? <audio className="content-audio" controls preload="none" src={value} /> : '-' },
      { title: '操作', width: 110, fixed: 'right', render: (_, row) => <Space size={4}><Tooltip title="打开原文"><Button type="text" icon={<ExportOutlined />} onClick={() => window.open(row.url, '_blank', 'noopener,noreferrer')} /></Tooltip>{canWrite && <Button type="link" onClick={() => setSelected(row)}>记录学习</Button>}</Space> },
    ]} /><Pagination current={page} total={items.data?.total} pageSize={12} showSizeChanger={false} onChange={setPage} /></section>
    <Modal title="记录这次学习" open={Boolean(selected)} onCancel={() => setSelected(undefined)} onOk={() => form.submit()} confirmLoading={createLog.isPending}><Form form={form} layout="vertical" initialValues={{ duration_minutes: 20 }} onFinish={createLog.mutate}><Text strong>{selected?.title}</Text><Form.Item name="duration_minutes" label="学习时长（分钟）" style={{ marginTop: 18 }}><InputNumber min={0} max={1440} style={{ width: '100%' }} /></Form.Item></Form></Modal>
  </>
}

export function AdminPluginsPage() {
  const [open, setOpen] = useState(false)
  const [history, setHistory] = useState<PluginInstallation>()
  const [form] = Form.useForm()
  const { message, modal } = AntApp.useApp()
  const queryClient = useQueryClient()
  const plugins = useQuery({ queryKey: ['plugins'], queryFn: api.plugins })
  const operations = useQuery({ queryKey: ['plugin-operations', history?.plugin_id], queryFn: () => api.pluginOperations(history!.plugin_id!), enabled: Boolean(history) })
  const refresh = () => queryClient.invalidateQueries({ queryKey: ['plugins'] })
  const install = useMutation({ mutationFn: api.installPlugin, onSuccess: () => { message.success('插件已安装'); setOpen(false); form.resetFields(); refresh() }, onError: (error) => message.error(errorText(error)) })
  const action = async (label: string, operation: () => Promise<unknown>) => { try { await operation(); message.success(label); refresh() } catch (error) { message.error(errorText(error)) } }
  const check = async (plugin: PluginInstallation) => { try { const result = await api.checkPluginUpdates(plugin.plugin_id!); if (!result.available) { message.info('当前已是策略范围内的最新版本'); return }; modal.confirm({ title: `发现版本 ${result.update.version}`, content: '升级会先校验签名、兼容性和权限；权限扩大时不会自动激活。', okText: '升级', onOk: () => action('插件已升级', () => api.upgradePlugin(plugin.plugin_id!, { registry: plugin.registry, version: result.update.version, approve: true })) }) } catch (error) { message.error(errorText(error)) } }
  return <>
    <PageTitle title="插件管理" description="管理签名 WASM 插件的版本、权限、更新策略和回滚状态。" action={<Button type="primary" icon={<CloudDownloadOutlined />} onClick={() => setOpen(true)}>安装插件</Button>} />
    <section className="panel table-panel"><Table<PluginInstallation> rowKey="plugin_id" loading={plugins.isLoading} dataSource={plugins.data} pagination={false} scroll={{ x: 1050 }} columns={[
      { title: '插件', dataIndex: 'name', render: (value, row) => <div><strong>{value || row.plugin_id}</strong><small className="table-subline">{row.plugin_id}</small></div> },
      { title: '版本', dataIndex: 'current_version', width: 110, render: (value) => value || '未激活' },
      { title: '能力', dataIndex: 'capabilities', width: 160, render: (values: { type?: string }[]) => values?.map((value) => <Tag key={value.type}>{value.type}</Tag>) },
      { title: '权限', dataIndex: 'approved', width: 90, render: (value) => <Tag color={value ? 'green' : 'gold'}>{value ? '已批准' : '待批准'}</Tag> },
      { title: '自动更新', dataIndex: 'update_policy', width: 130, render: (value, row) => <Select size="small" value={value} options={[{ value: 'manual', label: '手动' }, { value: 'patch', label: '补丁' }, { value: 'minor', label: '次版本' }]} onChange={(policy) => action('更新策略已保存', () => api.setPluginPolicy(row.plugin_id!, policy))} /> },
      { title: '启用', dataIndex: 'enabled', width: 72, render: (value, row) => <Switch checked={value} disabled={!row.current_version} onChange={(enabled) => action(enabled ? '插件已启用' : '插件已停用', () => api.setPluginEnabled(row.plugin_id!, enabled))} /> },
      { title: '操作', width: 210, fixed: 'right', render: (_, row) => <Space size={2}><Tooltip title="操作历史"><Button type="text" icon={<HistoryOutlined />} onClick={() => setHistory(row)} /></Tooltip><Tooltip title="检查更新"><Button type="text" icon={<ReloadOutlined />} onClick={() => check(row)} /></Tooltip><Tooltip title="回滚"><Button type="text" icon={<RollbackOutlined />} disabled={!row.previous_version} onClick={() => action('已回滚', () => api.rollbackPlugin(row.plugin_id!))} /></Tooltip><Popconfirm title="卸载插件？" description="被渠道引用的插件不能卸载。" onConfirm={() => action('插件已卸载', () => api.uninstallPlugin(row.plugin_id!))}><Button danger type="text" icon={<DeleteOutlined />} /></Popconfirm></Space> },
    ]} /></section>
    <Modal title="从受信任仓库安装" open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={install.isPending}><Form form={form} layout="vertical" initialValues={{ approve: false }} onFinish={install.mutate}><Form.Item name="registry" label="仓库名称" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="plugin_id" label="插件 ID" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="version" label="版本" rules={[{ required: true }]}><Input placeholder="1.0.0" /></Form.Item><Form.Item name="approve" label="校验后批准权限" valuePropName="checked"><Switch /></Form.Item></Form></Modal>
    <Modal title={`${history?.name || history?.plugin_id || ''} 操作历史`} open={Boolean(history)} onCancel={() => setHistory(undefined)} footer={null} width={760}><Table rowKey="id" size="small" loading={operations.isLoading} dataSource={operations.data} pagination={false} columns={[{ title: '动作', dataIndex: 'action' }, { title: '状态', dataIndex: 'status', render: (value) => <Tag color={value === 'succeeded' ? 'green' : 'red'}>{value}</Tag> }, { title: '版本变化', render: (_, row) => `${row.from_version || '-'} → ${row.to_version || '-'}` }, { title: '时间', dataIndex: 'started_at', render: (value) => value ? dayjs(value).format('YYYY-MM-DD HH:mm:ss') : '-' }, { title: '错误', dataIndex: 'error', ellipsis: true }]} /></Modal>
  </>
}

type JSONSchema = { properties?: Record<string, { type?: string; title?: string; description?: string; enum?: string[]; default?: unknown; items?: { type?: string } }>; required?: string[] }
const builtinSchemas: Record<string, JSONSchema> = {
  'builtin.feed': { required: ['url'], properties: { url: { type: 'string', title: 'RSS / Atom 地址' }, language: { type: 'string', title: '语言', default: 'en' }, content_type: { type: 'string', title: '默认内容类型', enum: ['article', 'audio', 'video'] } } },
  'builtin.arxiv': { required: ['categories', 'max_results'], properties: { categories: { type: 'array', title: 'arXiv 分类' }, keywords: { type: 'string', title: '关键词' }, max_results: { type: 'integer', title: '每次数量', default: 30 } } },
}

function SchemaFields({ schema }: { schema?: JSONSchema }) {
  return <>{Object.entries(schema?.properties || {}).map(([name, property]) => {
    const rules = schema?.required?.includes(name) ? [{ required: true }] : undefined
    if (property.enum) return <Form.Item key={name} name={['config', name]} label={property.title || name} rules={rules} initialValue={property.default}><Select options={property.enum.map((value) => ({ value, label: value }))} /></Form.Item>
    if (property.type === 'boolean') return <Form.Item key={name} name={['config', name]} label={property.title || name} valuePropName="checked" initialValue={property.default}><Switch /></Form.Item>
    if (property.type === 'integer' || property.type === 'number') return <Form.Item key={name} name={['config', name]} label={property.title || name} rules={rules} initialValue={property.default}><InputNumber min={1} style={{ width: '100%' }} /></Form.Item>
    if (property.type === 'array') return <Form.Item key={name} name={['config', name]} label={property.title || name} rules={rules}><Select mode="tags" tokenSeparators={[',']} /></Form.Item>
    return <Form.Item key={name} name={['config', name]} label={property.title || name} tooltip={property.description} rules={rules} initialValue={property.default}><Input /></Form.Item>
  })}</>
}

export function AdminContentPage() {
  const [editing, setEditing] = useState<ContentChannel>()
  const [open, setOpen] = useState(false)
  const [pluginID, setPluginID] = useState('builtin.feed')
  const [form] = Form.useForm()
  const { message } = AntApp.useApp()
  const queryClient = useQueryClient()
  const channels = useQuery({ queryKey: ['admin-content-channels'], queryFn: () => api.contentChannels(true) })
  const plugins = useQuery({ queryKey: ['plugins'], queryFn: api.plugins })
  const runs = useQuery({ queryKey: ['content-sync-runs'], queryFn: () => api.contentSyncRuns() })
  const sourcePlugins = plugins.data?.filter((plugin) => plugin.enabled && plugin.capabilities?.some((capability) => capability.type === 'source/v1')) || []
  const schemas = useMemo(() => ({ ...builtinSchemas, ...Object.fromEntries(sourcePlugins.map((plugin) => [plugin.plugin_id!, plugin.config_schema as JSONSchema])) }), [sourcePlugins])
  const sourceOptions = [{ value: 'builtin.feed', label: '内置 RSS / Atom' }, { value: 'builtin.arxiv', label: '内置 arXiv' }, ...sourcePlugins.map((plugin) => ({ value: plugin.plugin_id!, label: plugin.name || plugin.plugin_id! }))]
  const refresh = () => { queryClient.invalidateQueries({ queryKey: ['admin-content-channels'] }); queryClient.invalidateQueries({ queryKey: ['content-sync-runs'] }) }
  const save = useMutation({ mutationFn: (values: Record<string, unknown>) => editing ? api.updateContentChannel(editing.id!, values) : api.createContentChannel(values), onSuccess: () => { message.success('渠道已保存'); setOpen(false); setEditing(undefined); form.resetFields(); refresh() }, onError: (error) => message.error(errorText(error)) })
  const startEdit = (channel?: ContentChannel) => { setEditing(channel); const nextPlugin = channel?.plugin_id || 'builtin.feed'; setPluginID(nextPlugin); form.setFieldsValue(channel ? { ...channel, config: JSON.parse(channel.config_json || '{}') } : { plugin_id: nextPlugin, schedule_minutes: 60, enabled: true, config: {} }); setOpen(true) }
  const action = async (label: string, operation: () => Promise<unknown>) => { try { await operation(); message.success(label); refresh() } catch (error) { message.error(errorText(error)) } }
  return <>
    <PageTitle title="内容渠道" description="配置来源、同步周期和来源参数，并检查每次同步的结果。" action={<Button type="primary" icon={<PlusOutlined />} onClick={() => startEdit()}>新建渠道</Button>} />
    <section className="panel table-panel"><Table<ContentChannel> rowKey="id" loading={channels.isLoading} dataSource={channels.data} pagination={false} scroll={{ x: 900 }} columns={[
      { title: '渠道', dataIndex: 'name', render: (value, row) => <div><strong>{value}</strong><small className="table-subline">{row.topic} · {row.plugin_id}</small></div> },
      { title: '周期', dataIndex: 'schedule_minutes', width: 100, render: (value) => `${value} 分钟` },
      { title: '状态', dataIndex: 'enabled', width: 90, render: (value) => <Tag color={value ? 'green' : 'default'}>{value ? '启用' : '停用'}</Tag> },
      { title: '最近同步', dataIndex: 'last_synced_at', width: 160, render: (value) => value ? dayjs(value).format('YYYY-MM-DD HH:mm') : '尚未同步' },
      { title: '操作', width: 180, fixed: 'right', render: (_, row) => <Space size={2}><Button type="text" onClick={() => startEdit(row)}>编辑</Button><Tooltip title="立即同步"><Button type="text" icon={<SyncOutlined />} onClick={() => action('同步任务已接受', () => api.syncContentChannel(row.id!))} /></Tooltip><Popconfirm title="删除渠道及其内容？" onConfirm={() => action('渠道已删除', () => api.deleteContentChannel(row.id!))}><Button danger type="text" icon={<DeleteOutlined />} /></Popconfirm></Space> },
    ]} /></section>
    <section className="panel table-panel extension-runs"><div className="section-heading"><Title level={4}><HistoryOutlined /> 同步记录</Title></div><Table rowKey="id" dataSource={runs.data} pagination={false} size="small" columns={[{ title: '渠道', dataIndex: 'channel_id' }, { title: '触发', dataIndex: 'trigger' }, { title: '状态', dataIndex: 'status', render: (value) => <Tag color={value === 'succeeded' ? 'green' : value === 'failed' ? 'red' : 'blue'}>{value}</Tag> }, { title: '新增 / 更新', render: (_, row) => `${row.created_count || 0} / ${row.updated_count || 0}` }, { title: '开始时间', dataIndex: 'started_at', render: (value) => value ? dayjs(value).format('MM-DD HH:mm:ss') : '-' }, { title: '错误', dataIndex: 'error_message', ellipsis: true }]} /></section>
    <Modal title={editing ? '编辑内容渠道' : '新建内容渠道'} open={open} onCancel={() => setOpen(false)} onOk={() => form.submit()} confirmLoading={save.isPending} destroyOnHidden><Form form={form} layout="vertical" onFinish={save.mutate}><Form.Item name="name" label="渠道名称" rules={[{ required: true }]}><Input /></Form.Item><Space.Compact block><Form.Item name="slug" label="唯一标识" rules={[{ required: true }]} style={{ width: '50%' }}><Input /></Form.Item><Form.Item name="topic" label="主题" rules={[{ required: true }]} style={{ width: '50%' }}><Input /></Form.Item></Space.Compact><Form.Item name="plugin_id" label="来源插件" rules={[{ required: true }]}><Select options={sourceOptions} onChange={(value) => { setPluginID(value); form.setFieldValue('config', {}) }} /></Form.Item><SchemaFields schema={schemas[pluginID]} /><Form.Item name="schedule_minutes" label="同步周期（分钟）" rules={[{ required: true }]}><InputNumber min={15} max={1440} style={{ width: '100%' }} /></Form.Item><Form.Item name="enabled" label="启用渠道" valuePropName="checked"><Switch /></Form.Item></Form></Modal>
  </>
}
