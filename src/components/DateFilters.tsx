import { VisuallyHidden } from '@mantine/core'
import { DataGrid, useDataGridColumnFilter, useDataGridContext } from '@mantine/data-grid'
import { DatePicker, DatePickerInput } from '@mantine/dates'
import type { DatesRangeValue } from '@mantine/dates'
import { useDisclosure } from '@mantine/hooks'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { useFormat, useTimeZone } from '../hooks/useFormat.ts'
import { dayOf, daysBefore, lastDayBefore, nextDay, startOfDay } from '../utils/datetime.ts'

// The User's today (ADR 0068), whose days a period is read in, and the periods offered beside the
// calendar.
function usePeriodPresets() {
  const { t } = useTranslation()
  const timeZone = useTimeZone()
  const [today] = useState(() => dayOf(Date.now(), timeZone))
  const presets: { value: [string, string]; label: string }[] = [
    { value: [today, today], label: t(($) => $.dateFilter.today) },
    { value: [daysBefore(today, 6), today], label: t(($) => $.dateFilter.last7Days) },
    { value: [daysBefore(today, 29), today], label: t(($) => $.dateFilter.last30Days) },
  ]
  return presets
}

// PeriodInput picks a range of days of the User's calendar, among the presets or by hand, above a
// feed that is not a grid.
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
  const presets = usePeriodPresets()

  return (
    <DatePickerInput
      // Not the grid toolbar's size: the picker hands its size to its calendar too, which has none by
      // that name. xs is the nearest Mantine size.
      size="xs"
      miw={0}
      clearable
      valueFormat="L"
      // The label is inline-block, so even with its text hidden it holds a line above the input; as a
      // block with nothing in flow it takes none, and the input sits level with the toolbar's others.
      labelProps={{ display: 'block' }}
      w={200}
      type="range"
      allowSingleDateInRange
      // A label, not an aria-label: the button shows the period chosen (or "Any time"), and a name
      // set with aria-label that leaves that text out would differ from what a voice user reads.
      label={<VisuallyHidden>{label}</VisuallyHidden>}
      placeholder={t(($) => $.dateFilter.anyTime)}
      presets={presets}
      value={range}
      onChange={onChange}
    />
  )
}

// GridPeriodFilter is the period of a list's `createdAfter` and `createdBefore` filters, which are
// instants: the first day's start in the User's time zone, and the start of the day after the last.
// Each needs a column of its id with a `filterFn`. A chip like the toolbar's other filters, with the
// calendar in its popover.
export function GridPeriodFilter({ label }: { label: string }) {
  const { table } = useDataGridContext()
  const timeZone = useTimeZone()
  const { formatDay } = useFormat()
  const presets = usePeriodPresets()
  const [opened, { toggle, close }] = useDisclosure(false)
  const after = table.getColumn('createdAfter')?.getFilterValue()
  const before = table.getColumn('createdBefore')?.getFilterValue()
  const from = typeof after === 'string' ? dayOf(after, timeZone) : null
  const to = typeof before === 'string' ? lastDayBefore(before, timeZone) : null
  // The first day, while the last is not picked yet: half a range is no filter, and closing the
  // calendar drops it.
  const [first, setFirst] = useState<string | null>(null)
  const dismiss = () => {
    setFirst(null)
    close()
  }

  const apply = (range: [string, string] | null) => {
    table.setColumnFilters((filters) => [
      ...filters.filter(({ id }) => id !== 'createdAfter' && id !== 'createdBefore'),
      ...(range === null
        ? []
        : [
            { id: 'createdAfter', value: startOfDay(range[0], timeZone) },
            { id: 'createdBefore', value: startOfDay(nextDay(range[1]), timeZone) },
          ]),
    ])
    dismiss()
  }

  return (
    <DataGrid.FilterChip
      label={label}
      value={[...new Set([from, to])]
        .filter((day) => day !== null)
        .map((day) => formatDay(day))
        .join(' – ')}
      onClear={() => apply(null)}
      controlProps={{ onClick: toggle }}
      popoverProps={{ opened, onDismiss: dismiss }}
    >
      <DatePicker
        type="range"
        allowSingleDateInRange
        presets={presets}
        {...(to !== null && { defaultDate: to })}
        value={first === null ? [from, to] : [first, null]}
        onChange={([start, end]) => {
          if (start !== null && end !== null) {
            apply([start, end])
          } else {
            setFirst(start)
          }
        }}
      />
    </DataGrid.FilterChip>
  )
}

// GridSinceFilter is a list's "since a day" filter: its column's value is the instant the day
// starts at in the User's time zone. The column's header names the chip.
export function GridSinceFilter({ column }: { column: string }) {
  const timeZone = useTimeZone()
  const { formatDay } = useFormat()
  const { label, value, setValue, clear } = useDataGridColumnFilter<string>(column)
  const [opened, { toggle, close }] = useDisclosure(false)
  const day = value === undefined ? null : dayOf(value, timeZone)

  return (
    <DataGrid.FilterChip
      label={label}
      value={day === null ? undefined : formatDay(day)}
      onClear={clear}
      controlProps={{ onClick: toggle }}
      popoverProps={{ opened, onDismiss: close }}
    >
      <DatePicker
        {...(day !== null && { defaultDate: day })}
        value={day}
        onChange={(next) => {
          setValue(next === null ? undefined : startOfDay(next, timeZone))
          close()
        }}
      />
    </DataGrid.FilterChip>
  )
}
