import type { BroadcastSchedule } from '../generated/site/types.gen.ts'

// scheduleStart is the moment a Broadcast's schedule first sends at (ADR 0157): the instant of a
// moment, and the start of the span of a local time, when it reaches the first time zone.
export const scheduleStart = (schedule: BroadcastSchedule): string =>
  schedule.kind === 'moment' ? schedule.at : schedule.startsAt

const HOUR_MS = 3_600_000

// localTimeSpan is when a local time of day on a date starts and ends being reached around the
// world (ADR 0157): the time read in UTC+14, the first time zone to reach it, and in UTC-12, the
// last. The server's span is the same two fixed offsets, which the Schedule dialog shows before it
// asks, as the console cannot read the answer until the Broadcast is scheduled.
export function localTimeSpan(date: string, time: string): { startsAt: string; endsAt: string } {
  const [year = 0, month = 1, day = 1] = date.split('-').map(Number)
  const [hours = 0, minutes = 0] = time.split(':').map(Number)
  const wall = Date.UTC(year, month - 1, day, hours, minutes)
  return {
    startsAt: new Date(wall - 14 * HOUR_MS).toISOString(),
    endsAt: new Date(wall + 12 * HOUR_MS).toISOString(),
  }
}
