import type { CalendarAriaLabels } from '@mantine/dates'
import { useTranslation } from 'react-i18next'

// useCalendarLabels names the arrows of a Mantine calendar, which are icons and have no name of their
// own: every date picker takes them as its `ariaLabels`.
export function useCalendarLabels(): CalendarAriaLabels {
  const { t } = useTranslation()
  return {
    nextDecade: t(($) => $.calendar.nextDecade),
    nextMonth: t(($) => $.calendar.nextMonth),
    nextYear: t(($) => $.calendar.nextYear),
    previousDecade: t(($) => $.calendar.previousDecade),
    previousMonth: t(($) => $.calendar.previousMonth),
    previousYear: t(($) => $.calendar.previousYear),
  }
}
