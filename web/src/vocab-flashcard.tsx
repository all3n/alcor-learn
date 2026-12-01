import { useEffect, useState } from 'react'
import { Alert, Button, Card, Empty, Flex, Progress, Segmented, Space, Tag, Typography } from 'antd'
import {
  ArrowLeftOutlined, CheckCircleOutlined, CloseCircleOutlined, EyeOutlined,
  QuestionCircleOutlined, ReloadOutlined, ThunderboltOutlined,
} from '@ant-design/icons'
import type { LanguageVocabItem, VocabReviewOutcome, VocabStudyMode } from './api/client'
import { PronunciationButton } from './pronunciation-controls'
import {
  createFlashcardSession, currentFlashcard, recordFlashcardOutcome,
  revealFlashcard, shouldHandleStudyShortcut,
} from './vocab-book'

const { Title, Paragraph, Text } = Typography

const modeOptions: { value: VocabStudyMode; label: string }[] = [
  { value: 'due_and_new', label: '今日待复习 + 新词' },
  { value: 'due_only', label: '仅待复习' },
  { value: 'new_only', label: '仅生词' },
  { value: 'all', label: '全量巩固' },
]

export interface VocabFlashcardPanelProps {
  languageCode: string
  scopeTitle: string
  mode: VocabStudyMode
  onModeChange: (mode: VocabStudyMode) => void
  items: LanguageVocabItem[]
  dueTotal: number
  newTotal: number
  totalInScope: number
  loading: boolean
  canWrite: boolean
  modalOpen: boolean
  onReview: (id: number, outcome: VocabReviewOutcome) => Promise<unknown>
  onReloadSession: () => void
  onExit: () => void
}

