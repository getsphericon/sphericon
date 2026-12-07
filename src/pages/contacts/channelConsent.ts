import type {
  ChannelConsent,
  ChannelStateChannel,
  ContactConsent,
} from '../../generated/site/types.gen.ts'

// channelConsent is a Channel's entry of the Contact's consent read, undefined while the read loads
// or when the Contact has no entry on the Channel. Each Channel's section reads its own entry by it.
export function channelConsent(
  data: ContactConsent | undefined,
  channel: ChannelStateChannel,
): ChannelConsent | undefined {
  return data?.channels.find((entry) => entry.channel === channel)
}
