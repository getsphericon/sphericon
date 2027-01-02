import { Group, Radio, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import type {
  BroadcastChannel,
  SiteIntegrationResource,
} from '../../generated/site-orval/models.ts'
import { BROADCAST_CHANNELS } from '../../utils/broadcastRoutes.ts'
import { channelIcons } from '../../utils/channelIcons.ts'

// The Channels a Broadcast or a Broadcast series is made on, inside the field's radio group. Every
// Channel can be picked: a draft is written before its Channel can send, and its editor opens the
// sender's setup (ADR 0298). The Channels that can send come first, and each that cannot yet shows
// grey: one flat list, no group headings.
export function ChannelChoices({ integrations }: { integrations: SiteIntegrationResource[] }) {
  const sendable = (channel: BroadcastChannel) =>
    integrations.some((i) => i.enabled && i.channel === channel)
  const channels = BROADCAST_CHANNELS.toSorted((a, b) => Number(sendable(b)) - Number(sendable(a)))
  return (
    <Stack gap="xs">
      {channels.map((channel) => (
        <ChannelRadio key={channel} channel={channel} ready={sendable(channel)} />
      ))}
    </Stack>
  )
}

// A Channel of the choice: its icon and name, and what its broadcast is under them. A Channel that
// cannot send yet shows grey.
function ChannelRadio({ channel, ready }: { channel: BroadcastChannel; ready: boolean }) {
  const { t } = useTranslation()
  const Glyph = channelIcons[channel]
  return (
    <Radio
      value={channel}
      label={
        <Group gap="xs" wrap="nowrap" c={ready ? 'inherit' : 'dimmed'}>
          <Icon icon={Glyph} />
          <Text size="sm">{t(($) => $.broadcasts.channels[channel])}</Text>
        </Group>
      }
      description={t(($) => $.broadcasts.channelDescriptions[channel])}
    />
  )
}
