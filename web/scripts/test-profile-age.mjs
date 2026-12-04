import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'

const server = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  server: { middlewareMode: true, hmr: false },
  optimizeDeps: { noDiscovery: true, include: [] },
  appType: 'custom',
})
after(() => server.close())

const {
  calculateAgeFromBirthDate,
  formatBirthDateInput,
  parseBirthDateString,
  resolveProfileAgeState,
} = await server.ssrLoadModule('/src/profile-age.ts')

test('parseBirthDateString validates YYYY-MM-DD and real calendar dates', () => {
  assert.deepEqual(parseBirthDateString('2018-05-12'), { year: 2018, month: 5, day: 12 })
  assert.deepEqual(parseBirthDateString('2020-02-29'), { year: 2020, month: 2, day: 29 })
  for (const bad of [null, undefined, '', '2025-02-29', '2025-13-01', '2025-00-10', '2018/05/12', 'abc']) {
    assert.equal(parseBirthDateString(bad), undefined)
  }
})

test('calculateAgeFromBirthDate handles exact birthdays, leap years, and invalid bounds', () => {
  const march1 = new Date(2026, 2, 1, 12, 0, 0)
  assert.equal(calculateAgeFromBirthDate('2020-03-01', march1), 6)
  assert.equal(calculateAgeFromBirthDate('2018-02-15', march1), 8)
  assert.equal(calculateAgeFromBirthDate('2018-03-02', march1), 7)
  assert.equal(calculateAgeFromBirthDate('2026-03-01', march1), 0)
  assert.equal(calculateAgeFromBirthDate('2020-02-29', new Date(2026, 1, 28, 12, 0, 0)), 5)
  assert.equal(calculateAgeFromBirthDate('2020-02-29', march1), 6)
  assert.equal(calculateAgeFromBirthDate('2026-03-02', march1), undefined)
  assert.equal(calculateAgeFromBirthDate('1880-01-01', march1), undefined)
})

test('formatBirthDateInput and resolveProfileAgeState support dayjs-like objects, strings, and clearing', () => {
  const ref = new Date(2026, 11, 4, 12, 0, 0)
  const dayjsLike = { isValid: () => true, format: () => '2018-05-12' }
  assert.equal(formatBirthDateInput(dayjsLike), '2018-05-12')
  assert.equal(formatBirthDateInput('2018-05-12'), '2018-05-12')
  assert.equal(formatBirthDateInput(null), '')

  assert.deepEqual(resolveProfileAgeState(dayjsLike, ref), {
    birthDate: '2018-05-12',
    hasBirthDate: true,
    computedAge: 8,
  })
  assert.deepEqual(resolveProfileAgeState(null, ref), {
    birthDate: '',
    hasBirthDate: false,
    computedAge: undefined,
  })
  assert.deepEqual(resolveProfileAgeState('2030-01-01', ref), {
    birthDate: '',
    hasBirthDate: false,
    computedAge: undefined,
  })
})
