import { useTranslation } from 'react-i18next'

import type { BroadcastSchedule } from '../generated/site-orval/models.ts'
import { useFormat } from './useFormat.ts'

// useScheduleText writes when a Broadcast goes out (ADR 0157): a moment as the instant in the User's
// zone, a local time as "date, time recipient's local time", the time of day in each Recipient's own
// zone, so no zone is named.
export function useScheduleText() {
  const { t } = useTranslation()
  const { formatDate, formatDateTime, formatLocalTime } = useFormat()
  const localTimeText = (date: string, time: string) =>
    t(($) => $.broadcasts.scheduleLocalTime, {
      date: formatDate(date),
      time: formatLocalTime(time),
    })
  return {
    localTimeText,
    scheduleText: (schedule: BroadcastSchedule) =>
      schedule.kind === 'moment'
        ? formatDateTime(schedule.at)
        : localTimeText(schedule.date, schedule.time),
  }
}
