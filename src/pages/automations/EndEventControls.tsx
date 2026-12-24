import {
  ActionIcon,
  Autocomplete,
  Box,
  Button,
  Checkbox,
  Fieldset,
  Group,
  Input,
  MultiSelect,
  Paper,
  Stack,
} from '@mantine/core'
import { IconPlus, IconTrash } from '@tabler/icons-react'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { emptyGroup } from '../../components/conditions/condition.ts'
import { EventActionOption } from '../../components/EventActionName.tsx'
import { Icon } from '../../components/Icon.tsx'
import { AddRowButton } from '../../forms/AddRowButton.tsx'
import type { Refusal } from '../../forms/refusals.ts'
import { useRowRemoval } from '../../forms/useRowRemoval.ts'
import { SystemEventAction } from '../../generated/site-orval/models.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import { useEventActionFilter } from '../../hooks/useEventActionLabel.ts'
import type { EndingDraft } from './definition.ts'
import { EventFilterField } from './EventFilterField.tsx'
import { automationEventChannels } from './eventSelection.ts'
import type { AutomationEventUse } from './eventSelection.ts'
import { useTriggerEventGroups } from './triggerEvents.ts'
import { useControlError, useFilterErrors } from './useFilterErrors.ts'

const NO_ENDING: EndingDraft = { action: '', filter: emptyGroup }

// One exit or goal event (ADR 0133): its action, any Event action with the built-in events as
// suggestions, and its filter on the Event's own properties, the editor the Trigger's filter uses.
function EndingEditor({
  label,
  draft,
  onChange,
  removeProps,
  actionError,
  channelsError,
  use,
  filterErrors,
}: {
  // The event's name to assistive technology ("Exit event 2"): a list holds several alike.
  label: string
  draft: EndingDraft
  onChange: (draft: EndingDraft) => void
  // The props of its Remove, from the useRowRemoval of the list it is in.
  removeProps: ReturnType<ReturnType<typeof useRowRemoval>['removeProps']>
  // What the server refused of its action.
  actionError?: string | undefined
  channelsError?: string | undefined
  use: Exclude<AutomationEventUse, 'start'>
  // What is wrong with its filter, each at its path below the filter.
  filterErrors: readonly Refusal[]
}) {
  const { t } = useTranslation()
  const actionFilter = useEventActionFilter()
  const events = useTriggerEventGroups(use)
  const choices = automationEventChannels(draft.action, use)
  const channelNames = useAnalyticsChannelNames()

  return (
    <Fieldset variant="unstyled" m={0} aria-label={label}>
      <Paper withBorder p="xs">
        <Stack gap="xs">
          <Autocomplete
            label={t(($) => $.automations.endingActionLabel)}
            data={events}
            renderOption={({ option }) => <EventActionOption action={option.value} />}
            filter={actionFilter}
            value={draft.action}
            error={actionError}
            onChange={(action) =>
              onChange({
                ...draft,
                action: action.trim(),
                channels: undefined,
                coversAutomationEmail:
                  action.trim() === SystemEventAction.emailunsubscribed &&
                  draft.coversAutomationEmail === true,
              })
            }
            inputContainer={(input) => (
              <Group gap="xs" wrap="nowrap">
                <Box flex={1}>{input}</Box>
                <ActionIcon
                  variant="subtle"
                  size="input-sm"
                  aria-label={t(($) => $.automations.endingRemove)}
                  {...removeProps}
                >
                  <Icon icon={IconTrash} />
                </ActionIcon>
              </Group>
            )}
          />
          {choices.channels.length > 0 && (
            <MultiSelect
              label={t(($) => $.automations.triggerChannels)}
              data={choices.channels.map((channel) => ({
                value: channel,
                label: channelNames[channel],
              }))}
              value={draft.channels ?? []}
              required={choices.required}
              error={channelsError}
              onChange={(picked) => {
                const channels = choices.channels.filter((channel) => picked.includes(channel))
                onChange({ ...draft, channels: channels.length > 0 ? channels : undefined })
              }}
            />
          )}
          {use === 'exit' && draft.action === SystemEventAction.emailunsubscribed ? (
            <Checkbox
              label={t(($) => $.automations.exitCoversAutomationEmail)}
              description={t(($) => $.automations.exitCoversAutomationEmailHint)}
              checked={draft.coversAutomationEmail === true}
              onChange={(event) =>
                onChange({ ...draft, coversAutomationEmail: event.currentTarget.checked })
              }
            />
          ) : null}
          <Input.Wrapper withBlockChildren label={t(($) => $.automations.triggerFilterLabel)}>
            <EventFilterField
              label={t(($) => $.automations.triggerFilterLabel)}
              action={draft.action}
              channels={draft.channels}
              value={draft.filter}
              onChange={(filter) => onChange({ ...draft, filter })}
              errors={filterErrors}
            />
          </Input.Wrapper>
        </Stack>
      </Paper>
    </Fieldset>
  )
}

