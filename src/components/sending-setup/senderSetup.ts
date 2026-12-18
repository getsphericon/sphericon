import {
  siteIntegrationsListOptions,
  siteSetupChecklistGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'

export function senderSetupOptions(
  workspaceId: string,
): ReturnType<typeof siteSetupChecklistGetOptions> {
  return {
    ...siteSetupChecklistGetOptions({ path: { workspaceId } }),
    // DNS and route health can change independently of console writes.
    staleTime: 0,
  }
}

// The senders a Broadcast or an Automation step offers. A sender is made in another tab (the
// editor opens sender setup there, ADR 0299), and the person comes back to the editor within the
// 30 seconds a read stays fresh, so the list is read again whenever the window regains focus,
// whatever its age: `'always'` turns the library's default, which skips a fresh read, for this list.
export function editorSendersOptions(
  workspaceId: string,
): ReturnType<typeof siteIntegrationsListOptions> & { refetchOnWindowFocus: 'always' } {
  return {
    ...siteIntegrationsListOptions({ path: { workspaceId } }),
    refetchOnWindowFocus: 'always',
  }
}

export function missingSenderFeedback(sender: SiteIntegrationResource) {
  return sender.channel === 'email' && sender.provider !== 'inbox' && sender.inbound === null
}

export function isTwilioSms(sender: SiteIntegrationResource) {
  return sender.config.kind === 'connectedSms' && sender.provider === 'twilio'
}

// Whether the sender has delivery notifications to set up: an email sender whose Provider lets a
// caller choose an Inbound adapter, and a Twilio number, whose callbacks are registered with Twilio.
export function takesDeliveryNotices(sender: SiteIntegrationResource) {
  const email = sender.channel === 'email' && sender.provider !== 'inbox'
  return isTwilioSms(sender) || (email && sender.inboundAdapters.length > 0)
}

export function deliveryNoticesSet(sender: SiteIntegrationResource) {
  if (isTwilioSms(sender)) {
    return sender.config.kind === 'connectedSms' && sender.config.callbacksSet
  }
  return !missingSenderFeedback(sender)
}
