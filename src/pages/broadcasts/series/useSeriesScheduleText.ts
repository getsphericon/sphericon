import { useTranslation } from 'react-i18next'

import { Weekday as zWeekday } from '../../../generated/site-orval/forms.ts'
import type { BroadcastSeriesSchedule } from '../../../generated/site-orval/models.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { weekdayName } from '../../../utils/datetime.ts'
import { formatList } from '../../../utils/list.ts'

// useSeriesScheduleText writes when a series sends (ADR 0135): its days and its time, on the
// Workspace's clock. All seven days read as every day.
export function useSeriesScheduleText() {
  const { t, i18n } = useTranslation()
  const { formatLocalTime } = useFormat()
  return ({ recurrence, localTime, weekdays, dayOfMonth }: BroadcastSeriesSchedule): string => {
    const time = formatLocalTime(localTime)
    if (recurrence === 'monthly') {
      return t(($) => $.broadcastSeries.schedule.monthlyAt, { day: dayOfMonth ?? 1, time })
    }
    if (weekdays.length === zWeekday.options.length) {
      return t(($) => $.broadcastSeries.schedule.dailyAt, { time })
    }
    const days = formatList(weekdays.map((day) => weekdayName(day, i18n.language)))
    return t(($) => $.broadcastSeries.schedule.weeklyAt, { days, time })
  }
}
