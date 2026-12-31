import { DataGrid, useDataGridColumnFilter, useDataGridContext } from '@mantine/data-grid'
import { DatePicker } from '@mantine/dates'
import { useDisclosure } from '@mantine/hooks'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { useCalendarLabels } from '../hooks/useCalendarLabels.ts'
import { useFormat, useTimeZone } from '../hooks/useFormat.ts'
import { dayOf, daysBefore, lastDayBefore, nextDay, startOfDay } from '../utils/datetime.ts'

// PeriodChip is the filter chip of a period in days of the User's calendar, picked among the presets
// or by hand in its popover. Cleared, the period is null.
export function PeriodChip({
  label,
  from,
  to,
  onChange,
}: {
  label: string
  from: string | null
  to: string | null
  onChange: (range: [string, string] | null) => void
}) {
  const { t } = useTranslation()
  const timeZone = useTimeZone()
  const { formatDay } = useFormat()
  // The User's today (ADR 0068), whose days the period is read in.
  const [today] = useState(() => dayOf(Date.now(), timeZone))
  const [opened, { toggle, close }] = useDisclosure(false)
  const calendarLabels = useCalendarLabels()
  // The first day, while the last is not picked yet: half a range is no filter, and closing the
  // calendar drops it.
  const [first, setFirst] = useState<string | null>(null)
  const dismiss = () => {
    setFirst(null)
    close()
  }

  return (
    <DataGrid.FilterChip
      label={label}
      value={[...new Set([from, to])]
        .filter((day) => day !== null)
        .map((day) => formatDay(day))
        .join(' – ')}
      onClear={() => {
        onChange(null)
        dismiss()
      }}
      controlProps={{ onClick: toggle }}
      popoverProps={{ opened, onDismiss: dismiss }}
    >
      <DatePicker
        ariaLabels={calendarLabels}
        type="range"
        allowSingleDateInRange
        presets={[
          { value: [today, today], label: t(($) => $.dateFilter.today) },
          { value: [daysBefore(today, 6), today], label: t(($) => $.dateFilter.last7Days) },
          { value: [daysBefore(today, 29), today], label: t(($) => $.dateFilter.last30Days) },
        ]}
        {...(to !== null && { defaultDate: to })}
        value={first === null ? [from, to] : [first, null]}
        onChange={([start, end]) => {
          if (start !== null && end !== null) {
            onChange([start, end])
            dismiss()
          } else {
            setFirst(start)
          }
        }}
      />
    </DataGrid.FilterChip>
  )
}

// GridPeriodFilter is the period of a list's two date filters, `afterColumn` and `beforeColumn`, named
// as the list's query names them. Their values are instants: the first day's start in the User's time
// zone, and the start of the day after the last. Each needs a column of its id with a `filterFn`.
export function GridPeriodFilter({
  label,
  afterColumn,
  beforeColumn,
}: {
  label: string
  afterColumn: string
  beforeColumn: string
}) {
  const { table } = useDataGridContext()
  const timeZone = useTimeZone()
  const after = table.getColumn(afterColumn)?.getFilterValue()
  const before = table.getColumn(beforeColumn)?.getFilterValue()

  return (
    <PeriodChip
      label={label}
      from={typeof after === 'string' ? dayOf(after, timeZone) : null}
      to={typeof before === 'string' ? lastDayBefore(before, timeZone) : null}
      onChange={(range) =>
        table.setColumnFilters((filters) => [
          ...filters.filter(({ id }) => id !== afterColumn && id !== beforeColumn),
          ...(range === null
            ? []
            : [
                { id: afterColumn, value: startOfDay(range[0], timeZone) },
                { id: beforeColumn, value: startOfDay(nextDay(range[1]), timeZone) },
              ]),
        ])
      }
    />
  )
}

// DayChip is the filter chip of one day, picked in its popover. A list that always shows some day
// passes no `onClear` while it shows its default.
export function DayChip({
  label,
  day,
  onChange,
  onClear,
}: {
  label: string
  day: string | null
  onChange: (day: string) => void
  onClear?: (() => void) | undefined
}) {
  const { formatDay } = useFormat()
  const [opened, { toggle, close }] = useDisclosure(false)
  const calendarLabels = useCalendarLabels()

  return (
    <DataGrid.FilterChip
      label={label}
      value={day === null ? undefined : formatDay(day)}
      {...(onClear && { onClear })}
      controlProps={{ onClick: toggle }}
      popoverProps={{ opened, onDismiss: close }}
    >
      <DatePicker
        ariaLabels={calendarLabels}
        {...(day !== null && { defaultDate: day })}
        value={day}
        onChange={(next) => {
          if (next !== null) {
            onChange(next)
          }
          close()
        }}
      />
    </DataGrid.FilterChip>
  )
}

// GridSinceFilter is a list's "since a day" filter: its column's value is the instant the day
// starts at in the User's time zone. The column's header names the chip.
export function GridSinceFilter({ column }: { column: string }) {
  const timeZone = useTimeZone()
  const { label, value, setValue, clear } = useDataGridColumnFilter<string>(column)

  return (
    <DayChip
      label={label}
      day={value === undefined ? null : dayOf(value, timeZone)}
      onChange={(day) => setValue(startOfDay(day, timeZone))}
      onClear={clear}
    />
  )
}