export function VocabFlashcardPanel({
  languageCode,
  scopeTitle,
  mode,
  onModeChange,
  items,
  dueTotal,
  newTotal,
  totalInScope,
  loading,
  canWrite,
  modalOpen,
  onReview,
  onReloadSession,
  onExit,
}: VocabFlashcardPanelProps) {
  const [session, setSession] = useState(() => createFlashcardSession(items))
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    setSession(createFlashcardSession(items))
  }, [items])

  const card = currentFlashcard(session)
  const totalCards = session.queue.length
  const progressPct = totalCards > 0 ? Math.round((Math.min(session.index, totalCards) / totalCards) * 100) : 0

  const handleOutcome = async (outcome: VocabReviewOutcome) => {
    if (!card || submitting) return
    if (!canWrite) {
      setSession((prev) => recordFlashcardOutcome(prev, 'known'))
      return
    }
    setSubmitting(true)
    try {
      await onReview(card.id, outcome)
      setSession((prev) => recordFlashcardOutcome(prev, outcome))
    } finally {
      setSubmitting(false)
    }
  }

  useEffect(() => {
    if (typeof window === 'undefined') return undefined
    const onKeyDown = (event: KeyboardEvent) => {
      if (!shouldHandleStudyShortcut(event as unknown as Parameters<typeof shouldHandleStudyShortcut>[0], modalOpen)) {
        return
      }
      if (!card || submitting) return
      if (event.key === ' ') {
        event.preventDefault()
        if (!session.revealed) {
          setSession((prev) => revealFlashcard(prev))
        }
        return
      }
      if (!canWrite) return
      if (event.key === '4') {
        event.preventDefault()
        void handleOutcome('mastered')
        return
      }
      if (!session.revealed) return
      if (event.key === '1') {
        event.preventDefault()
        void handleOutcome('forgot')
      } else if (event.key === '2') {
        event.preventDefault()
        void handleOutcome('fuzzy')
      } else if (event.key === '3') {
        event.preventDefault()
        void handleOutcome('known')
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  })

  return (
    <div className="vocab-flashcard-wrap">
      <Flex justify="space-between" align="center" wrap="wrap" gap={12} style={{ marginBottom: 16 }}>
        <Space wrap>
          <Button icon={<ArrowLeftOutlined />} onClick={onExit}>
            返回词表
          </Button>
          <strong>背词范围：{scopeTitle}</strong>
          <Tag color="teal">范围共 {totalInScope} 词</Tag>
          <Tag color="orange">待复习 {dueTotal}</Tag>
          <Tag color="blue">生词 {newTotal}</Tag>
        </Space>
        <Segmented
          value={mode}
          options={modeOptions}
          onChange={(val) => onModeChange(val as VocabStudyMode)}
        />
      </Flex>

      {!canWrite && (
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
          title="当前为陪伴只读自测模式：可翻看释义与调用设备语音试听，不会修改该学习者的正式熟练度。"
        />
      )}

      {loading ? (
        <Card loading style={{ minHeight: 300 }} />
      ) : totalCards === 0 ? (
        <Card className="vocab-flashcard-card">
          <Empty
            description={
              totalInScope > 0
                ? '当前模式下没有待背单词（今日待复习与生词已完成），可切换至“全量巩固”继续练习。'
                : '当前范围暂无单词，请先从词书库订阅或导入词表。'
            }
          >
            <Space>
              {totalInScope > 0 && mode !== 'all' && (
                <Button type="primary" onClick={() => onModeChange('all')}>
                  切换至全量巩固
                </Button>
              )}
              <Button onClick={onExit}>返回单词本</Button>
            </Space>
          </Empty>
        </Card>
      ) : session.completed || !card ? (
        <Card className="vocab-flashcard-card" style={{ textAlign: 'center', padding: '28px 16px' }}>
          <CheckCircleOutlined style={{ fontSize: 44, color: '#0f766e', marginBottom: 12 }} />
          <Title level={4}>本轮闪卡学习已完成</Title>
          <Paragraph type="secondary">
            本轮共练习 <strong>{session.stats.reviewed}</strong> 张卡片（不熟重现巩固 {session.requeuedIds.length} 个词）。
          </Paragraph>
          <Space wrap size={8} style={{ justifyContent: 'center', marginBottom: 20 }}>
            <Tag color="green">标熟斩词 {session.stats.mastered}</Tag>
            <Tag color="blue">认识 {session.stats.known}</Tag>
            <Tag color="orange">模糊 {session.stats.fuzzy}</Tag>
            <Tag color="red">忘记 {session.stats.forgot}</Tag>
          </Space>
          <div>
            <Space wrap>
              <Button type="primary" icon={<ReloadOutlined />} onClick={onReloadSession}>
                再来一组
              </Button>
              <Button onClick={onExit}>返回单词本</Button>
            </Space>
          </div>
        </Card>
      ) : (
        <Card className="vocab-flashcard-card">
          <Flex justify="space-between" align="center" wrap="wrap" gap={8} style={{ marginBottom: 12 }}>
            <Text type="secondary">
              进度 {Math.min(session.index + 1, totalCards)} / {totalCards}
              {session.requeuedIds.includes(card.id) && session.index >= items.length ? '（错词本轮巩固）' : ''}
            </Text>
            <Space size={6} wrap>
              {card.books.map((b) => (
                <Tag key={b.id} color={b.cover_color || 'cyan'}>{b.name}</Tag>
              ))}
              {card.tags.map((tg) => (
                <Tag key={tg}>{tg}</Tag>
              ))}
            </Space>
          </Flex>
          <Progress percent={progressPct} showInfo={false} strokeColor="#0f766e" style={{ marginBottom: 24 }} />

          <div className="vocab-flashcard-stage">
            <div className="vocab-flashcard-head">
              <Title level={2} style={{ marginBottom: 6 }}>
                <span lang={languageCode}>{card.term}</span>
              </Title>
              <Space size={8} wrap style={{ justifyContent: 'center' }}>
                <PronunciationButton text={card.term} label={`朗读单词 ${card.term}`} />
                {card.phonetic && <Text type="secondary" style={{ fontSize: 16 }}>{card.phonetic}</Text>}
                {card.part_of_speech && <Tag color="geekblue">{card.part_of_speech}</Tag>}
              </Space>
            </div>

            {!session.revealed ? (
              <div className="vocab-flashcard-hidden">
                <Paragraph type="secondary" style={{ marginBottom: 16 }}>
                  先在脑海中回想词义与用法，再翻面核对
                </Paragraph>
                <Space wrap style={{ justifyContent: 'center' }}>
                  <Button
                    type="primary"
                    size="large"
                    icon={<EyeOutlined />}
                    onClick={() => setSession((prev) => revealFlashcard(prev))}
                  >
                    显示释义与例句 (Space)
                  </Button>
                  {canWrite && (
                    <Button
                      size="large"
                      icon={<ThunderboltOutlined />}
                      loading={submitting}
                      onClick={() => void handleOutcome('mastered')}
                    >
                      太熟了 · 直接斩词 (4)
                    </Button>
                  )}
                </Space>
              </div>
            ) : (
              <div className="vocab-flashcard-answer">
                <div className="vocab-flashcard-meaning">
                  <strong>{card.meaning}</strong>
                </div>
                {card.example && (
                  <div className="vocab-flashcard-example">
                    <span lang={languageCode}>{card.example}</span>{' '}
                    <PronunciationButton text={card.example} label={`朗读例句 ${card.term}`} />
                  </div>
                )}
                <Text type="secondary" style={{ display: 'block', marginTop: 10 }}>
                  当前熟练度 {card.proficiency}% · 累计复习 {card.review_count} 次
                </Text>

                <div className="vocab-flashcard-actions">
                  {canWrite ? (
                    <Space wrap size={10} style={{ justifyContent: 'center' }}>
                      <Button
                        size="large"
                        danger
                        icon={<CloseCircleOutlined />}
                        loading={submitting}
                        onClick={() => void handleOutcome('forgot')}
                      >
                        忘记 · 本轮重现 (1)
                      </Button>
                      <Button
                        size="large"
                        icon={<QuestionCircleOutlined />}
                        loading={submitting}
                        onClick={() => void handleOutcome('fuzzy')}
                      >
                        模糊 (2)
                      </Button>
                      <Button
                        size="large"
                        type="primary"
                        icon={<CheckCircleOutlined />}
                        loading={submitting}
                        onClick={() => void handleOutcome('known')}
                      >
                        认识 (3)
                      </Button>
                      <Button
                        size="large"
                        icon={<ThunderboltOutlined />}
                        loading={submitting}
                        onClick={() => void handleOutcome('mastered')}
                      >
                        标熟斩词 (4)
                      </Button>
                    </Space>
                  ) : (
                    <Button
                      size="large"
                      type="primary"
                      onClick={() => setSession((prev) => recordFlashcardOutcome(prev, 'known'))}
                    >
                      下一张（只读自测）
                    </Button>
                  )}
                </div>
              </div>
            )}
          </div>
        </Card>
      )}
    </div>
  )
}
