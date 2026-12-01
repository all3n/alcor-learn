import { after, test } from 'node:test'
import assert from 'node:assert/strict'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'
import React from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

const server = await createServer({ root: fileURLToPath(new URL('../', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' })
after(() => server.close())
const { PronunciationPlayer, matchesLanguage, validateSpeechText, watchBrowserVoices } = await server.ssrLoadModule('/src/pronunciation.ts')
const preference = { language_code: 'en', provider: 'google', locale: 'en-US', voice: 'test', rate: 1 }
const deferred = () => { let resolve; let reject; const promise = new Promise((done, fail) => { resolve = done; reject = fail }); return { promise, resolve, reject } }

function harness(synthesize = async () => new Blob(['ID3fixture'], { type: 'audio/mpeg' })) {
  const states = [], revoked = [], audios = [], utterances = []
  const speech = { getVoices: () => [{ voiceURI: 'device-en', lang: 'en-US' }, { voiceURI: 'device-ru', lang: 'ru-RU' }], speak: (utterance) => utterances.push(utterance), cancel: () => { speech.cancelled++ }, cancelled: 0 }
  const environment = {
    synthesize, objectURL: () => `blob:test-${audios.length}`, revokeURL: (url) => revoked.push(url),
    audio: (url) => { const audio = { url, play: async () => {}, pause() { this.paused = true }, removeAttribute() {}, load() {} }; audios.push(audio); return audio },
    speech: () => speech, utterance: (text) => ({ text }),
  }
  const player = new PronunciationPlayer(environment, (state) => states.push(state))
  return { player, states, revoked, audios, utterances, speech, environment }
}

test('language matching respects region and text limits count Unicode and bytes', () => {
  assert.equal(matchesLanguage('en_US', 'en'), true)
  assert.equal(matchesLanguage('en-US', 'en-GB'), false)
  assert.equal(matchesLanguage('ru-RU', 'en'), false)
  assert.equal(validateSpeechText(' '), false)
  assert.equal(validateSpeechText('🙂'.repeat(500)), true)
  assert.equal(validateSpeechText('🙂'.repeat(501)), false)
})

test('stop and new playback abort previous requests and discard late results', async () => {
  const pending = deferred()
  const signals = []
  const harnessed = harness((input, signal) => { signals.push(signal); return input.text === 'old' ? pending.promise : Promise.resolve(new Blob(['new'])) })
  const old = harnessed.player.play('old', preference)
  await harnessed.player.play('new', preference)
  assert.equal(signals[0].aborted, true)
  pending.resolve(new Blob(['old']))
  await old
  assert.equal(harnessed.audios.length, 1)
  assert.equal(harnessed.states.at(-1).text, 'new')
  harnessed.player.stop()
  assert.equal(harnessed.audios[0].paused, true)
  assert.deepEqual(harnessed.revoked, ['blob:test-0'])
  assert.equal(harnessed.states.at(-1).status, 'idle')
})

test('audio ended and rejected playback release resources; stale play promise cannot change state', async () => {
  const harnessed = harness()
  await harnessed.player.play('hello', preference)
  harnessed.audios[0].onended()
  assert.equal(harnessed.revoked.length, 1)
  const pending = deferred()
  const original = harnessed.environment.audio
  harnessed.environment.audio = (url) => { const audio = original(url); audio.play = () => pending.promise; return audio }
  const playing = harnessed.player.play('late', preference)
  await new Promise((resolve) => setImmediate(resolve))
  harnessed.player.stop()
  pending.reject(new Error('blocked'))
  await playing
  assert.equal(harnessed.states.at(-1).status, 'idle')
  harnessed.environment.audio = (url) => { const audio = original(url); audio.play = async () => { throw new Error('Playback denied') }; return audio }
  await harnessed.player.play('retry', preference)
  assert.equal(harnessed.states.at(-1).error, 'Playback denied')
  assert.equal(harnessed.revoked.length, 3)
})

test('browser voice must match requested language; stop cancels utterance and ignores old events', async () => {
  const harnessed = harness()
  await harnessed.player.play('hello', { ...preference, provider: 'browser', voice: 'device-ru' })
  assert.equal(harnessed.utterances.length, 0)
  assert.equal(harnessed.states.at(-1).status, 'error')
  await harnessed.player.play('hello', { ...preference, provider: 'browser', voice: 'device-en' })
  const utterance = harnessed.utterances[0]
  utterance.onstart()
  assert.equal(harnessed.states.at(-1).status, 'playing')
  harnessed.player.stop()
  utterance.onerror()
  utterance.onstart()
  assert.equal(harnessed.speech.cancelled, 1)
  assert.equal(harnessed.states.at(-1).status, 'idle')
})

test('provider failure surfaces error without attempting another provider', async () => {
  let calls = 0
  const harnessed = harness(async () => { calls++; throw new Error('Channel unavailable') })
  await harnessed.player.play('hello', preference)
  assert.equal(calls, 1)
  assert.equal(harnessed.states.at(-1).error, 'Channel unavailable')
  assert.equal(harnessed.audios.length, 0)
})

test('asynchronously arriving device voices refresh matching choices and unsubscribe on language switch', () => {
  let voices = [], listener, current
  const speech = {
    getVoices: () => voices,
    addEventListener: (name, callback) => { assert.equal(name, 'voiceschanged'); listener = callback },
    removeEventListener: (name, callback) => { assert.equal(name, 'voiceschanged'); assert.equal(callback, listener); listener = undefined },
  }
  const cleanup = watchBrowserVoices(speech, 'en', (value) => { current = value })
  assert.deepEqual(current, [])
  voices = [{ lang: 'en-US' }, { lang: 'ru-RU' }, { lang: 'en-GB' }]
  listener()
  assert.deepEqual(current, [{ lang: 'en-US' }, { lang: 'en-GB' }])
  cleanup()
  assert.equal(listener, undefined)
  const cleanupRussian = watchBrowserVoices(speech, 'ru', (value) => { current = value })
  assert.deepEqual(current, [{ lang: 'ru-RU' }])
  cleanupRussian()
})

test('binary API preserves auth, learner perspective, abort signal and JSON errors', async () => {
  const { api, ApiError } = await server.ssrLoadModule('/src/api/client.ts')
  const originalFetch = globalThis.fetch
  const originalStorage = globalThis.sessionStorage
  globalThis.sessionStorage = { getItem: (key) => key === 'alcor.access_token' ? 'fixture-token' : '42', removeItem() {} }
  const abort = new AbortController()
  try {
    globalThis.fetch = async (url, options) => {
      assert.equal(url, '/api/v1/speech/synthesize')
      assert.equal(options.headers.Authorization, 'Bearer fixture-token')
      assert.equal(options.headers['X-Act-As-User'], '42')
      assert.equal(options.signal, abort.signal)
      return new Response('ID3fixture', { headers: { 'Content-Type': 'audio/mpeg' } })
    }
    const blob = await api.synthesizeSpeech({ ...preference, text: 'hello' }, abort.signal)
    assert.equal(await blob.text(), 'ID3fixture')
    globalThis.fetch = async () => new Response(JSON.stringify({ error: { code: 'forbidden', message: '只读权限' } }), { status: 403 })
    await assert.rejects(api.synthesizeSpeech({ ...preference, text: 'hello' }, abort.signal), (error) => error instanceof ApiError && error.message === '只读权限')
  } finally { globalThis.fetch = originalFetch; globalThis.sessionStorage = originalStorage }
})

test('uninitialized playback controls are safely disabled in server rendering', async () => {
  const { PronunciationButton } = await server.ssrLoadModule('/src/pronunciation-controls.tsx')
  const html = renderToStaticMarkup(React.createElement(PronunciationButton, { text: 'hello', label: '朗读 hello' }))
  assert.match(html, /disabled=""/)
  assert.match(html, /aria-label="朗读 hello"/)
})
