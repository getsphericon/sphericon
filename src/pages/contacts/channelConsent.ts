import type { StatusType } from '../../components/StatusIndicator.tsx'
import type {
  ChannelConsent,
  ChannelState,
  ChannelStateChannel,
  ContactConsent,
} from '../../generated/site-orval/models.ts'

// channelConsent is a Channel's entry of the Contact's consent read, undefined while the read loads
// or when the Contact has no entry on the Channel. Each Channel's section reads its own entry by it.
export function channelConsent(
  data: ContactConsent | undefined,
  channel: ChannelStateChannel,
): ChannelConsent | undefined {
  return data?.channels.find((entry) => entry.channel === channel)
}

// The color a Channel state shows in, where a Contact's state is a Channel's icon.
export const channelStateColors: Record<ChannelState, string> = {
  none: 'gray',
  may_receive: 'teal',
  needs_confirmation: 'yellow',
  not_verified: 'yellow',
  opted_out: 'red',
  suppressed: 'red',
}

// The type of the status a Channel state is, where it is said in words.
export const channelStateTypes: Record<ChannelState, StatusType> = {
  none: 'notStarted',
  may_receive: 'success',
  needs_confirmation: 'pending',
  not_verified: 'pending',
  opted_out: 'error',
  suppressed: 'error',
}
