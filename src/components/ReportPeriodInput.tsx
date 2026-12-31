import { VisuallyHidden } from '@mantine/core'
import { DatePickerInput } from '@mantine/dates'
import type { DatesRangeValue } from '@mantine/dates'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { SiteAnalyticsRange as zSiteAnalyticsRange } from '../generated/site-orval/forms.ts'
import { useCalendarLabels } from '../hooks/useCalendarLabels.ts'
import { dayOf, daysBefore } from '../utils/datetime.ts'
import { RANGE_DAYS } from '../utils/reportPeriod.ts'
import type { ReportPeriod } from '../utils/reportPeriod.ts'
import { workspaceOptions } from '../utils/workspace.ts'

// The longest period a report is read over (ADR 0370).
const MAX_DAYS = 366

// ReportPeriodInput picks the period of a report: a range that ends today, among the presets, or any
// dates of the Workspace's calendar up to today. A range stays a range: opened tomorrow, it ends
// tomorrow, which the same dates picked by hand do not.
export function ReportPeriodInput({
  workspaceId,
  value,
  onChange,
  size = 'xs',
}: {
  workspaceId: string
  value: ReportPeriod
  onChange: (next: ReportPeriod) => void
  size?: 'xs' | 'sm'
}) {
  const calendarLabels = useCalendarLabels()
  const { t } = useTranslation()
  const zone = useQuery(workspaceOptions(workspaceId)).data?.timezone
  const [now] = useState(() => Date.now())
  // The first date, while the last is not picked yet.
  const [first, setFirst] = useState<string | null>(null)
  const today = dayOf(now, zone ?? 'UTC')
  const presets = zSiteAnalyticsRange.options.map((range) => ({
    range,
    label: t(($) => $.analytics.range[range]),
    value: [daysBefore(today, RANGE_DAYS[range] - 1), today] satisfies DatesRangeValue<string>,
  }))
  const shown = 'range' in value ? presets.find(({ range }) => range === value.range) : undefined
  const dates: DatesRangeValue<string> =
    'range' in value ? (shown?.value ?? [null, null]) : [value.from, value.to]
  const latest = first === null ? today : daysBefore(first, 1 - MAX_DAYS)

  const pick = (next: DatesRangeValue<string>) => {
    // A preset hands over its own value, so the same dates picked in the calendar are not taken for it.
    const preset = presets.find((p) => p.value === next)
    const [from, to] = next
    if (preset) {
      onChange({ range: preset.range })
    } else if (from !== null && to !== null) {
      onChange({ from, to })
    }
    setFirst(to === null ? from : null)
  }

  return (
    <DatePickerInput
      ariaLabels={calendarLabels}
      type="range"
      size={size}
      w={220}
      miw={0}
      allowSingleDateInRange
      // The drawer of a narrow screen would keep the first date to itself until its Save, and the
      // dates too far from it could then be picked.
      applyOnSubmit={false}
      valueFormat="L"
      {...(shown && first === null ? { valueFormatter: () => shown.label } : {})}
      // A label, not an aria-label, as the Audit log's period has: the button shows the period.
      label={<VisuallyHidden>{t(($) => $.analytics.period)}</VisuallyHidden>}
      labelProps={{ display: 'block' }}
      presets={presets}
      {...(first === null ? {} : { minDate: daysBefore(first, MAX_DAYS - 1) })}
      maxDate={latest < today ? latest : today}
      value={first === null ? dates : [first, null]}
      onChange={pick}
    />
  )
}
