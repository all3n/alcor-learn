import { useEffect, useMemo, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert, App as AntApp, Button, Card, Checkbox, Collapse, Empty, Flex, Input, InputNumber,
  Modal, Popconfirm, Progress, Segmented, Select, Space, Spin, Statistic, Tag, Typography,
} from 'antd'
import {
  AudioOutlined, BookOutlined, CheckCircleOutlined, ClockCircleOutlined, DeleteOutlined,
  EditOutlined, FireOutlined, PauseCircleOutlined, PlusOutlined, ReadOutlined, SoundOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons'
import Markdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import {
  api, ApiError, type English1000hDrill, type English1000hKeyPhrase,
  type English1000hLessonCatalogItem, type LanguageVocabBook,
} from './api/client'
import { useAuth } from './auth'
import { PronunciationButton } from './pronunciation-controls'
import {
  extractAssetPathFromScheme,
  formatHoursProgress,
  nextMilestoneProgress,
  parsePhoneticCode,
  safeLessonUrlTransform,
  splitPracticeSentences,
} from './english1000hModel'

const { Paragraph, Text, Title } = Typography

function errMsg(err: unknown) {
  return err instanceof ApiError ? err.message : '操作失败，请稍后重试'
}

function VendorLessonImage({ assetPath, alt }: { assetPath: string; alt: string }) {
  const [src, setSrc] = useState('')
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    const controller = new AbortController()
    let objectUrl = ''
    setFailed(false)
    setSrc('')
    void api.english1000hAssetBlob(assetPath, controller.signal)
      .then((blob) => {
        if (controller.signal.aborted) return
        objectUrl = URL.createObjectURL(blob)
        setSrc(objectUrl)
      })
      .catch(() => {
        if (!controller.signal.aborted) setFailed(true)
      })
    return () => {
      controller.abort()
      if (objectUrl) URL.revokeObjectURL(objectUrl)
    }
  }, [assetPath])

  if (failed) {
    return <Text type="secondary">[图示暂无法加载：{alt || assetPath}]</Text>
  }
  if (!src) {
    return <Spin size="small" />
  }
  return <img className="e1000h-lesson-img" src={src} alt={alt || '美语发音图示'} />
}

