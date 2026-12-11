import { Group, NumberInput, Text } from '@mantine/core'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'
import { useTranslation } from 'react-i18next'

import { zOrderCountTestInput } from '../../generated/site/zod.gen.ts'
import type { ConditionDraft } from './condition.ts'
import { eventCount, eventCountOf } from './condition.ts'
import { LineFilterButton } from './LineFilterButton.tsx'
import type { ValueEditorContext } from './valueEditorContext.ts'

// The least count and window the contract takes, as the inputs' min.
function least(min: number | null): { min?: number } {
  return min === null ? {} : { min }
}
const leastTimes = least(zOrderCountTestInput.shape.times.minValue)
const leastDays = least(zOrderCountTestInput.shape.withinDays.unwrap().minValue)

// A count or a window holds a few digits: the inputs keep to them, so the units sit beside.
const NUMBER_WIDTH = 72

// A typed number, or nothing for a cleared input.
function typed(input: unknown): number | undefined {
  return typeof input === 'number' ? input : undefined
}

// OrderCountEditor is the value editor of the number of Orders (ADR 0162): the bound, and the window
// in days back from now, blank for all time. The row reads as a phrase: "[at least] 2 Orders in the
// last 90 days". A blank bound stays blank and is marked required.
export function OrderCountEditor(props: MantineValueEditorProps) {
  const { t } = useTranslation()
  const count = eventCount(props.value)
  const context: ValueEditorContext = props.context ?? {}
  const change = (times?: number, withinDays?: number, filter?: ConditionDraft) =>
    props.handleOnChange(eventCountOf(times, withinDays, filter))
  return (
    <Group gap="xs" wrap="nowrap">
      <NumberInput
        w={NUMBER_WIDTH}
        hideControls
        aria-label={t(($) => $.segments.orderCountLabel)}
        placeholder={t(($) => $.segments.orderCountLabel)}
        {...leastTimes}
        allowDecimal={false}
        allowNegative={false}
        value={count.times ?? ''}
        error={count.times === undefined ? t(($) => $.validation.required) : undefined}
        onChange={(input) => change(typed(input), count.withinDays, count.filter)}
      />
      <Text size="sm" c="dimmed">
        {t(($) => $.segments.orderCountUnit, { count: count.times ?? 0 })}
      </Text>
      <Text size="sm" c="dimmed">
        {t(($) => $.segments.eventWindowLead)}
      </Text>
      <NumberInput
        w={NUMBER_WIDTH}
        hideControls
        aria-label={t(($) => $.segments.eventWindowLabel)}
        placeholder={t(($) => $.segments.eventWindowEver)}
        {...leastDays}
        allowDecimal={false}
        allowNegative={false}
        value={count.withinDays ?? ''}
        onChange={(input) => change(count.times, typed(input), count.filter)}
      />
      <Text size="sm" c="dimmed">
        {t(($) => $.segments.eventWindowDays, { count: count.withinDays ?? 0 })}
      </Text>
      <LineFilterButton
        context={context}
        filter={count.filter}
        onChange={(filter) => change(count.times, count.withinDays, filter)}
      />
    </Group>
  )
}
