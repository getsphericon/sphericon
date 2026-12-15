import { Button, Group, Modal, NumberInput, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'
import { IconFilter } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { zEventLeafInput } from '../../generated/site/zod.gen.ts'
import {
  emptyGroup,
  eventCount,
  eventActionOf,
  eventCountOf,
  isCountOperator,
} from './condition.ts'
import type { ConditionDraft } from './condition.ts'
import { ErrorLine } from './ErrorLine.tsx'
import { least, NUMBER_WIDTH, typed } from './numberInput.ts'
import { ruleErrors } from './ruleErrors.ts'
import type { ValueEditorContext } from './valueEditorContext.ts'

// The least count and window the contract takes (atLeast's own floor of one is the server's), as
// the inputs' min.
const leastTimes = least(zEventLeafInput.shape.times.minValue)
const leastDays = least(zEventLeafInput.shape.withinDays.unwrap().minValue)

// EventCountEditor is the value editor of an event field: its count (for atLeast and atMost; a
// preset has its own), its window in days, blank for all time, and the filter of the Events it
// counts, edited in a modal. A blank count stays blank.
export function EventCountEditor(props: MantineValueEditorProps) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const context: ValueEditorContext = props.context ?? {}
  const action = eventActionOf(props.field)
  const count = eventCount(props.value)
  const change = (times?: number, withinDays?: number, filter?: ConditionDraft) =>
    props.handleOnChange(eventCountOf(times, withinDays, filter))
  // The editor of the Events' filter and the Workspace it reads, where the builder offers one.
  const filterEditing =
    context.eventFilterEditor === undefined || context.workspaceId === undefined
      ? undefined
      : { Editor: context.eventFilterEditor, workspaceId: context.workspaceId }
  const counts = isCountOperator(props.operator)
  const errors = ruleErrors(props.validation, [
    ...(counts ? ['times'] : []),
    'withinDays',
    ...(filterEditing ? ['filter'] : []),
  ])
  const tests = count.filter?.entries.length ?? 0
  return (
    <Stack gap={4}>
      {/* The row reads as a phrase: "[at least] 3 times in the last 14 days", the units beside the
          numbers, and ∞ where the window is blank. */}
      <Group gap="xs" wrap="nowrap">
        {counts ? (
          <>
            <NumberInput
              w={NUMBER_WIDTH}
              hideControls
              aria-label={t(($) => $.segments.eventTimesLabel)}
              placeholder={t(($) => $.segments.eventTimesLabel)}
              {...leastTimes}
              allowDecimal={false}
              allowNegative={false}
              value={count.times ?? ''}
              error={errors.at('times')}
              onChange={(input) => change(typed(input), count.withinDays, count.filter)}
            />
            <Text size="sm" c="dimmed">
              {t(($) => $.segments.eventTimesUnit, { count: count.times ?? 0 })}
            </Text>
          </>
        ) : null}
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
          error={errors.at('withinDays')}
          onChange={(input) => change(count.times, typed(input), count.filter)}
        />
        <Text size="sm" c="dimmed">
          {t(($) => $.segments.eventWindowDays, { count: count.withinDays ?? 0 })}
        </Text>
        {filterEditing ? (
          <Button variant="subtle" leftSection={<IconFilter size={16} />} onClick={open}>
            {tests === 0
              ? t(($) => $.segments.eventFilterButton)
              : t(($) => $.segments.eventFilterTests, { count: tests })}
          </Button>
        ) : null}
      </Group>
      <ErrorLine message={errors.rest} />
      {/* A filter's error is behind its button until the filter is opened. */}
      {opened ? null : <ErrorLine message={errors.at('filter')} />}
      {filterEditing ? (
        <Modal
          opened={opened}
          onClose={close}
          size="xl"
          title={t(($) => $.segments.eventFilterTitle)}
        >
          <Stack>
            <filterEditing.Editor
              workspaceId={filterEditing.workspaceId}
              label={t(($) => $.segments.eventFilterTitle)}
              action={action}
              value={count.filter ?? emptyGroup}
              onChange={(filter) => change(count.times, count.withinDays, filter)}
              errors={errors.under('filter')}
            />
            <Group justify="flex-end">
              <Button onClick={close}>{t(($) => $.segments.eventFilterDone)}</Button>
            </Group>
          </Stack>
        </Modal>
      ) : null}
    </Stack>
  )
}
