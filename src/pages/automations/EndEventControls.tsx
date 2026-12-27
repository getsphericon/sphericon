import { Button, Input, Stack } from '@mantine/core'
import { IconPlus } from '@tabler/icons-react'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { EventMatcherEditor } from '../../components/matcher/EventMatcherEditor.tsx'
import { NO_MATCHER } from '../../components/matcher/matcherDraft.ts'
import type { MatcherDraft } from '../../components/matcher/matcherDraft.ts'
import { AddRowButton } from '../../forms/AddRowButton.tsx'
import type { Refusal } from '../../forms/refusals.ts'
import { useRowRemoval } from '../../forms/useRowRemoval.ts'
import { useControlError, useFilterErrors } from './useFilterErrors.ts'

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
  filterErrorsOf: (draft: MatcherDraft, at: number) => readonly Refusal[]
  value: MatcherDraft[]
  onChange: (drafts: MatcherDraft[]) => void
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
          <EventMatcherEditor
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
            write([...drafts, NO_MATCHER])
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
  value: MatcherDraft[]
  onChange: (drafts: MatcherDraft[]) => void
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
  value: MatcherDraft | null
  onChange: (draft: MatcherDraft | null) => void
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
            onClick={() => write(NO_MATCHER)}
          >
            {t(($) => $.automations.goalEventAdd)}
          </Button>
        ) : (
          <EventMatcherEditor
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
