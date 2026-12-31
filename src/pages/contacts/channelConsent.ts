import type { StatusType } from '../../components/StatusIndicator.tsx'
import type {
  ChannelConsent,
  ChannelState,
  ChannelStateChannel,
  ContactConsent,
  SiteEmailVerification,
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

// asksForVerification reports whether the page says that the site has not said the address is verified,
// and what to do: it is no Verified address (a click in a Captured message makes none), whether or not
// the Workspace holds such an address back. Where a Suppression or an opt-out of everything keeps mail
// away it does not: verifying changes nothing there, and a Confirmation request is refused.
export function asksForVerification(
  verification: SiteEmailVerification | null,
  email: Pick<ChannelConsent, 'suppression' | 'optOuts'>,
): boolean {
  const unverified = verification === null || verification.captured
  const keptAway =
    email.suppression !== null ||
    email.optOuts.some((optOut) => optOut.sendingSource.kind === 'everything')
  return unverified && !keptAway
}
