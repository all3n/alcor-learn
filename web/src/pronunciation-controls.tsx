import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, Button, Card, Flex, Input, Select, Slider, Space, Typography } from 'antd'
import { SoundOutlined, StopOutlined } from '@ant-design/icons'
import { api } from './api/client'
import { useAuth } from './auth'
import { watchBrowserVoices, PronunciationPlayer, validateSpeechText, type PlaybackState, type SpeechPreference } from './pronunciation'

type PronunciationContextValue = { play: (text: string) => void; ready: boolean; state: PlaybackState }
const PronunciationContext = createContext<PronunciationContextValue | null>(null)

export function PronunciationButton({ text, label }: { text: string; label: string }) {
  const context = useContext(PronunciationContext)
  return <Button size="small" type="text" icon={<SoundOutlined />} aria-label={label}
    disabled={!context?.ready || !validateSpeechText(text)}
    loading={context?.state.status === 'loading' && context.state.text === text}
    onClick={() => context?.play(text)}>{label}</Button>
}

export function PronunciationProvider({ code, children }: { code: string; children: ReactNode }) {
  const { activeUser, canWrite } = useAuth()
  const queryClient = useQueryClient()
  const [draft, setDraft] = useState<SpeechPreference>()
  const [voices, setVoices] = useState<SpeechSynthesisVoice[]>([])
  const [sample, setSample] = useState('')
  const [state, setState] = useState<PlaybackState>({ status: 'idle', text: '' })
  const player = useMemo(() => new PronunciationPlayer({
    synthesize: api.synthesizeSpeech,
    audio: (url) => new Audio(url),
    objectURL: (blob) => URL.createObjectURL(blob),
    revokeURL: (url) => URL.revokeObjectURL(url),
    speech: () => typeof window === 'undefined' ? undefined : window.speechSynthesis,
    utterance: (text) => new SpeechSynthesisUtterance(text),
  }, setState), [])
  useEffect(() => () => player.stop(), [player])
  const providers = useQuery({ queryKey: ['speech-providers', activeUser?.id, code], queryFn: () => api.speechProviders(code), retry: false })
  const preference = useQuery({ queryKey: ['speech-preference', activeUser?.id, code], queryFn: () => api.speechPreference(code), retry: false })
  useEffect(() => watchBrowserVoices(window.speechSynthesis, code, setVoices), [code])
  const saved = preference.data
  const base = draft || saved
  const browserOnly = !canWrite
  const providerID = browserOnly ? 'browser' : base?.provider || 'browser'
  const descriptor = providers.data?.find((item) => item.id === providerID)
  const choices = providerID === 'browser'
    ? voices.map((voice) => ({ name: voice.voiceURI, locale: voice.lang, label: `${voice.name} · ${voice.lang}` }))
    : descriptor?.voices || []
  const selectedVoice = choices.find((voice) => voice.name === base?.voice && voice.locale === base?.locale)
  const chosen = selectedVoice || (!base?.voice || browserOnly && base.provider !== 'browser' ? choices[0] : undefined)
  const effective: SpeechPreference = { language_code: code, provider: providerID, locale: chosen?.locale || base?.locale || code, voice: chosen?.name || '', rate: base?.rate || 1 }
  const ready = Boolean(chosen && (providerID === 'browser' || canWrite && descriptor?.available) && preference.isSuccess)
  useEffect(() => { player.stop() }, [player, canWrite, effective.provider, effective.locale, effective.voice, effective.rate, ready])
  const update = (changes: Partial<SpeechPreference>) => { player.stop(); setDraft({ ...effective, ...changes }) }
  const save = useMutation({
    mutationFn: () => api.saveSpeechPreference(code, effective),
    onSuccess: (value) => { queryClient.setQueryData(['speech-preference', activeUser?.id, code], value); setDraft(undefined) },
  })
  const play = (text: string) => { if (ready) void player.play(text, effective) }
  return <PronunciationContext.Provider value={{ play, ready, state }}>
    <Card className="pronunciation-panel" title={<Space><SoundOutlined />发音与听读 · {code}</Space>} extra={<Button onClick={() => { void providers.refetch(); void preference.refetch() }}>刷新渠道</Button>}>
      <div className="pronunciation-fields">
        <label>发音渠道<Select aria-label="发音渠道" disabled={save.isPending} value={providerID} onChange={(provider) => update({ provider, voice: '', locale: code })}
          options={(providers.data || [{ id: 'browser', label: '浏览器语音', available: true }]).map((item) => ({ value: item.id, label: `${item.label}${item.available ? '' : '（不可用）'}`, disabled: browserOnly && item.id !== 'browser' }))} /></label>
        <label>语言 / 音色<Select aria-label="语言与音色" disabled={save.isPending} placeholder="等待可用音色" value={chosen ? JSON.stringify([chosen.name, chosen.locale]) : undefined}
          options={choices.map((voice) => ({ value: JSON.stringify([voice.name, voice.locale]), label: `${voice.label} · ${voice.locale}` }))}
          onChange={(value) => { const [voice, locale] = JSON.parse(value); update({ voice, locale }) }} /></label>
        <label>语速 · {effective.rate.toFixed(1)}×<Slider aria-label="发音语速" disabled={save.isPending} min={0.5} max={2} step={0.1} value={effective.rate} onChange={(rate) => update({ rate })} /></label>
      </div>
      {browserOnly && <Alert type="info" showIcon title="当前为只读视角，仅可使用设备语音试听，不能保存设置或请求云端合成。" />}
      {providerID === 'browser' ? <Typography.Paragraph type="secondary">音色由当前浏览器和系统提供，可能需要联网。无匹配音色时请安装对应语言的系统音色，或切换渠道。</Typography.Paragraph>
        : <Alert type="info" showIcon title="点击播放会将该段文本发送给所选云端渠道，不发送学习者档案。云服务需管理员配置凭据与额度。" />}
      {descriptor && !descriptor.available && providerID !== 'browser' && <Alert type="warning" showIcon title={descriptor.message || '该渠道当前不可用，请选择其他渠道'} />}
      {(!chosen && !providers.isLoading) && <Alert type="warning" title="所选音色不可用或尚未加载，请重新选择语言音色或渠道。" />}
      {(providers.error || preference.error || save.error) && <Alert type="error" showIcon title={(providers.error || preference.error || save.error)?.message} />}
      <Flex gap={8} wrap align="center" className="pronunciation-actions">
        <Input.TextArea aria-label="试听文本" placeholder="输入当前语言的短句试听（最多 500 字符）" value={sample} onChange={(event) => setSample(event.target.value)} autoSize={{ minRows: 1, maxRows: 3 }} />
        <Button icon={<SoundOutlined />} disabled={!ready || !validateSpeechText(sample)} onClick={() => play(sample)}>试听</Button>
        <Button icon={<StopOutlined />} disabled={state.status !== 'loading' && state.status !== 'playing'} onClick={() => player.stop()}>停止</Button>
        <Button disabled={!canWrite || !ready} loading={save.isPending} onClick={() => save.mutate()}>保存本语言设置</Button>
      </Flex>
      {sample.length > 0 && !validateSpeechText(sample) && <Alert type="warning" title="试听文本需为 1–500 个字符，且最多 2000 UTF-8 字节；不会自动截断。" />}
      <div role="status" aria-live="polite">{state.status === 'loading' ? '正在准备发音…' : state.status === 'playing' ? '正在播放，点击词句可重新播放' : state.status === 'error' ? state.error : save.isSuccess && !draft ? '本语言设置已保存' : '点击单词、例句或试听开始播放'}</div>
    </Card>
    {children}
  </PronunciationContext.Provider>
}
