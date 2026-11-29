import { afterEach, expect, test, vi } from 'vitest'

import { daysBefore, daysFromNow, minutesUntil, secondsFromNow, weekdayName } from './datetime.ts'

afterEach(() => {
  vi.useRealTimers()
})

test('a weekday is named in the language it is given', () => {
  expect(weekdayName('monday', 'en')).toBe('Monday')
  expect(weekdayName('sunday', 'en')).toBe('Sunday')
  expect(weekdayName('monday', 'de')).toBe('Montag')
})

test('days before a day cross month and year ends', () => {
  expect(daysBefore('2026-03-01', 1)).toBe('2026-02-28')
  expect(daysBefore('2026-01-05', 29)).toBe('2025-12-07')
})

test('days from now land on the same time of day, the calendar days on', () => {
  vi.useFakeTimers({ now: new Date(2026, 0, 30, 9, 30) })
  expect(daysFromNow(30)).toBe(new Date(2026, 2, 1, 9, 30).toISOString())
})

test('minutes until an instant count down to it and below zero past it', () => {
  vi.useFakeTimers({ now: new Date('2026-03-01T12:00:00Z') })
  expect(minutesUntil('2026-03-01T13:30:00Z')).toBe(90)
  expect(minutesUntil('2026-03-01T11:59:30Z')).toBe(-0.5)
})

test('seconds from now is the instant that many seconds on', () => {
  vi.useFakeTimers({ now: new Date('2026-03-01T12:00:00Z') })
  expect(secondsFromNow(60)).toBe('2026-03-01T12:01:00.000Z')
})
