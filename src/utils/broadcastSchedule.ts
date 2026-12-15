import type { BroadcastSchedule } from '../generated/site/types.gen.ts'

// scheduleStart is the moment a Broadcast's schedule first sends at (ADR 0157): the instant of a
// moment, and the start of the span of a local time, when it reaches the first time zone. The
// console shows a local time as such with the Schedule dialog's form choice.
export const scheduleStart = (schedule: BroadcastSchedule): string =>
  schedule.kind === 'moment' ? schedule.at : schedule.startsAt
