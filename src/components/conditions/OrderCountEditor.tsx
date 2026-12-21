import { Group, NumberInput, Stack, Text } from '@mantine/core'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'
import { useTranslation } from 'react-i18next'

import { OrderCountTestInput as zOrderCountTestInput } from '../../generated/site-orval/forms.ts'
import type { ConditionDraft } from './condition.ts'
import { eventCount, eventCountOf } from './condition.ts'
import { ErrorLine } from './ErrorLine.tsx'
import { LineFilterButton } from './LineFilterButton.tsx'
import { least, NUMBER_WIDTH, typed } from './numberInput.ts'
import { ruleErrors } from './ruleErrors.ts'
import type { ValueEditorContext } from './valueEditorContext.ts'
import { WindowInput } from './WindowInput.tsx'

const leastTimes = least(zOrderCountTestInput.shape.times.minValue)
const leastDays = least(zOrderCountTestInput.shape.withinDays.unwrap().minValue)

// OrderCountEditor is the value editor of the number of Orders (ADR 0162): the bound, and the window
// in days back from now, blank for all time. The row reads as a phrase: "[at least] 2 Orders in the
// last 90 days". A blank bound stays blank.
export function OrderCountEditor(props: MantineValueEditorProps) {
  const { t } = useTranslation()
  const count = eventCount(props.value)
  const context: ValueEditorContext = props.context ?? {}
  const change = (times?: number, withinDays?: number, filter?: ConditionDraft) =>
    props.handleOnChange(eventCountOf({ times, withinDays, filter }))
  const errors = ruleErrors(props.validation, ['test.times', 'test.withinDays', 'test.line'])
  return (
    <Stack gap={4}>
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
          error={errors.at('test.times')}
          onChange={(input) => change(typed(input), count.withinDays, count.filter)}
        />
        <Text size="sm" c="dimmed">
          {t(($) => $.segments.orderCountUnit, { count: count.times ?? 0 })}
        </Text>
        <WindowInput
          least={leastDays}
          days={count.withinDays}
          error={errors.at('test.withinDays')}
          onChange={(days) => change(count.times, days, count.filter)}
        />
        <LineFilterButton
          context={context}
          errors={errors.under('test.line')}
          filter={count.filter}
          onChange={(filter) => change(count.times, count.withinDays, filter)}
        />
      </Group>
      <ErrorLine message={errors.rest} />
    </Stack>
  )
}