// A list of Event matchers (ADR 0133), each its action and its filter, with a button that adds one:
// the exit events of the Trigger, or the Events a Wait for event awaits. A filter left half-typed
// shows as it was left when the panel opens again, and is refused at the Save until it is complete.
export function MatcherListControl({
  label,
  itemLabel,
  description,
  addLabel,
  error,
  actionErrorOf,
  channelsErrorOf,
  use,
  filterErrorsOf,
  value: drafts,
  onChange: write,
}: {
  label: string
  // An event's name by its place in the list, counted from 1.
  itemLabel: (number: number) => string
  description: string
  addLabel: string
  error?: ReactNode
  // What the server refused of the action of the event at the place given, counted from 0.
  actionErrorOf: (at: number) => string | undefined
  channelsErrorOf: (at: number) => string | undefined
  use: 'exit' | 'wait'
  // What is wrong with the filter of the event at the place given, counted from 0.
  filterErrorsOf: (draft: EndingDraft, at: number) => readonly Refusal[]
  value: EndingDraft[]
  onChange: (drafts: EndingDraft[]) => void
}) {
  // Each row keeps its key while the panel is open, so removing one never hands its builder to
  // the next.
  const [keys, setKeys] = useState(() => drafts.map(() => crypto.randomUUID()))
  const { addRef, removeProps } = useRowRemoval()
  const rows = {
    removeValue: (row: number) => {
      setKeys(keys.filter((_, j) => j !== row))
      write(drafts.filter((_, j) => j !== row))
    },
  }

  return (
    <Input.Wrapper withBlockChildren label={label} description={description} error={error}>
      <Stack gap="xs">
        {drafts.map((draft, i) => (
          <EndingEditor
            key={keys[i] ?? i}
            label={itemLabel(i + 1)}
            draft={draft}
            actionError={actionErrorOf(i)}
            channelsError={channelsErrorOf(i)}
            use={use}
            filterErrors={filterErrorsOf(draft, i)}
            onChange={(next) => write(drafts.map((d, j) => (j === i ? next : d)))}
            removeProps={removeProps(rows, i)}
          />
        ))}
        <AddRowButton
          ref={addRef}
          leftSection={<Icon icon={IconPlus} />}
          onAdd={() => {
            setKeys([...keys, crypto.randomUUID()])
            write([...drafts, NO_ENDING])
          }}
        >
          {addLabel}
        </AddRowButton>
      </Stack>
    </Input.Wrapper>
  )
}

// The exit events end an active Enrollment early (#751), each an Event matcher (ADR 0133).
export function ExitEventsControl({
  value,
  onChange,
}: {
  value: EndingDraft[]
  onChange: (drafts: EndingDraft[]) => void
}) {
  const { t } = useTranslation()
  const filterErrorsOf = useFilterErrors()
  const errorOf = useControlError()
  return (
    <MatcherListControl
      label={t(($) => $.automations.exitEventsLabel)}
      itemLabel={(number) => t(($) => $.automations.exitEventNumbered, { number })}
      description={t(($) => $.automations.exitEventsHint)}
      addLabel={t(($) => $.automations.exitEventAdd)}
      use="exit"
      actionErrorOf={(at) => errorOf(`exitEvents[${at}].selection.action`)}
      channelsErrorOf={(at) => errorOf(`exitEvents[${at}].selection.channels`)}
      filterErrorsOf={(draft, at) => filterErrorsOf(draft, `exitEvents[${at}].filter`)}
      value={value}
      onChange={onChange}
    />
  )
}

// The goal event ends an active Enrollment as having reached its goal, an Event matcher (ADR 0133);
// none until one is added.
export function GoalEventControl({
  value: draft,
  onChange: write,
}: {
  value: EndingDraft | null
  onChange: (draft: EndingDraft | null) => void
}) {
  const { t } = useTranslation()
  const filterErrorsOf = useFilterErrors()
  const errorOf = useControlError()
  // A list of at most one row, whose Add stands in the row's place.
  const { addRef, removeProps } = useRowRemoval()

  return (
    <Input.Wrapper
      withBlockChildren
      label={t(($) => $.automations.goalEventLabel)}
      description={t(($) => $.automations.goalEventHint)}
    >
      <Stack gap="xs">
        {draft === null ? (
          <Button
            ref={addRef}
            variant="default"
            leftSection={<Icon icon={IconPlus} />}
            onClick={() => write(NO_ENDING)}
          >
            {t(($) => $.automations.goalEventAdd)}
          </Button>
        ) : (
          <EndingEditor
            label={t(($) => $.automations.goalEventLabel)}
            draft={draft}
            use="goal"
            actionError={errorOf('goalEvent.selection.action')}
            channelsError={errorOf('goalEvent.selection.channels')}
            filterErrors={filterErrorsOf(draft, 'goalEvent.filter')}
            onChange={write}
            removeProps={removeProps({ removeValue: () => write(null) }, 0)}
          />
        )}
      </Stack>
    </Input.Wrapper>
  )
}