export function English1000hPanel({
  wordbooks,
  canWrite,
  onDataChanged,
}: {
  wordbooks: LanguageVocabBook[]
  canWrite: boolean
  onDataChanged: () => void
}) {
  const { activeUser } = useAuth()
  const { message } = AntApp.useApp()
  const queryClient = useQueryClient()

  const [mode, setMode] = useState<'reader' | 'studio'>('reader')
  const [lessonFilter, setLessonFilter] = useState('')
  const [selectedLessonPath, setSelectedLessonPath] = useState('')

  // Lesson progress inputs
  const [readMinutes, setReadMinutes] = useState(15)
  const [lessonNotes, setLessonNotes] = useState('')
  const [logLessonToLearning, setLogLessonToLearning] = useState(true)

  // Quick add vocab modal
  const [vocabModalOpen, setVocabModalOpen] = useState(false)
  const [vocabTerm, setVocabTerm] = useState('')
  const [vocabPhonetic, setVocabPhonetic] = useState('')
  const [vocabMeaning, setVocabMeaning] = useState('')
  const [vocabExample, setVocabExample] = useState('')
  const [targetBookId, setTargetBookId] = useState<number | undefined>(undefined)

  // Studio drill editor state
  const [selectedDrillId, setSelectedDrillId] = useState<number | null>(null)
  const [drillTitle, setDrillTitle] = useState('')
  const [chineseDraft, setChineseDraft] = useState('')
  const [writtenEnglish, setWrittenEnglish] = useState('')
  const [spokenEnglish, setSpokenEnglish] = useState('')
  const [activeText, setActiveText] = useState('')
  const [keyPhrases, setKeyPhrases] = useState<English1000hKeyPhrase[]>([])
  const [modelUsed, setModelUsed] = useState('')
  const [selectedModel, setSelectedModel] = useState<string>('')
  const [drillNotes, setDrillNotes] = useState('')
  const [checkinMinutes, setCheckinMinutes] = useState(30)
  const [checkinCount, setCheckinCount] = useState(5)
  const [checkinCompleted, setCheckinCompleted] = useState(true)
  const [checkinSummary, setCheckinSummary] = useState('')

  // Inline vendor MP3 playback cache
  const audioRef = useRef<HTMLAudioElement | null>(null)
  const audioCacheRef = useRef<Map<string, string>>(new Map())
  const [playingAsset, setPlayingAsset] = useState('')

  // Local MediaRecorder for self-recording & shadowing comparison
  const recorderRef = useRef<MediaRecorder | null>(null)
  const streamRef = useRef<MediaStream | null>(null)
  const chunksRef = useRef<BlobPart[]>([])
  const [recording, setRecording] = useState(false)
  const [recordedUrl, setRecordedUrl] = useState('')
  const [recError, setRecError] = useState('')

  useEffect(() => {
    return () => {
      if (audioRef.current) {
        audioRef.current.pause()
      }
      for (const u of audioCacheRef.current.values()) {
        URL.revokeObjectURL(u)
      }
      audioCacheRef.current.clear()
      if (recorderRef.current && recorderRef.current.state !== 'inactive') {
        try {
          recorderRef.current.stop()
        } catch {
          // ignore
        }
      }
      streamRef.current?.getTracks().forEach((t) => t.stop())
      if (recordedUrl) URL.revokeObjectURL(recordedUrl)
    }
  }, [])

  const overviewQuery = useQuery({
    queryKey: ['english1000h-overview', activeUser?.id],
    queryFn: api.english1000hOverview,
  })

  const drillsQuery = useQuery({
    queryKey: ['english1000h-drills', activeUser?.id],
    queryFn: api.english1000hDrills,
  })

  const aiModelsQuery = useQuery({
    queryKey: ['ai-models'],
    queryFn: api.aiModels,
  })

  // Auto-select first lesson on initial load
  useEffect(() => {
    if (selectedLessonPath || !overviewQuery.data?.sections?.length) return
    for (const sec of overviewQuery.data.sections) {
      if (sec.items.length > 0) {
        setSelectedLessonPath(sec.items[0].path)
        break
      }
    }
  }, [overviewQuery.data, selectedLessonPath])

  // Auto-select default AI model
  useEffect(() => {
    if (!selectedModel && aiModelsQuery.data?.models?.length) {
      setSelectedModel(aiModelsQuery.data.default_model || aiModelsQuery.data.models[0].id)
    }
  }, [aiModelsQuery.data, selectedModel])

  const lessonQuery = useQuery({
    queryKey: ['english1000h-lesson', activeUser?.id, selectedLessonPath],
    queryFn: () => api.english1000hLesson(selectedLessonPath),
    enabled: Boolean(selectedLessonPath),
  })

  useEffect(() => {
    if (lessonQuery.data) {
      setLessonNotes(lessonQuery.data.notes || '')
    }
  }, [lessonQuery.data?.path, lessonQuery.data?.notes])

  const loadDrillIntoEditor = (d: English1000hDrill) => {
    setSelectedDrillId(d.id)
    setDrillTitle(d.title)
    setChineseDraft(d.chinese_draft)
    setWrittenEnglish(d.written_english)
    setSpokenEnglish(d.spoken_english)
    setActiveText(d.active_text || d.spoken_english || d.written_english)
    setKeyPhrases(d.key_phrases || [])
    setModelUsed(d.model_used || '')
    setDrillNotes(d.notes || '')
  }

  useEffect(() => {
    if (selectedDrillId === null && drillsQuery.data && drillsQuery.data.length > 0) {
      loadDrillIntoEditor(drillsQuery.data[0])
    }
  }, [drillsQuery.data, selectedDrillId])

  const playVendorAudio = async (assetPath: string) => {
    try {
      if (audioRef.current) {
        audioRef.current.pause()
      }
      setPlayingAsset(assetPath)
      let blobUrl = audioCacheRef.current.get(assetPath)
      if (!blobUrl) {
        const blob = await api.english1000hAssetBlob(assetPath)
        blobUrl = URL.createObjectURL(blob)
        audioCacheRef.current.set(assetPath, blobUrl)
      }
      const el = new Audio(blobUrl)
      audioRef.current = el
      el.onended = () => setPlayingAsset('')
      el.onerror = () => {
        setPlayingAsset('')
        message.error('音频播放失败')
      }
      await el.play()
    } catch (err) {
      setPlayingAsset('')
      message.error(errMsg(err))
    }
  }

  const refresh1000h = () => {
    void queryClient.invalidateQueries({ queryKey: ['english1000h-overview'] })
    void queryClient.invalidateQueries({ queryKey: ['english1000h-lesson'] })
    void queryClient.invalidateQueries({ queryKey: ['english1000h-drills'] })
    onDataChanged()
  }

  const saveProgressMutation = useMutation({
    mutationFn: (completed: boolean) => api.saveEnglish1000hLessonProgress({
      lesson_path: selectedLessonPath,
      completed,
      add_minutes: readMinutes,
      notes: lessonNotes,
      log_to_learning: logLessonToLearning && readMinutes > 0,
    }),
    onSuccess: (res) => {
      refresh1000h()
      message.success(res.completed ? `已打卡完成：《${res.title}》` : '已保存章节笔记与阅读时长')
    },
    onError: (err) => message.error(errMsg(err)),
  })

  const rewriteMutation = useMutation({
    mutationFn: () => api.rewriteEnglish1000h({
      chinese_draft: chineseDraft.trim(),
      model: selectedModel || undefined,
      topic: drillTitle.trim() || undefined,
    }),
    onSuccess: (res) => {
      setWrittenEnglish(res.written_english)
      setSpokenEnglish(res.spoken_english)
      setActiveText(res.spoken_english || res.written_english)
      setKeyPhrases(res.key_phrases || [])
      setModelUsed(res.model)
      message.success(`AI 已生成书面/口语双版本与 ${res.key_phrases.length} 条核心表达`)
    },
    onError: (err) => message.error(errMsg(err)),
  })

  const saveDrillMutation = useMutation({
    mutationFn: async () => {
      const payload = {
        title: drillTitle.trim(),
        chinese_draft: chineseDraft.trim(),
        written_english: writtenEnglish.trim(),
        spoken_english: spokenEnglish.trim(),
        active_text: (activeText || spokenEnglish || writtenEnglish).trim(),
        key_phrases: keyPhrases,
        model_used: modelUsed,
        notes: drillNotes,
      }
      if (selectedDrillId) {
        return api.updateEnglish1000hDrill(selectedDrillId, payload)
      }
      return api.createEnglish1000hDrill(payload)
    },
    onSuccess: (saved) => {
      loadDrillIntoEditor(saved)
      refresh1000h()
      message.success('训练卡已保存')
    },
    onError: (err) => message.error(errMsg(err)),
  })

  const deleteDrillMutation = useMutation({
    mutationFn: (id: number) => api.deleteEnglish1000hDrill(id),
    onSuccess: () => {
      setSelectedDrillId(null)
      setDrillTitle('')
      setChineseDraft('')
      setWrittenEnglish('')
      setSpokenEnglish('')
      setActiveText('')
      setKeyPhrases([])
      setDrillNotes('')
      refresh1000h()
      message.success('训练卡已删除')
    },
    onError: (err) => message.error(errMsg(err)),
  })

  const checkinMutation = useMutation({
    mutationFn: async () => {
      let targetId = selectedDrillId
      if (!targetId) {
        const created = await api.createEnglish1000hDrill({
          title: drillTitle.trim(),
          chinese_draft: chineseDraft.trim(),
          written_english: writtenEnglish.trim(),
          spoken_english: spokenEnglish.trim(),
          active_text: (activeText || spokenEnglish || writtenEnglish).trim(),
          key_phrases: keyPhrases,
          model_used: modelUsed,
          notes: drillNotes,
        })
        targetId = created.id
        setSelectedDrillId(created.id)
      }
      return api.checkinEnglish1000hDrill(targetId, {
        duration_minutes: checkinMinutes,
        shadow_count: checkinCount,
        mark_completed: checkinCompleted,
        summary: checkinSummary.trim(),
      })
    },
    onSuccess: (updated) => {
      loadDrillIntoEditor(updated)
      setCheckinSummary('')
      void queryClient.invalidateQueries({ queryKey: ['logs'] })
      void queryClient.invalidateQueries({ queryKey: ['overview'] })
      refresh1000h()
      message.success(`打卡成功！累计 +${checkinMinutes} 分钟，已同步记入学习记录`)
    },
    onError: (err) => message.error(errMsg(err)),
  })

  const quickAddVocabMutation = useMutation({
    mutationFn: (input: { term: string; meaning: string; phonetic?: string; example?: string }) =>
      api.quickAddEnglish1000hVocab({
        term: input.term,
        meaning: input.meaning,
        phonetic: input.phonetic || '',
        example: input.example || '',
        book_id: targetBookId ?? null,
        tags: ['1000小时'],
      }),
    onSuccess: () => {
      setVocabModalOpen(false)
      setVocabTerm('')
      setVocabMeaning('')
      setVocabPhonetic('')
      setVocabExample('')
      onDataChanged()
      message.success('已收入英语单词本（已自动标记“1000小时”）')
    },
    onError: (err) => message.error(errMsg(err)),
  })

  const toggleRecording = async () => {
    setRecError('')
    if (recording) {
      recorderRef.current?.stop()
      setRecording(false)
      return
    }
    if (typeof navigator === 'undefined' || !navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
      setRecError('当前浏览器不支持麦克风录音对比，您仍可直接听音跟读。')
      return
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      streamRef.current = stream
      chunksRef.current = []
      const recorder = new MediaRecorder(stream)
      recorderRef.current = recorder
      recorder.ondataavailable = (ev) => {
        if (ev.data && ev.data.size > 0) {
          chunksRef.current.push(ev.data)
        }
      }
      recorder.onstop = () => {
        stream.getTracks().forEach((t) => t.stop())
        const blob = new Blob(chunksRef.current, { type: recorder.mimeType || 'audio/webm' })
        const url = URL.createObjectURL(blob)
        setRecordedUrl((prev) => {
          if (prev) URL.revokeObjectURL(prev)
          return url
        })
      }
      recorder.start()
      setRecording(true)
    } catch {
      setRecError('未能获取麦克风权限，请检查浏览器权限设置后重试。')
    }
  }

  const ov = overviewQuery.data
  const summary = ov?.summary
  const sentences = useMemo(() => splitPracticeSentences(activeText), [activeText])
  const filteredSections = useMemo(() => {
    const sections = ov?.sections || []
    const kw = lessonFilter.trim().toLowerCase()
    if (!kw) return sections
    return sections
      .map((sec) => ({
        ...sec,
        items: sec.items.filter((it) => it.title.toLowerCase().includes(kw) || it.group.toLowerCase().includes(kw) || it.path.toLowerCase().includes(kw)),
      }))
      .filter((sec) => sec.items.length > 0)
  }, [ov?.sections, lessonFilter])

  const groupedBySection = (items: English1000hLessonCatalogItem[]) => {
    const groups = new Map<string, English1000hLessonCatalogItem[]>()
    for (const item of items) {
      const list = groups.get(item.group) || []
      list.push(item)
      groups.set(item.group, list)
    }
    return [...groups.entries()]
  }

  return (
    <Flex vertical gap={16}>
      {/* Top 1000-hour Milestone Dashboard */}
      <Card size="small" style={{ background: 'linear-gradient(135deg, #f4fbf8, #ffffff)' }}>
        <Flex wrap="wrap" justify="space-between" align="center" gap={16}>
          <Space size={24} wrap>
            <Statistic
              title="1000 小时累计投入"
              value={summary?.total_hours ?? 0}
              suffix="/ 1000 h"
              prefix={<ClockCircleOutlined />}
            />
            <Statistic
              title="下一阶段里程碑"
              value={summary?.next_milestone_hours ?? 10}
              suffix="小时"
              prefix={<FireOutlined style={{ color: '#d97706' }} />}
            />
            <Statistic
              title="连续训练"
              value={summary?.streak_days ?? 0}
              suffix="天"
            />
            <Statistic
              title="已完成章节 / 训练卡"
              value={`${summary?.completed_lessons ?? 0} / ${summary?.total_lessons ?? 0} 章 · ${summary?.completed_drills ?? 0} 卡`}
            />
          </Space>

          <Flex vertical gap={8} style={{ minWidth: 260 }}>
            <Flex justify="space-between" style={{ fontSize: 12 }}>
              <Text type="secondary">{formatHoursProgress(summary?.total_minutes ?? 0, summary?.target_hours ?? 1000)}</Text>
              <Text strong>{summary?.progress_percent ?? 0}%</Text>
            </Flex>
            <Progress
              percent={nextMilestoneProgress(summary?.total_hours ?? 0, summary?.next_milestone_hours ?? 10)}
              strokeColor="#0f766e"
              size="small"
            />
            <Segmented
              value={mode}
              onChange={(v) => setMode(v as 'reader' | 'studio')}
              options={[
                { value: 'reader', label: '教程与美语语音塑造', icon: <ReadOutlined /> },
                { value: 'studio', label: '1000h 跟读训练台', icon: <AudioOutlined /> },
              ]}
            />
          </Flex>
        </Flex>
      </Card>

      {ov && !ov.installed && mode === 'reader' && (
        <Alert
          type="info"
          showIcon
          title="尚未同步《一千小时》&《人人都能用英语》本地教材素材"
          description={
            <span>
              请在项目根目录运行 <code>{ov.vendor_hint}</code>（自动稀疏检出 <code>1000-hours/</code>、<code>book/</code>、<code>new-edition-drafts/</code> 到 <code>data/vendor/ZuodaoTech/everyone-can-use-english/</code>）。在此之前，您仍可直接使用右侧的「1000h 跟读训练台」。
            </span>
          }
        />
      )}

      {mode === 'reader' ? (
        <div className="e1000h-reader-grid">
          <Card
            size="small"
            title={<Space><BookOutlined /><span>教程与音标目录</span></Space>}
            extra={
              canWrite && (
                <Button size="small" icon={<PlusOutlined />} onClick={() => setVocabModalOpen(true)}>
                  快速收词
                </Button>
              )
            }
          >
            <Input.Search
              allowClear
              placeholder="搜索章节或音标（如 ə、语音、口语）"
              value={lessonFilter}
              onChange={(e) => setLessonFilter(e.target.value)}
              style={{ marginBottom: 12 }}
            />
            <div className="e1000h-toc">
              {overviewQuery.isPending ? (
                <Spin />
              ) : filteredSections.length === 0 ? (
                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无可阅读章节" />
              ) : (
                <Collapse
                  size="small"
                  defaultActiveKey={['1000h', 'sounds', 'book']}
                  items={filteredSections.map((sec) => ({
                    key: sec.id,
                    label: (
                      <Flex justify="space-between" align="center" style={{ width: '100%' }}>
                        <span style={{ fontWeight: 600 }}>{sec.title}</span>
                        <Tag>{sec.completed_count}/{sec.total_count}</Tag>
                      </Flex>
                    ),
                    children: (
                      <Flex vertical gap={8}>
                        {groupedBySection(sec.items).map(([groupName, groupItems]) => (
                          <div key={groupName}>
                            <Text type="secondary" style={{ fontSize: 12, display: 'block', marginBottom: 4 }}>
                              {groupName}
                            </Text>
                            {groupItems.map((item) => (
                              <button
                                key={item.path}
                                type="button"
                                className={`e1000h-toc-item ${selectedLessonPath === item.path ? 'active' : ''}`}
                                onClick={() => setSelectedLessonPath(item.path)}
                              >
                                <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                  {item.title}
                                </span>
                                {item.completed && <CheckCircleOutlined style={{ color: '#16a34a', flexShrink: 0 }} />}
                              </button>
                            ))}
                          </div>
                        ))}
                      </Flex>
                    ),
                  }))}
                />
              )}
            </div>
          </Card>

          <Card
            size="small"
            title={lessonQuery.data ? lessonQuery.data.title : '正文阅读'}
            extra={lessonQuery.data && (
              <Space wrap>
                <Tag color="teal">{lessonQuery.data.group}</Tag>
                {lessonQuery.data.completed && <Tag color="success">已完成 · {lessonQuery.data.read_minutes} 分钟</Tag>}
              </Space>
            )}
          >
            {!selectedLessonPath ? (
              <Empty description="请在左侧选择章节开始学习" />
            ) : lessonQuery.isPending ? (
              <div className="knowledge-loading"><Spin description="正在加载教程内容…" /></div>
            ) : lessonQuery.isError ? (
              <Alert type="error" title={errMsg(lessonQuery.error)} />
            ) : lessonQuery.data ? (
              <>
                {lessonQuery.data.audios.length > 0 && (
                  <Card size="small" style={{ marginBottom: 14, background: '#f8fbfa' }}>
                    <Flex wrap gap={8} align="center">
                      <Text strong><SoundOutlined /> 本课示例原声：</Text>
                      {lessonQuery.data.audios.slice(0, 14).map((clip) => (
                        <Button
                          key={`${clip.accent}-${clip.asset_path}`}
                          size="small"
                          type={playingAsset === clip.asset_path ? 'primary' : 'default'}
                          icon={playingAsset === clip.asset_path ? <PauseCircleOutlined /> : <SoundOutlined />}
                          onClick={() => void playVendorAudio(clip.asset_path)}
                        >
                          {clip.label} · {clip.asset_path.split('/').pop()}
                        </Button>
                      ))}
                    </Flex>
                  </Card>
                )}

                <div className="ai-report">
                  <Markdown
                    remarkPlugins={[remarkGfm]}
                    skipHtml
                    urlTransform={safeLessonUrlTransform}
                    components={{
                      code: ({ children, className }) => {
                        const raw = String(children)
                        const pho = parsePhoneticCode(raw)
                        if (pho) {
                          return <span className="e1000h-pho">{pho}</span>
                        }
                        return <code className={className}>{children}</code>
                      },
                      a: ({ href, children }) => {
                        const target = String(href || '')
                        const audioAsset = extractAssetPathFromScheme(target, 'alcor-audio://')
                        if (audioAsset) {
                          return (
                            <button
                              type="button"
                              className="e1000h-audio-btn"
                              onClick={() => void playVendorAudio(audioAsset)}
                            >
                              {children}
                            </button>
                          )
                        }
                        if (target.startsWith('http://') || target.startsWith('https://')) {
                          return <a href={target} target="_blank" rel="noopener noreferrer">{children}</a>
                        }
                        return <span>{children}</span>
                      },
                      img: ({ src, alt }) => {
                        const target = String(src || '')
                        const imgAsset = extractAssetPathFromScheme(target, 'alcor-img://')
                        if (imgAsset) {
                          return <VendorLessonImage assetPath={imgAsset} alt={alt || ''} />
                        }
                        return <span className="ai-report-image">{alt ? `[图片：${alt}]` : '[图片]'}</span>
                      },
                      table: ({ children }) => (
                        <div className="ai-report-table" role="region" aria-label="发音对照表" tabIndex={0}>
                          <table>{children}</table>
                        </div>
                      ),
                    }}
                  >
                    {lessonQuery.data.content_markdown}
                  </Markdown>
                </div>

                {/* Chapter completion & notes bar */}
                <Card size="small" style={{ marginTop: 20, background: '#fafafa' }} title="章节打卡与读书笔记">
                  <Flex vertical gap={10}>
                    <Input.TextArea
                      rows={3}
                      disabled={!canWrite}
                      placeholder="记录本章发音要点、自我检查清单或学习体会..."
                      value={lessonNotes}
                      onChange={(e) => setLessonNotes(e.target.value)}
                    />
                    {canWrite && (
                      <Flex wrap justify="space-between" align="center" gap={12}>
                        <Space wrap>
                          <span>本次学习：</span>
                          <InputNumber min={0} max={600} value={readMinutes} onChange={(v) => setReadMinutes(v || 0)} />
                          <span>分钟</span>
                          <Checkbox checked={logLessonToLearning} onChange={(e) => setLogLessonToLearning(e.target.checked)}>
                            同步写入学习记录
                          </Checkbox>
                        </Space>
                        <Space wrap>
                          <Button
                            onClick={() => saveProgressMutation.mutate(Boolean(lessonQuery.data?.completed))}
                            loading={saveProgressMutation.isPending}
                          >
                            仅保存笔记/时长
                          </Button>
                          <Button
                            type="primary"
                            icon={<CheckCircleOutlined />}
                            loading={saveProgressMutation.isPending}
                            onClick={() => saveProgressMutation.mutate(true)}
                          >
                            标记已完成并打卡
                          </Button>
                        </Space>
                      </Flex>
                    )}
                  </Flex>
                </Card>
              </>
            ) : null}
          </Card>
        </div>
      ) : (
        <div className="e1000h-drill-grid">
          <Card
            size="small"
            title="说自己想说的话（训练卡）"
            extra={canWrite && (
              <Button
                size="small"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setSelectedDrillId(null)
                  setDrillTitle('')
                  setChineseDraft('')
                  setWrittenEnglish('')
                  setSpokenEnglish('')
                  setActiveText('')
                  setKeyPhrases([])
                  setDrillNotes('')
                }}
              >
                新建
              </Button>
            )}
          >
            {drillsQuery.isPending ? (
              <Spin />
            ) : !(drillsQuery.data || []).length ? (
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="写下第一段想说的话开始 1000h 训练" />
            ) : (
              <Flex vertical gap={8}>
                {(drillsQuery.data || []).map((d) => (
                  <Card
                    key={d.id}
                    size="small"
                    style={{
                      cursor: 'pointer',
                      borderColor: selectedDrillId === d.id ? '#0f766e' : '#e5e7eb',
                      background: selectedDrillId === d.id ? '#f2fbf8' : '#fff',
                    }}
                    onClick={() => loadDrillIntoEditor(d)}
                  >
                    <Flex justify="space-between" align="flex-start" gap={6}>
                      <Text strong style={{ fontSize: 13 }}>{d.title}</Text>
                      <Tag color={d.status === 'completed' ? 'success' : 'processing'}>
                        {d.practice_minutes}m
                      </Tag>
                    </Flex>
                    <Text type="secondary" style={{ fontSize: 12 }}>
                      已跟读 {d.shadow_count} 遍
                    </Text>
                  </Card>
                ))}
              </Flex>
            )}
          </Card>

          <Flex vertical gap={14}>
            <Card
              size="small"
              title="1. 说自己想说的话（中文想法 → 书面与地道口语表达）"
              extra={selectedDrillId && canWrite && (
                <Popconfirm title="删除该训练卡？" onConfirm={() => deleteDrillMutation.mutate(selectedDrillId)}>
                  <Button size="small" danger icon={<DeleteOutlined />}>删除</Button>
                </Popconfirm>
              )}
            >
              <Flex vertical gap={10}>
                <Input
                  disabled={!canWrite}
                  placeholder="训练主题标题（例如：每日站会汇报 / 周末家庭出游）"
                  value={drillTitle}
                  onChange={(e) => setDrillTitle(e.target.value)}
                />
                <Input.TextArea
                  rows={3}
                  disabled={!canWrite}
                  placeholder="先用中文写 100–200 字你今天真正想说的话，例如：今天早会我向团队同步了教材库上线进度，大家反馈性能提升很明显……"
                  value={chineseDraft}
                  onChange={(e) => setChineseDraft(e.target.value)}
                />
                {canWrite && (
                  <Flex wrap gap={8} justify="space-between" align="center">
                    <Space wrap>
                      <Select
                        style={{ minWidth: 210 }}
                        placeholder="选择 AI 模型（如未配置可手动填英文）"
                        value={selectedModel || undefined}
                        onChange={setSelectedModel}
                        options={(aiModelsQuery.data?.models || []).map((m) => ({ value: m.id, label: m.id }))}
                      />
                      <Button
                        type="primary"
                        icon={<ThunderboltOutlined />}
                        loading={rewriteMutation.isPending}
                        disabled={chineseDraft.trim().length < 4}
                        onClick={() => rewriteMutation.mutate()}
                      >
                        AI 生成书面 & 地道口语
                      </Button>
                    </Space>
                    <Button
                      icon={<EditOutlined />}
                      loading={saveDrillMutation.isPending}
                      onClick={() => saveDrillMutation.mutate()}
                    >
                      保存训练卡
                    </Button>
                  </Flex>
                )}

                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(260px, 1fr))', gap: 12 }}>
                  <Card
                    size="small"
                    title="书面表达 (Written English)"
                    extra={
                      <Button size="small" type="link" onClick={() => setActiveText(writtenEnglish)}>
                        设为跟读文本
                      </Button>
                    }
                  >
                    <Input.TextArea
                      rows={4}
                      disabled={!canWrite}
                      placeholder="可由 AI 生成，也可手写或粘贴英文书面表达"
                      value={writtenEnglish}
                      onChange={(e) => setWrittenEnglish(e.target.value)}
                    />
                  </Card>
                  <Card
                    size="small"
                    title="地道口语 (Natural Spoken English)"
                    extra={
                      <Button size="small" type="link" onClick={() => setActiveText(spokenEnglish)}>
                        设为跟读文本
                      </Button>
                    }
                  >
                    <Input.TextArea
                      rows={4}
                      disabled={!canWrite}
                      placeholder="可由 AI 生成，也可手写或粘贴日常口语表达"
                      value={spokenEnglish}
                      onChange={(e) => setSpokenEnglish(e.target.value)}
                    />
                  </Card>
                </div>

                {keyPhrases.length > 0 && (
                  <Card size="small" title="提炼核心短语与表达（可一键加入英语单词本）">
                    <Flex wrap gap={8}>
                      {keyPhrases.map((p, idx) => (
                        <Card key={`${p.term}-${idx}`} size="small" style={{ minWidth: 230, flex: '1 1 240px' }}>
                          <Flex justify="space-between" align="center" gap={6}>
                            <Text strong>{p.term}</Text>
                            {canWrite && (
                              <Button
                                size="small"
                                type="primary"
                                ghost
                                icon={<PlusOutlined />}
                                onClick={() => {
                                  setVocabTerm(p.term)
                                  setVocabPhonetic(p.phonetic || '')
                                  setVocabMeaning(p.meaning || p.term)
                                  setVocabExample(p.example || '')
                                  setVocabModalOpen(true)
                                }}
                              >
                                收词
                              </Button>
                            )}
                          </Flex>
                          {p.phonetic && <Text type="secondary" style={{ fontSize: 12 }}>{p.phonetic} · </Text>}
                          <Text style={{ fontSize: 12 }}>{p.meaning}</Text>
                          {p.example && (
                            <Paragraph type="secondary" style={{ margin: '4px 0 0', fontSize: 12 }}>
                              {p.example}
                            </Paragraph>
                          )}
                        </Card>
                      ))}
                    </Flex>
                  </Card>
                )}
              </Flex>
            </Card>

            <Card size="small" title="2. 逐句听音与本地跟读录音对比（复用当前语种 TTS 渠道）">
              <Flex vertical gap={10}>
                <Input.TextArea
                  rows={3}
                  disabled={!canWrite}
                  placeholder="当前用于逐句切分朗读的英文文本（自动取地道口语或书面表达，也可随时修改）"
                  value={activeText}
                  onChange={(e) => setActiveText(e.target.value)}
                />

                {sentences.length > 0 ? (
                  <Flex vertical gap={8}>
                    {sentences.map((sent, idx) => (
                      <Card key={idx} size="small" style={{ background: '#f9fbfb' }}>
                        <Flex justify="space-between" align="center" gap={10}>
                          <Text style={{ fontSize: 14, flex: 1 }} lang="en">{sent}</Text>
                          <PronunciationButton text={sent} label="听标准读音" />
                        </Flex>
                      </Card>
                    ))}
                  </Flex>
                ) : (
                  <Text type="secondary">上方填入英文文本后，将自动拆句供逐句听音与影子跟读。</Text>
                )}

                <Card size="small" style={{ background: '#f6faf8' }}>
                  <Flex wrap gap={12} align="center" justify="space-between">
                    <Space wrap>
                      <Button
                        type={recording ? 'primary' : 'default'}
                        danger={recording}
                        icon={<AudioOutlined />}
                        onClick={() => void toggleRecording()}
                      >
                        {recording ? '停止本地录音' : '开始本地跟读录音'}
                      </Button>
                      <Text type="secondary" style={{ fontSize: 12 }}>
                        录音仅在本地浏览器内存中生成用于自我回听对比，不上传服务器。
                      </Text>
                    </Space>
                    {recordedUrl && <audio controls src={recordedUrl} style={{ height: 34 }} />}
                  </Flex>
                  {recError && <Alert type="warning" style={{ marginTop: 8 }} title={recError} />}
                </Card>
              </Flex>
            </Card>

            {canWrite && (
              <Card size="small" title="3. 完成跟读 · 交作业累加 1000 小时进度">
                <Flex wrap gap={12} align="center" justify="space-between">
                  <Space wrap>
                    <span>训练时长：</span>
                    <InputNumber min={1} max={600} value={checkinMinutes} onChange={(v) => setCheckinMinutes(v || 20)} />
                    <span>分钟</span>
                    <span>跟读遍数：</span>
                    <InputNumber min={0} max={500} value={checkinCount} onChange={(v) => setCheckinCount(v || 0)} />
                    <span>遍</span>
                    <Checkbox checked={checkinCompleted} onChange={(e) => setCheckinCompleted(e.target.checked)}>
                      标记完成
                    </Checkbox>
                  </Space>
                  <Button
                    type="primary"
                    icon={<CheckCircleOutlined />}
                    loading={checkinMutation.isPending}
                    onClick={() => checkinMutation.mutate()}
                  >
                    打卡并记入学习记录
                  </Button>
                </Flex>
                <Input
                  style={{ marginTop: 10 }}
                  placeholder="可选心得备注（如：连读 was_a 与弱读 ə 已顺畅）"
                  value={checkinSummary}
                  onChange={(e) => setCheckinSummary(e.target.value)}
                />
              </Card>
            )}
          </Flex>
        </div>
      )}

      {/* Quick add English vocab modal */}
      <Modal
        title="收词到英语单词本（自动打标“1000小时”）"
        open={vocabModalOpen}
        onCancel={() => setVocabModalOpen(false)}
        confirmLoading={quickAddVocabMutation.isPending}
        onOk={() => {
          if (!vocabTerm.trim() || !vocabMeaning.trim()) {
            message.warning('请填写英文词条与中文释义')
            return
          }
          quickAddVocabMutation.mutate({
            term: vocabTerm.trim(),
            meaning: vocabMeaning.trim(),
            phonetic: vocabPhonetic.trim(),
            example: vocabExample.trim(),
          })
        }}
      >
        <Flex vertical gap={10}>
          <Input placeholder="英文单词或短语（如 ahead of schedule）" value={vocabTerm} onChange={(e) => setVocabTerm(e.target.value)} />
          <Input placeholder="音标（可选，如 /əˈhed əv ˈskedʒuːl/）" value={vocabPhonetic} onChange={(e) => setVocabPhonetic(e.target.value)} />
          <Input placeholder="中文释义" value={vocabMeaning} onChange={(e) => setVocabMeaning(e.target.value)} />
          <Input.TextArea rows={2} placeholder="例句（可选）" value={vocabExample} onChange={(e) => setVocabExample(e.target.value)} />
          <Select
            allowClear
            placeholder="可选：直接加入指定英语单词本"
            value={targetBookId}
            onChange={setTargetBookId}
            options={wordbooks.map((b) => ({ value: b.id, label: b.name }))}
          />
        </Flex>
      </Modal>
    </Flex>
  )
}
