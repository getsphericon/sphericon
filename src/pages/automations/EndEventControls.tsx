import {
  ActionIcon,
  Autocomplete,
  Box,
  Button,
  Checkbox,
  Fieldset,
  Group,
  Input,
  Paper,
  Stack,
} from '@mantine/core'
import { IconPlus, IconTrash } from '@tabler/icons-react'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { emptyGroup } from '../../components/conditions/condition.ts'
import { EventActionOption } from '../../components/EventActionName.tsx'
import type { Refusal } from '../../forms/refusals.ts'
import { SystemEventAction } from '../../generated/site/types.gen.ts'
import { useEventActionFilter } from '../../hooks/useEventActionLabel.ts'
import type { EndingDraft } from './definition.ts'
import { EventFilterField } from './EventFilterField.tsx'
import { useTriggerEventGroups } from './triggerEvents.ts'
import { useControlError, useFilterErrors } from './useFilterErrors.ts'

const NO_ENDING: EndingDraft = { action: '', filter: emptyGroup }

// One exit or goal event (ADR 0133): its action, any Event action with the built-in events as
// suggestions, and its filter on the Event's own properties, the editor the Trigger's filter uses.
function EndingEditor({
  label,
  draft,
  onChange,
  onRemove,
  actionError,
  filterErrors,
  canScopeEmailOptOut,
}: {
  // The event's name to assistive technology ("Exit event 2"): a list holds several alike.
  label: string
  draft: EndingDraft
  onChange: (draft: EndingDraft) => void
  onRemove: () => void
  // What the server refused of its action.
  actionError?: string | undefined
  // What is wrong with its filter, each at its path below the filter.
  filterErrors: readonly Refusal[]
  canScopeEmailOptOut?: boolean | undefined
}) {
  const { t } = useTranslation()
  const actionFilter = useEventActionFilter()
  const events = useTriggerEventGroups()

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
                coversAutomationEmail:
                  action.trim() === SystemEventAction.EMAIL_UNSUBSCRIBED &&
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
                  onClick={onRemove}
                >
                  <IconTrash size={16} />
                </ActionIcon>
              </Group>
            )}
          />
          {canScopeEmailOptOut && draft.action === SystemEventAction.EMAIL_UNSUBSCRIBED ? (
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
  filterErrorsOf,
  value: drafts,
  onChange: write,
  canScopeEmailOptOut,
}: {
  label: string
  // An event's name by its place in the list, counted from 1.
  itemLabel: (number: number) => string
  description: string
  addLabel: string
  error?: ReactNode
  // What the server refused of the action of the event at the place given, counted from 0.
  actionErrorOf?: (at: number) => string | undefined
  // What is wrong with the filter of the event at the place given, counted from 0.
  filterErrorsOf: (draft: EndingDraft, at: number) => readonly Refusal[]
  value: EndingDraft[]
  onChange: (drafts: EndingDraft[]) => void
  canScopeEmailOptOut?: boolean
}) {
  // Each row keeps its key while the panel is open, so removing one never hands its builder to
  // the next.
  const [keys, setKeys] = useState(() => drafts.map(() => crypto.randomUUID()))

  return (
    <Input.Wrapper withBlockChildren label={label} description={description} error={error}>
      <Stack gap="xs">
        {drafts.map((draft, i) => (
          <EndingEditor
            key={keys[i] ?? i}
            label={itemLabel(i + 1)}
            draft={draft}
            canScopeEmailOptOut={canScopeEmailOptOut}
            actionError={actionErrorOf?.(i)}
            filterErrors={filterErrorsOf(draft, i)}
            onChange={(next) => write(drafts.map((d, j) => (j === i ? next : d)))}
            onRemove={() => {
              setKeys(keys.filter((_, j) => j !== i))
              write(drafts.filter((_, j) => j !== i))
            }}
          />
        ))}
        <Button
          variant="light"
          leftSection={<IconPlus size={16} />}
          onClick={() => {
            setKeys([...keys, crypto.randomUUID()])
            write([...drafts, NO_ENDING])
          }}
        >
          {addLabel}
        </Button>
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
      canScopeEmailOptOut
      actionErrorOf={(at) => errorOf(`exitEvents[${at}].action`)}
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

  return (
    <Input.Wrapper
      withBlockChildren
      label={t(($) => $.automations.goalEventLabel)}
      description={t(($) => $.automations.goalEventHint)}
    >
      <Stack gap="xs">
        {draft === null ? (
          <Button
            variant="light"
            leftSection={<IconPlus size={16} />}
            onClick={() => write(NO_ENDING)}
          >
            {t(($) => $.automations.goalEventAdd)}
          </Button>
        ) : (
          <EndingEditor
            label={t(($) => $.automations.goalEventLabel)}
            draft={draft}
            actionError={errorOf('goalEvent.action')}
            filterErrors={filterErrorsOf(draft, 'goalEvent.filter')}
            onChange={write}
            onRemove={() => write(null)}
          />
        )}
      </Stack>
    </Input.Wrapper>
  )
}
