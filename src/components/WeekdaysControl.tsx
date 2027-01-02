import { Chip, Group, Input } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useBoundField } from '../forms/useBoundField.ts'
import { Weekday as zWeekday } from '../generated/site-orval/forms.ts'
import type { Weekday } from '../generated/site-orval/models.ts'
import { weekdayName } from '../utils/datetime.ts'

// The days of the week in the contract's order, Monday first.
const WEEKDAYS = zWeekday.options

// Days of the week to choose from (a Wait until's, a Broadcast series'), a Chip group bound to the
// form's field through useBoundField.
export function WeekdaysControl({ label, description }: { label: string; description?: string }) {
  const { i18n } = useTranslation()
  const { field, error } = useBoundField<Weekday[]>()
  return (
    <Input.Wrapper withBlockChildren label={label} description={description} error={error}>
      <Chip.Group
        multiple
        value={field.state.value}
        // Held in the week's order, whatever order they were chosen in.
        onChange={(picked) => field.handleChange(WEEKDAYS.filter((day) => picked.includes(day)))}
      >
        <Group gap="xs" mt={4}>
          {WEEKDAYS.map((day) => (
            <Chip key={day} value={day} size="xs">
              {weekdayName(day, i18n.language)}
            </Chip>
          ))}
        </Group>
      </Chip.Group>
    </Input.Wrapper>
  )
}
