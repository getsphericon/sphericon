import { Group, NumberInput, Stack, Text } from '@mantine/core'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'
import { useTranslation } from 'react-i18next'

import { OrderCountTestInput as zOrderCountTestInput } from '../../generated/site-orval/forms.ts'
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
  const context: ValueEditorContext = props.context
  const change = (next: Partial<typeof count>) =>
    props.handleOnChange(eventCountOf({ ...count, ...next }))
  const errors = ruleErrors(props.validation, ['test.times', 'test.withinDays', 'test.line'])
  return (
    <Stack gap={4}>
      <Group gap="xs" wrap="nowrap">
        <NumberInput
          size="xs"
          w={NUMBER_WIDTH}
          hideControls
          aria-label={t(($) => $.segments.orderCountLabel)}
          placeholder={t(($) => $.segments.orderCountLabel)}
          {...leastTimes}
          allowDecimal={false}
          allowNegative={false}
          value={count.times ?? ''}
          error={errors.at('test.times')}
          onChange={(input) => change({ times: typed(input) })}
        />
        <Text size="xs" c="dimmed">
          {t(($) => $.segments.orderCountUnit, { count: count.times ?? 0 })}
        </Text>
        <WindowInput
          least={leastDays}
          days={count.withinDays}
          error={errors.at('test.withinDays')}
          onChange={(days) => change({ withinDays: days })}
        />
        <LineFilterButton
          context={context}
          errors={errors.under('test.line')}
          filter={count.filter}
          onChange={(filter) => change({ filter })}
        />
      </Group>
      <ErrorLine message={errors.rest} />
    </Stack>
  )
}
