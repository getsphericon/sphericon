import { VisuallyHidden } from '@mantine/core'
import { useDataGridContext } from '@mantine/data-grid'
import { DatePickerInput } from '@mantine/dates'
import type { DatesRangeValue } from '@mantine/dates'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { useFormat, useTimeZone } from '../hooks/useFormat.ts'
import { dayOf, daysBefore, lastDayBefore, nextDay, startOfDay } from '../utils/datetime.ts'

// Both pickers stand in a table's toolbar. Not the grid toolbar's size: the picker hands its size
// to its calendar too, which has none by that name. xs is the nearest Mantine size.
const TOOLBAR_PICKER = {
  size: 'xs',
  miw: 0,
  clearable: true,
  valueFormat: 'L',
  // The label is inline-block, so even with its text hidden it holds a line above the input; as a
  // block with nothing in flow it takes none, and the input sits level with the toolbar's others.
  labelProps: { display: 'block' },
} as const

// PeriodInput picks a range of days of the User's calendar, among the presets or by hand.
export function PeriodInput({
  label,
  range,
  onChange,
}: {
  label: string
  range: DatesRangeValue<string>
  onChange: (next: DatesRangeValue<string>) => void
}) {
  const { t } = useTranslation()
  const timeZone = useTimeZone()
  // The User's today (ADR 0068), whose days the period is read in.
  const [today] = useState(() => dayOf(Date.now(), timeZone))

  return (
    <DatePickerInput
      {...TOOLBAR_PICKER}
      w={200}
      type="range"
      allowSingleDateInRange
      // A label, not an aria-label: the button shows the period chosen (or "Any time"), and a name
      // set with aria-label that leaves that text out would differ from what a voice user reads.
      label={<VisuallyHidden>{label}</VisuallyHidden>}
      placeholder={t(($) => $.dateFilter.anyTime)}
      presets={[
        { value: [today, today], label: t(($) => $.dateFilter.today) },
        { value: [daysBefore(today, 6), today], label: t(($) => $.dateFilter.last7Days) },
        { value: [daysBefore(today, 29), today], label: t(($) => $.dateFilter.last30Days) },
      ]}
      value={range}
      onChange={onChange}
    />
  )
}

// GridPeriodFilter is the period of a list's `createdAfter` and `createdBefore` filters, which are
// instants: the first day's start in the User's time zone, and the start of the day after the last.
// Each needs a column of its id with a `filterFn`.
export function GridPeriodFilter({ label }: { label: string }) {
  const { table } = useDataGridContext()
  const timeZone = useTimeZone()
  const after = table.getColumn('createdAfter')?.getFilterValue()
  const before = table.getColumn('createdBefore')?.getFilterValue()
  // The first day, while the last is not picked yet: half a range is no filter.
  const [first, setFirst] = useState<string | null>(null)
  const applied: DatesRangeValue<string> = [
    typeof after === 'string' ? dayOf(after, timeZone) : null,
    typeof before === 'string' ? lastDayBefore(before, timeZone) : null,
  ]

  const pick = ([from, to]: DatesRangeValue<string>) => {
    const half = from !== null && to === null
    setFirst(half ? from : null)
    // The picker empties a half-picked range when it closes: the period applied stays.
    if (half || (from === null && first !== null)) {
      return
    }
    table.setColumnFilters((filters) => [
      ...filters.filter(({ id }) => id !== 'createdAfter' && id !== 'createdBefore'),
      ...(from === null || to === null
        ? []
        : [
            { id: 'createdAfter', value: startOfDay(from, timeZone) },
            { id: 'createdBefore', value: startOfDay(nextDay(to), timeZone) },
          ]),
    ])
  }

  return (
    <PeriodInput label={label} range={first === null ? applied : [first, null]} onChange={pick} />
  )
}

// GridSinceFilter is a list's "since a day" filter: its column's value is the instant the day
// starts at in the User's time zone.
export function GridSinceFilter({ column, label }: { column: string; label: string }) {
  const { t } = useTranslation()
  const { table } = useDataGridContext()
  const timeZone = useTimeZone()
  const { formatDay } = useFormat()
  const since = table.getColumn(column)?.getFilterValue()
  const day = typeof since === 'string' ? dayOf(since, timeZone) : null

  return (
    <DatePickerInput
      {...TOOLBAR_PICKER}
      w={220}
      label={<VisuallyHidden>{label}</VisuallyHidden>}
      placeholder={label}
      // The button says which date it holds, which the date alone does not.
      {...(day === null
        ? {}
        : {
            valueFormatter: () =>
              t(($) => $.dateFilter.since, { filter: label, day: formatDay(day) }),
          })}
      value={day}
      onChange={(next) =>
        table
          .getColumn(column)
          ?.setFilterValue(next === null ? undefined : startOfDay(next, timeZone))
      }
    />
  )
}
