import type { Schema } from './api/client'

export type SpeechPreference = Schema['SpeechPreference']
export type PlaybackState = { status: 'idle' | 'loading' | 'playing' | 'error'; text: string; error?: string }

export function matchesLanguage(locale: string, language: string) {
  const normalized = locale.replaceAll('_', '-').toLowerCase()
  const code = language.replaceAll('_', '-').toLowerCase()
  return code.includes('-') ? normalized === code : normalized.split('-')[0] === code
}

export function validateSpeechText(text: string) {
  return text.trim().length > 0 && [...text].length <= 500 && new TextEncoder().encode(text).length <= 2000
}

export function watchBrowserVoices(speech: SpeechSynthesis | undefined, language: string, changed: (voices: SpeechSynthesisVoice[]) => void) {
  if (!speech) return () => {}
  const refresh = () => changed(speech.getVoices().filter((voice) => matchesLanguage(voice.lang, language)))
  refresh()
  speech.addEventListener('voiceschanged', refresh)
  return () => speech.removeEventListener('voiceschanged', refresh)
}

export type PlaybackEnvironment = {
  synthesize: (input: Schema['SpeechInput'], signal: AbortSignal) => Promise<Blob>
  audio: (url: string) => HTMLAudioElement
  objectURL: (blob: Blob) => string
  revokeURL: (url: string) => void
  speech: () => SpeechSynthesis | undefined
  utterance: (text: string) => SpeechSynthesisUtterance
}

export class PronunciationPlayer {
  private sequence = 0
  private abort?: AbortController
  private audio?: HTMLAudioElement
  private url?: string
  private browserSpeaking = false

  constructor(private environment: PlaybackEnvironment, private changed: (state: PlaybackState) => void) {}

  stop() {
    this.sequence++
    this.abort?.abort()
    this.abort = undefined
    if (this.audio) {
      this.audio.onended = null
      this.audio.onerror = null
      this.audio.pause()
      this.audio.removeAttribute('src')
      this.audio.load()
      this.audio = undefined
    }
    if (this.url) this.environment.revokeURL(this.url)
    this.url = undefined
    if (this.browserSpeaking) this.environment.speech()?.cancel()
    this.browserSpeaking = false
    this.changed({ status: 'idle', text: '' })
  }

  async play(text: string, preference: SpeechPreference) {
    this.stop()
    const current = this.sequence
    const publish = (state: PlaybackState) => { if (current === this.sequence) this.changed(state) }
    const finish = () => { if (current === this.sequence) this.stop() }
    publish({ status: 'loading', text })
    try {
      if (!validateSpeechText(text)) throw new Error('请输入 1–500 字符、最多 2000 UTF-8 字节的文本')
      if (preference.provider === 'browser') {
        const speech = this.environment.speech()
        const voice = speech?.getVoices().find((item) => item.voiceURI === preference.voice && item.lang === preference.locale && matchesLanguage(item.lang, preference.language_code))
        if (!speech || !voice) throw new Error('当前设备尚无所选语言音色，请安装系统音色或选择其他渠道')
        const utterance = this.environment.utterance(text)
        utterance.voice = voice
        utterance.lang = voice.lang
        utterance.rate = preference.rate
        utterance.onstart = () => publish({ status: 'playing', text })
        utterance.onend = finish
        utterance.onerror = () => {
          if (current !== this.sequence) return
          this.stop()
          this.changed({ status: 'error', text, error: '设备语音播放失败，请重试或更换音色' })
        }
        this.browserSpeaking = true
        speech.speak(utterance)
      } else {
        this.abort = new AbortController()
        const blob = await this.environment.synthesize({ ...preference, text }, this.abort.signal)
        if (current !== this.sequence) return
        this.url = this.environment.objectURL(blob)
        const audio = this.environment.audio(this.url)
        this.audio = audio
        audio.onended = finish
        audio.onerror = () => {
          if (current !== this.sequence) return
          this.stop()
          this.changed({ status: 'error', text, error: '音频无法播放，请重试或更换渠道' })
        }
        await audio.play()
        publish({ status: 'playing', text })
      }
    } catch (error) {
      if (current !== this.sequence) return
      this.stop()
      this.changed({ status: 'error', text, error: error instanceof Error ? error.message : '播放失败，请重试' })
    }
  }
}
