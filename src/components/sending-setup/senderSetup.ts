import { siteSetupChecklistGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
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

export function missingSenderFeedback(sender: SiteIntegrationResource) {
  return sender.channel === 'email' && sender.provider !== 'inbox' && sender.inbound === null
}

function isTwilioSms(sender: SiteIntegrationResource) {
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
