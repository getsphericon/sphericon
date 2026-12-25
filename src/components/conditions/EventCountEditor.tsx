import { Group, MultiSelect, NumberInput, Stack, Text } from '@mantine/core'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'
import { useTranslation } from 'react-i18next'

import { EventLeafInput as zEventLeafInput } from '../../generated/site-orval/forms.ts'
import type { ChannelStateChannel } from '../../generated/site-orval/models.ts'
import { isOneOf } from '../../utils/oneOf.ts'
import { isCountSystemEvent, systemEventChannels } from '../../utils/systemEvents.ts'
import {
  emptyGroup,
  eventCount,
  eventActionOf,
  eventCountOf,
  isCountOperator,
} from './condition.ts'
import { ErrorLine } from './ErrorLine.tsx'
import { FilterDialog } from './FilterDialog.tsx'
import { least, NUMBER_WIDTH, typed } from './numberInput.ts'
import { ruleErrors } from './ruleErrors.ts'
import type { ValueEditorContext } from './valueEditorContext.ts'
import { WindowInput } from './WindowInput.tsx'

// The least count and window the contract takes (atLeast's own floor of one is the server's), as
// the inputs' min.
const leastTimes = least(zEventLeafInput.shape.times.minValue)
const leastDays = least(zEventLeafInput.shape.withinDays.unwrap().minValue)

// EventCountEditor is the value editor of an event field: its count (for atLeast and atMost; a
// preset has its own), its window in days, blank for all time, and the filter of the Events it
// counts, edited in a modal. A blank count stays blank.
export function EventCountEditor(props: MantineValueEditorProps) {
  const { t } = useTranslation()
  const { eventFilterEditor: Editor, workspaceId }: ValueEditorContext = props.context
  const action = eventActionOf(props.field)
  const count = eventCount(props.value)
  const available = isCountSystemEvent(action) ? systemEventChannels(action, 'count') : []
  const channels = count.channels ?? available
  const change = (next: Partial<typeof count>) =>
    props.handleOnChange(eventCountOf({ ...count, ...next }))
  const counts = isCountOperator(props.operator)
  const errors = ruleErrors(props.validation, [
    ...(counts ? ['times'] : []),
    'withinDays',
    'selection',
    ...(Editor === undefined ? [] : ['filter']),
  ])
  const tests = count.filter?.entries.length ?? 0
  const filterTitle = t(($) => $.segments.eventFilterTitle)
  return (
    <Stack gap={4}>
      {/* The row reads as a phrase: "[at least] 3 times in the last 14 days", the units beside the
          numbers, and ∞ where the window is blank. */}
      <Group gap="xs" wrap="nowrap">
        {counts ? (
          <>
            <NumberInput
              size="xs"
              w={NUMBER_WIDTH}
              hideControls
              aria-label={t(($) => $.segments.eventTimesLabel)}
              placeholder={t(($) => $.segments.eventTimesLabel)}
              {...leastTimes}
              allowDecimal={false}
              allowNegative={false}
              value={count.times ?? ''}
              error={errors.at('times')}
              onChange={(input) => change({ times: typed(input) })}
            />
            <Text size="xs" c="dimmed">
              {t(($) => $.segments.eventTimesUnit, { count: count.times ?? 0 })}
            </Text>
          </>
        ) : null}
        <WindowInput
          least={leastDays}
          days={count.withinDays}
          error={errors.at('withinDays')}
          onChange={(days) => change({ withinDays: days })}
        />
        {available.length > 1 ? (
          <MultiSelect
            size="xs"
            aria-label={t(($) => $.segments.eventCountChannels)}
            data={available.map((channel) => ({
              value: channel,
              label: t(($) => $.analytics.channels[channel]),
            }))}
            value={channels}
            error={errors.at('selection')}
            onChange={(picked) =>
              change({
                channels: picked.filter((channel): channel is ChannelStateChannel =>
                  isOneOf(available, channel),
                ),
              })
            }
          />
        ) : null}
        {Editor === undefined ? null : (
          <FilterDialog
            buttonLabel={
              tests === 0
                ? t(($) => $.segments.eventFilterButton)
                : t(($) => $.segments.eventFilterTests, { count: tests })
            }
            title={filterTitle}
            error={errors.at('filter')}
          >
            <Editor
              workspaceId={workspaceId}
              label={filterTitle}
              action={action}
              channels={channels}
              value={count.filter ?? emptyGroup}
              onChange={(filter) => change({ filter })}
              errors={errors.under('filter')}
            />
          </FilterDialog>
        )}
      </Group>
      <ErrorLine message={errors.rest} />
    </Stack>
  )
}
