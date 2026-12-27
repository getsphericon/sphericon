import {
  ActionIcon,
  Autocomplete,
  Box,
  Checkbox,
  Fieldset,
  Group,
  Input,
  MultiSelect,
  Paper,
  Stack,
} from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { Refusal } from '../../forms/refusals.ts'
import type { useRowRemoval } from '../../forms/useRowRemoval.ts'
import { SystemEventAction } from '../../generated/site-orval/models.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import { useEventActionFilter } from '../../hooks/useEventActionLabel.ts'
import { EventActionOption } from '../EventActionName.tsx'
import { Icon } from '../Icon.tsx'
import { EventFilterField } from './EventFilterField.tsx'
import { matcherEventChannels, ORDER_EVENT_ACTIONS } from './eventSelection.ts'
import type { MatcherUse } from './eventSelection.ts'
import type { MatcherDraft } from './matcherDraft.ts'
import { useTriggerEventGroups } from './triggerEvents.ts'

// One Event matcher (ADR 0133), an exit or goal event of an Automation or a Result's: its action,
// any Event action with the built-in events as suggestions, and its filter on the Event's own
// properties, the editor the Trigger's filter uses.
export function EventMatcherEditor({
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
  draft: MatcherDraft
  onChange: (draft: MatcherDraft) => void
  // The props of its Remove, from the useRowRemoval of the list it is in; none for a matcher that
  // is not removed on its own.
  removeProps?: ReturnType<ReturnType<typeof useRowRemoval>['removeProps']> | undefined
  // What the server refused of its action.
  actionError?: string | undefined
  channelsError?: string | undefined
  use: Exclude<MatcherUse, 'start'>
  // What is wrong with its filter, each at its path below the filter.
  filterErrors: readonly Refusal[]
}) {
  const { t } = useTranslation()
  const actionFilter = useEventActionFilter()
  const events = useTriggerEventGroups(use)
  const choices = matcherEventChannels(draft.action, use)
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
            description={
              use === 'result' && ORDER_EVENT_ACTIONS.includes(draft.action)
                ? t(($) => $.settings.results.orderEventsHint)
                : undefined
            }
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
                {removeProps && (
                  <ActionIcon
                    variant="subtle"
                    size="input-sm"
                    aria-label={t(($) => $.automations.endingRemove)}
                    {...removeProps}
                  >
                    <Icon icon={IconTrash} />
                  </ActionIcon>
                )}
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
