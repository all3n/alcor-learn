import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Button, Card, Empty, Flex, Input, InputNumber, Pagination, Progress, Radio, Select, Space, Spin, Tag, Typography } from 'antd'
import { api, type Schema } from './api/client'
import { useAuth } from './auth'
import { AIReport } from './ai-report'

const questionLabels = { single: '单选题', boolean: '判断题', short: '简答题' }
type Practice = Schema['StudyPractice']
type Attempt = Schema['StudyAttempt']
type Question = Schema['StudyQuestion']

export function KnowledgePractice({ pointId }: { pointId: number }) {
  const { activeUser, canWrite } = useAuth()
  const { message } = App.useApp()
  const cache = useQueryClient()
  const [model, setModel] = useState<string>()
  const [difficulty, setDifficulty] = useState<'basic' | 'advanced'>('basic')
  const [count, setCount] = useState<3 | 5 | 10>(5)
  const [page, setPage] = useState(1)
  const [selected, setSelected] = useState<number>()
  const models = useQuery({ queryKey: ['ai-models'], queryFn: api.aiModels })
  const historyKey = ['study-practices', activeUser?.id, pointId]
  const history = useQuery({ queryKey: [...historyKey, page], queryFn: () => api.studyPractices(pointId, page) })
  const detail = useQuery({ queryKey: ['study-practice', activeUser?.id, selected], queryFn: () => api.studyPractice(selected!), enabled: selected !== undefined })
  const generate = useMutation({ mutationFn: () => api.createStudyPractice({ point_id: pointId, model: model || models.data?.default_model, difficulty, count }), onSuccess: async practice => { cache.setQueryData(['study-practice', activeUser?.id, practice.id], practice); setSelected(practice.id); setPage(1); await cache.invalidateQueries({ queryKey: historyKey }); void message.success('巩固练习已生成并保存') }, onError: (error: Error) => void message.error(error.message) })
  return <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
    <Typography.Title level={4}>把理解变成掌握</Typography.Title>
    <Typography.Paragraph type="secondary">围绕当前知识点出题。先独立作答，再查看解析；简答题按参考答案自评。</Typography.Paragraph>
    {models.isError && <Alert type="error" title="模型列表读取失败" action={<Button onClick={() => void models.refetch()}>重试</Button>} />}
    {models.data && !models.data.enabled && <Alert type="info" title="尚未配置模型，可继续使用已保存练习。" />}
    <Flex wrap gap="small"><Select aria-label="练习生成模型" value={model || models.data?.default_model || undefined} placeholder="选择模型" style={{ minWidth: 180 }} options={models.data?.models.map(entry => ({ value: entry.id, label: entry.id }))} onChange={setModel} disabled={!canWrite || generate.isPending} /><Select aria-label="练习难度" value={difficulty} onChange={setDifficulty} options={[{ value: 'basic', label: '基础理解' }, { value: 'advanced', label: '进阶应用' }]} disabled={!canWrite || generate.isPending} /><Select aria-label="练习题数" value={count} onChange={setCount} options={[3, 5, 10].map(value => ({ value, label: `${value} 题` }))} disabled={!canWrite || generate.isPending} /></Flex>
    <Typography.Text type="secondary">生成会向所选模型发送当前知识正文、有限关联知识及年龄、学习阶段与目标。题目和解析由 AI 生成，供学习参考。</Typography.Text>
    <Button type="primary" loading={generate.isPending} disabled={!canWrite || !models.data?.enabled} onClick={() => generate.mutate()}>生成巩固练习</Button>
    <Card title="已保存练习" size="small">
      {history.isPending ? <Spin /> : history.isError ? <Alert type="error" title="练习历史读取失败" action={<Button onClick={() => void history.refetch()}>重试</Button>} /> : history.data.items.length ? history.data.items.map(practice => <Button key={practice.id} type="text" block className="knowledge-history-item" onClick={() => setSelected(practice.id)}>{practice.title}<small>{practice.questions.length} 题 · {practice.difficulty === 'advanced' ? '进阶' : '基础'} · {new Date(practice.created_at).toLocaleString()}</small></Button>) : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="还没有练习，从 3 道基础题开始也很好" />}
      {Boolean(history.data?.total) && <Pagination size="small" current={page} pageSize={6} total={history.data?.total} showSizeChanger={false} onChange={setPage} />}
    </Card>
    {selected !== undefined && (detail.isPending ? <Spin /> : detail.isError ? <Alert type="error" title="练习读取失败" action={<Button onClick={() => void detail.refetch()}>重试</Button>} /> : <PracticeSession key={detail.data.id} practice={detail.data} />)}
  </Space>
}

