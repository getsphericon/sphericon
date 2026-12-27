import { expect, test } from 'vitest'

import {
  formatDate,
  formatDateTime,
  formatDay,
  formatLongDate,
  formatRelative,
} from './datetime.ts'
import { formatMoney } from './money.ts'
import { formatPercent } from './percent.ts'

// The Regional format (#1010) is a locale the helpers take as an argument; how a locale writes a
// figure is Intl's, so only the decisions the helpers make around it are checked here.
const AT = '2026-12-31T13:05:09Z'

test('the time zone moves the instant, the locale only writes it', () => {
  expect(formatDateTime(AT, 'de-DE', 'Asia/Tokyo')).toBe('31.12.2026 22:05:09')
  expect(formatDate('2026-12-31T20:00:00Z', 'de-DE', 'Asia/Tokyo')).toBe('01.01.2027')
})

test('a bare calendar day stays that day, whatever the browser’s zone', () => {
  expect(formatLongDate('1990-05-01', 'en-US')).toBe('May 1, 1990')
  expect(formatDate('1990-05-01', 'de-DE')).toBe('01.05.1990')
})

test('a calendar day is not moved by a time zone', () => {
  expect(formatDate('1990-05-01', 'de-DE', 'Pacific/Kiritimati')).toBe('01.05.1990')
  expect(formatDate('1990-05-01', 'de-DE', 'Pacific/Pago_Pago')).toBe('01.05.1990')
  expect(formatDay('2026-12-31', 'en-GB')).toBe('31/12/2026')
})

test('a relative time picks the largest unit it spans, past or future', () => {
  const now = Date.now()
  const hour = 3_600_000

  expect(formatRelative(now, 'en')).toBe('now')
  expect(formatRelative(now + 2 * hour + 60_000, 'en')).toBe('in 2 hours')
  expect(formatRelative(now - 3 * 86_400_000, 'en')).toBe('3 days ago')
  expect(formatRelative(now - 400 * 86_400_000, 'en')).toBe('last year')
})

test('a money amount is read in the main unit, exactly when it is the API’s decimal string', () => {
  expect(formatMoney('1234.50', 'EUR', 'en-US')).toBe('€1,234.50')
  expect(formatMoney('5000', 'JPY', 'en-US')).toBe('¥5,000')
  expect(formatMoney('999999999999999999.99', 'USD', 'en-US')).toBe('$999,999,999,999,999,999.99')
  expect(formatMoney('10000.00', 'HUF', 'en-US')).toBe('HUF\u00a010,000')
  expect(formatMoney(1.0309, 'USD', 'en-US')).toBe('$1.03')
})

test('a percentage keeps up to two decimals, and a change is signed', () => {
  expect(formatPercent(0.1234, 'en-US')).toBe('12.34%')
  expect(formatPercent(0.5, 'en-US', 'exceptZero')).toBe('+50%')
})
