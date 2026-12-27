import { Autocomplete, MultiSelect } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { EventActionOption } from '../../components/EventActionName.tsx'
import { matcherEventChannels } from '../../components/matcher/eventSelection.ts'
import { useTriggerEventGroups } from '../../components/matcher/triggerEvents.ts'
import type { ChannelStateChannel } from '../../generated/site-orval/models.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import { useEventActionFilter } from '../../hooks/useEventActionLabel.ts'

// The Trigger's action is any Event action a Workspace records, so the field takes free text and
// offers the built-in events and the Workspace's own as suggestions.
export function TriggerControl({
  value,
  onChange,
  channels,
  onChannelsChange,
  channelsError,
  error,
}: {
  value: string
  channels?: ChannelStateChannel[] | undefined
  channelsError?: string | undefined
  onChannelsChange: (channels: ChannelStateChannel[]) => void
  onChange: (action: string) => void
  // What the server refused of the event.
  error?: string | undefined
}) {
  const { t } = useTranslation()
  const actionFilter = useEventActionFilter()
  const events = useTriggerEventGroups('start')
  const choices = matcherEventChannels(value, 'start')
  const channelNames = useAnalyticsChannelNames()

  return (
    <>
      <Autocomplete
        label={t(($) => $.automations.triggerLabel)}
        description={t(($) => $.automations.triggerHint)}
        data={events}
        renderOption={({ option }) => <EventActionOption action={option.value} />}
        filter={actionFilter}
        value={value}
        error={error}
        onChange={(action) => onChange(action.trim())}
      />
      {choices.channels.length > 0 && (
        <MultiSelect
          label={t(($) => $.automations.triggerChannels)}
          data={choices.channels.map((channel) => ({
            value: channel,
            label: channelNames[channel],
          }))}
          value={channels ?? []}
          required={choices.required}
          error={channelsError}
          onChange={(picked) =>
            onChannelsChange(choices.channels.filter((channel) => picked.includes(channel)))
          }
        />
      )}
    </>
  )
}