function answerText(question: Question, value: string) {
  return question.type === 'single' ? question.options[Number(value)] || value : question.type === 'boolean' ? value === 'true' ? '正确' : '错误' : value
}

function PracticeSession({ practice }: { practice: Practice }) {
  const { activeUser, canWrite } = useAuth()
  const { message } = App.useApp()
  const cache = useQueryClient()
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [submissionKey, setSubmissionKey] = useState(() => crypto.randomUUID())
  const [result, setResult] = useState<Attempt>()
  const [reviewOnly, setReviewOnly] = useState(false)
  const [minutes, setMinutes] = useState<number | null>(15)
  const [page, setPage] = useState(1)
  const attemptsKey = ['study-attempts', activeUser?.id, practice.id]
  const history = useQuery({ queryKey: [...attemptsKey, page], queryFn: () => api.studyAttempts(practice.id, page) })
  const fail = (error: Error) => { void message.error(error.message) }
  const submit = useMutation({ mutationFn: () => api.submitStudyPractice(practice.id, { answers, idempotency_key: submissionKey }), onSuccess: async attempt => { setResult(attempt); setReviewOnly(false); setPage(1); await cache.invalidateQueries({ queryKey: attemptsKey }); void message.success('已保存作答，可查看解析') }, onError: fail })
  const selfAssess = useMutation({ mutationFn: ({ id, value }: { id: string; value: 'understood' | 'review' }) => api.selfAssessStudy(result!.id, { [id]: value }), onSuccess: async attempt => { setResult(attempt); await cache.invalidateQueries({ queryKey: attemptsKey }) }, onError: fail })
  const record = useMutation({ mutationFn: () => api.recordStudyAttempt(result!.id, minutes!), onSuccess: async attempt => { setResult(attempt); await Promise.all([cache.invalidateQueries({ queryKey: attemptsKey }), ...['logs', 'overview', 'ai-context'].map(key => cache.invalidateQueries({ queryKey: [key, activeUser?.id] }))]); void message.success('练习已记入学习记录') }, onError: fail })
  const busy = submit.isPending || selfAssess.isPending || record.isPending
  const answeredCount = practice.questions.filter(question => answers[question.id]?.trim()).length
  const change = (id: string, value: string) => { setAnswers(previous => ({ ...previous, [id]: value })); setSubmissionKey(crypto.randomUUID()) }
  const restart = () => { setResult(undefined); setReviewOnly(false); setAnswers({}); setSubmissionKey(crypto.randomUUID()) }
  const results = result?.results.filter(question => !reviewOnly || question.correct === false || question.self_assessment === 'review') || []
  return <Card title={practice.title} className="knowledge-practice" extra={<Tag color="purple">AI 练习</Tag>}>
    <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
      {!canWrite && <Alert type="info" title="当前为只读视角，可查看练习和作答历史。" />}
      {result ? <>
        <Alert type="success" title={`客观题答对 ${result.correct}/${result.objective_count}；简答题单独自评`} description="此结果用于练习巩固，不自动更改正式掌握度。" />
        <Space wrap><Button disabled={busy} onClick={() => setReviewOnly(!reviewOnly)}>{reviewOnly ? '查看全部解析' : '只看错题与待复习'}</Button><Button disabled={!canWrite || busy} onClick={restart}>再做一遍</Button></Space>
        {results.length ? results.map((question, index) => <Card size="small" key={question.id} className="knowledge-question" title={<Space><Tag>{questionLabels[question.type]}</Tag>{question.correct === null ? <Tag color="blue">简答自评</Tag> : question.correct ? <Tag color="green">答对</Tag> : <Tag color="orange">待巩固</Tag>}</Space>}>
          <AIReport content={`${index + 1}. ${question.prompt}`} /><Typography.Paragraph><strong>你的回答：</strong>{answerText(question, question.response)}</Typography.Paragraph><Typography.Paragraph><strong>参考答案：</strong>{answerText(question, question.answer)}</Typography.Paragraph><AIReport content={question.explanation} />
          {question.type === 'short' && <Radio.Group aria-label="简答题自评" value={question.self_assessment || undefined} disabled={!canWrite || busy} onChange={event => selfAssess.mutate({ id: question.id, value: event.target.value })}><Radio value="understood">已理解</Radio><Radio value="review">需要复习</Radio></Radio.Group>}
        </Card>) : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="本次没有标记的错题或待复习题目" />}
        <Flex wrap gap="small" align="center"><InputNumber aria-label="本次练习分钟数" min={1} max={480} value={minutes} onChange={setMinutes} disabled={!canWrite || busy || Boolean(result.learning_log_id)} /><Typography.Text>分钟</Typography.Text><Button disabled={!canWrite || busy || !minutes || Boolean(result.learning_log_id)} loading={record.isPending} onClick={() => record.mutate()}>{result.learning_log_id ? '已保存学习记录' : '保存为学习记录'}</Button></Flex>
      </> : <>
        <Progress percent={Math.round(answeredCount / practice.questions.length * 100)} format={() => `${answeredCount}/${practice.questions.length}`} />
        {practice.questions.map((question, index) => <Card size="small" key={question.id} className="knowledge-question" title={`${index + 1} · ${questionLabels[question.type]}`}><AIReport content={question.prompt} />{question.type === 'short' ? <Input.TextArea aria-label={`第 ${index + 1} 题回答`} rows={3} maxLength={2000} value={answers[question.id] || ''} onChange={event => change(question.id, event.target.value)} disabled={!canWrite || busy} /> : <Radio.Group className="knowledge-options" aria-label={`第 ${index + 1} 题选项`} value={answers[question.id]} onChange={event => change(question.id, event.target.value)} disabled={!canWrite || busy}>{(question.type === 'boolean' ? [{ value: 'true', label: '正确' }, { value: 'false', label: '错误' }] : question.options.map((label, optionIndex) => ({ value: String(optionIndex), label }))).map(option => <Radio key={option.value} value={option.value}>{option.label}</Radio>)}</Radio.Group>}</Card>)}
        <Button type="primary" disabled={!canWrite || answeredCount !== practice.questions.length} loading={submit.isPending} onClick={() => submit.mutate()}>交卷并查看解析</Button>
      </>}
      <Card size="small" title="作答历史与错题复习">
        {history.isPending ? <Spin /> : history.isError ? <Alert type="error" title="作答历史读取失败" action={<Button onClick={() => void history.refetch()}>重试</Button>} /> : history.data.items.length ? history.data.items.map(attempt => <Button key={attempt.id} type="text" block className="knowledge-history-item" disabled={busy} onClick={() => { setResult(attempt); setReviewOnly(false) }}>{new Date(attempt.created_at).toLocaleString()} · 客观题 {attempt.correct}/{attempt.objective_count}<small>{attempt.results.filter(question => question.correct === false || question.self_assessment === 'review').length} 题待巩固</small></Button>) : <Typography.Text type="secondary">交卷后自动保存在这里</Typography.Text>}
        {Boolean(history.data?.total) && <Pagination size="small" current={page} pageSize={6} total={history.data?.total} showSizeChanger={false} onChange={setPage} />}
      </Card>
    </Space>
  </Card>
}
