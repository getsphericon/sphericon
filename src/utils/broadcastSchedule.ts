import type { BroadcastSchedule, BroadcastSendState } from '../generated/site-orval/models.ts'

// scheduleStart is the moment a Broadcast's schedule first sends at (ADR 0157): the instant of a
// moment, and the start of the span of a local time, when it reaches the first time zone.
export const scheduleStart = (schedule: BroadcastSchedule): string =>
  schedule.kind === 'moment' ? schedule.at : schedule.startsAt

// Which schedules a Broadcast's row shows in each state.
const SHOWN: Record<BroadcastSendState, 'any' | 'localTime' | 'none'> = {
  draft: 'none',
  scheduled: 'any',
  sending: 'localTime',
  sent: 'none',
  failed: 'none',
  cancelled: 'none',
}

// shownSchedule is the schedule a Broadcast's row shows beside its state: the one it waits for while
// it is scheduled, and a local time while it sends as well, as each Recipient is sent at its own
// time throughout the span (ADR 0157). A moment that has come is the send itself, which the state says.
export function shownSchedule(
  sendState: BroadcastSendState,
  schedule: BroadcastSchedule | null,
): BroadcastSchedule | null {
  const shown = SHOWN[sendState]
  return shown === 'any' || (shown === 'localTime' && schedule?.kind === 'localTime')
    ? schedule
    : null
}
