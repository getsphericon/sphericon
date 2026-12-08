import { afterEach, expect, test, vi } from 'vitest'

import {
  daysBefore,
  formatLocalTime,
  minutesUntil,
  secondsFromNow,
  weekdayName,
} from './datetime.ts'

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

test('minutes until an instant count down to it and below zero past it', () => {
  vi.useFakeTimers({ now: new Date('2026-03-01T12:00:00Z') })
  expect(minutesUntil('2026-03-01T13:30:00Z')).toBe(90)
  expect(minutesUntil('2026-03-01T11:59:30Z')).toBe(-0.5)
})

test('seconds from now is the instant that many seconds on', () => {
  vi.useFakeTimers({ now: new Date('2026-03-01T12:00:00Z') })
  expect(secondsFromNow(60)).toBe('2026-03-01T12:01:00.000Z')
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
