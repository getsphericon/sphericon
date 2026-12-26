import { afterEach, expect, test, vi } from 'vitest'

import {
  daysBefore,
  formatLocalTime,
  formatZonedDateTime,
  lastDayBefore,
  minutesUntil,
  nextDay,
  startOfDay,
} from './datetime.ts'

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllEnvs()
})

test.each([
  {
    zone: 'the zone given',
    timeZone: 'Asia/Kathmandu',
    text: '08.03.2026 05:45:00 Asia/Kathmandu',
  },
  { zone: "the browser's zone", timeZone: undefined, text: '08.03.2026 09:00:00 Asia/Tokyo' },
])('a zoned date and time names $zone', ({ timeZone, text }) => {
  vi.stubEnv('TZ', 'Asia/Tokyo')
  expect(formatZonedDateTime('2026-03-08T00:00:00Z', 'de-DE', timeZone)).toBe(text)
})

test('days before a day cross month and year ends', () => {
  expect(daysBefore('2026-03-01', 1)).toBe('2026-02-28')
  expect(daysBefore('2026-01-05', 29)).toBe('2025-12-07')
})

test.each(['Europe/Moscow', 'America/New_York', 'UTC'])(
  'a period that ends as the day after its last begins shows that last day in %s',
  (timeZone) => {
    const end = startOfDay(nextDay('2026-03-07'), timeZone)
    expect(lastDayBefore(end, timeZone)).toBe('2026-03-07')
  },
)

test('a period ending within a day of the zone still holds that day', () => {
  const end = startOfDay('2026-03-08', 'Europe/Moscow')
  expect(lastDayBefore(end, 'America/New_York')).toBe('2026-03-07')
})

test('minutes until an instant count down to it and below zero past it', () => {
  vi.useFakeTimers({ now: new Date('2026-03-01T12:00:00Z') })
  expect(minutesUntil('2026-03-01T13:30:00Z')).toBe(90)
  expect(minutesUntil('2026-03-01T11:59:30Z')).toBe(-0.5)
})

test('a local time reads in the locale, and an end of the day as 24:00 on a 24-hour clock', () => {
  expect([
    formatLocalTime('08:30', 'en-US'),
    formatLocalTime('08:30', 'de-DE'),
    formatLocalTime('00:00', 'de-DE'),
    formatLocalTime('00:00', 'de-DE', true),
    formatLocalTime('00:00', 'en-US', true),
  ]).toEqual(['8:30 AM', '08:30', '00:00', '24:00', '12:00 AM'])
})
