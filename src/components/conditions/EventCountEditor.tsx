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
  reachesPastKept,
} from './condition.ts'
import type { ConditionDraft } from './condition.ts'
import type { ValueEditorContext } from './valueEditorContext.ts'

// The least count and window the contract takes (atLeast's own floor of one is the server's), as
// the inputs' min.
function least(min: number | null): { min?: number } {
  return min === null ? {} : { min }
}
const leastTimes = least(zEventLeafInput.shape.times.minValue)
const leastDays = least(zEventLeafInput.shape.withinDays.unwrap().minValue)

// A count or a window holds a few digits: the inputs keep to them, so the units sit beside.
const NUMBER_WIDTH = 72

// A typed number, or nothing for a cleared input.
function typed(input: unknown): number | undefined {
  return typeof input === 'number' ? input : undefined
}

// EventCountEditor is the value editor of an event field: its count (for atLeast and atMost; a
// preset has its own), its window in days, blank for all time, and the filter of the Events it
// counts, edited in a modal. A blank count stays blank and is marked required. A count that reaches
// past the Events kept says how far back they are.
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
  const keptDays = context.eventsKeptDays ?? 0
  const tests = count.filter?.entries.length ?? 0
  return (
    <Stack gap={4}>
      {/* The row reads as a phrase: "[at least] 3 times in the last 14 days", the units beside the
          numbers, and ∞ where the window is blank. */}
      <Group gap="xs" wrap="nowrap">
        {isCountOperator(props.operator) ? (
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
              error={count.times === undefined ? t(($) => $.validation.required) : undefined}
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
      {reachesPastKept({
        action,
        withinDays: count.withinDays,
        keptDays,
        keptActions: context.keptActions ?? [],
      }) ? (
        <Text size="xs" c="dimmed">
          {t(($) => $.segments.eventsKept, { count: keptDays })}
        </Text>
      ) : null}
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
