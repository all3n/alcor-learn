import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Button, Card, Empty, Input, Pagination, Select, Space, Spin, Tabs, Tag, Typography } from 'antd'
import { api, type Schema } from './api/client'
import { useAuth } from './auth'
import { AIReport } from './ai-report'
import { KnowledgeDiagram } from './knowledge-visual'
import { KnowledgePractice } from './knowledge-practice'

export function KnowledgeStudy({ pointId }: { pointId: number }) {
  return <Tabs className="knowledge-study-tabs" items={[{ key: 'explain', label: 'AI 理解与图解', children: <KnowledgeExplanation pointId={pointId} /> }, { key: 'practice', label: '练习与巩固', children: <KnowledgePractice pointId={pointId} /> }]} />
}

function KnowledgeExplanation({ pointId }: { pointId: number }) {
  const { activeUser, canWrite } = useAuth()
  const { message } = App.useApp()
  const cache = useQueryClient()
  const [mode, setMode] = useState<Schema['StudyLessonInput']['mode']>('plain')
  const [model, setModel] = useState<string>()
  const [focus, setFocus] = useState('')
  const [page, setPage] = useState(1)
  const [selected, setSelected] = useState<number>()
  const models = useQuery({ queryKey: ['ai-models'], queryFn: api.aiModels })
  const historyKey = ['study-lessons', activeUser?.id, pointId]
  const history = useQuery({ queryKey: [...historyKey, page], queryFn: () => api.studyLessons(pointId, page) })
  const lesson = useQuery({ queryKey: ['study-lesson', activeUser?.id, selected], queryFn: () => api.studyLesson(selected!), enabled: selected !== undefined })
  const generate = useMutation({ mutationFn: () => api.createStudyLesson({ point_id: pointId, mode, model: model || models.data?.default_model, focus }), onSuccess: async result => { cache.setQueryData(['study-lesson', activeUser?.id, result.id], result); setSelected(result.id); setPage(1); await cache.invalidateQueries({ queryKey: historyKey }); void message.success('知识解读已保存') }, onError: (error: Error) => void message.error(error.message) })
  return <section className="knowledge-study">
    <Typography.Title level={4}>和 AI 一起理解</Typography.Title>
    <Space orientation="vertical" style={{ width: '100%' }} size="middle">
      {models.isError && <Alert type="error" title="模型列表读取失败" action={<Button onClick={() => void models.refetch()}>重试</Button>} />}
      {models.data && !models.data.enabled && <Alert type="info" title="尚未配置 AI 模型，可继续阅读知识与已保存解读。" />}
      <Space wrap><Select aria-label="知识解读模型" value={model || models.data?.default_model || undefined} placeholder="选择模型" style={{ minWidth: 200 }} options={models.data?.models.map(entry => ({ value: entry.id, label: entry.id }))} onChange={setModel} disabled={!canWrite || generate.isPending} /><Select aria-label="解读方式" value={mode} onChange={setMode} disabled={!canWrite || generate.isPending} options={[{ value: 'plain', label: '通俗解释' }, { value: 'examples', label: '举例理解' }, { value: 'pitfalls', label: '易错点' }, { value: 'extend', label: '延伸探索' }]} /></Space>
      <Input.TextArea aria-label="知识解读关注点" value={focus} onChange={event => setFocus(event.target.value)} maxLength={512} rows={2} placeholder="例如：用生活中的例子解释，或与已学知识比较" disabled={!canWrite || generate.isPending} />
      <Typography.Text type="secondary">生成时将向所选模型发送本知识正文、有限关联知识及年龄、学习阶段和目标。AI 补充供学习参考，不自动修改知识库。</Typography.Text>
      <Button type="primary" disabled={!canWrite || !models.data?.enabled} loading={generate.isPending} onClick={() => generate.mutate()}>生成解读与示意图</Button>
      <Card size="small" title="这个知识点的解读历史">
        {history.isPending ? <Spin /> : history.isError ? <Alert type="error" title="历史读取失败" action={<Button onClick={() => void history.refetch()}>重试</Button>} /> : history.data.items.length ? history.data.items.map(item => <Button key={item.id} className="knowledge-history-item" type="text" block onClick={() => setSelected(item.id)}>{item.title}<small>{new Date(item.created_at).toLocaleString()}</small></Button>) : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="还没有解读，试试让 AI 举一个例子" />}
        {Boolean(history.data?.total) && <Pagination size="small" current={page} pageSize={6} total={history.data?.total} showSizeChanger={false} onChange={setPage} />}
      </Card>
      {selected !== undefined && (lesson.isPending ? <Spin /> : lesson.isError ? <Alert type="error" title="解读读取失败" action={<Button onClick={() => void lesson.refetch()}>重试</Button>} /> : <Card title={lesson.data.title} size="small"><Tag color="purple">AI 补充</Tag><Tag>{lesson.data.model}</Tag><AIReport content={lesson.data.content_markdown} />{lesson.data.diagram && <KnowledgeDiagram diagram={lesson.data.diagram} />}</Card>)}
    </Space>
  </section>
}
