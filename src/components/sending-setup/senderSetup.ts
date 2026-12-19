import {
  siteIntegrationsListOptions,
  siteSetupChecklistGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { IntegrationProvider } from '../../generated/site/types.gen.ts'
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

export function deliveryFeedback(
  sender: SiteIntegrationResource,
): { warning: 'twilioCallbacks' | 'missing' | 'noAdapter'; canSetUp: boolean } | undefined {
  const { config } = sender
  const legacyTwilio = config.kind === 'twilioApiKey' || config.kind === 'twilioAuthToken'
  const connectedTwilio =
    config.kind === 'connectedSms' && sender.provider === IntegrationProvider.TWILIO
  if ((legacyTwilio || connectedTwilio) && !config.callbacksSet) {
    return { warning: 'twilioCallbacks', canSetUp: connectedTwilio }
  }
  switch (sender.channel) {
    case 'email': {
      if (sender.provider === IntegrationProvider.INBOX || sender.inbound !== null) {
        return undefined
      }
      const hasAdapter = sender.inboundAdapters.length > 0
      return {
        warning: hasAdapter ? 'missing' : 'noAdapter',
        canSetUp: sender.enabled && hasAdapter,
      }
    }
    case 'sms':
    case 'telegram':
      break
  }
  return undefined
}

export function isTwilioSms(sender: SiteIntegrationResource) {
  return sender.config.kind === 'connectedSms' && sender.provider === IntegrationProvider.TWILIO
}

// Whether the sender has delivery notifications to set up: an email sender whose Provider lets a
// caller choose an Inbound adapter, and a Twilio number, whose callbacks are registered with Twilio.
export function takesDeliveryNotices(sender: SiteIntegrationResource) {
  const email = sender.channel === 'email' && sender.provider !== IntegrationProvider.INBOX
  return isTwilioSms(sender) || (email && sender.inboundAdapters.length > 0)
}

export function deliveryNoticesSet(sender: SiteIntegrationResource) {
  return deliveryFeedback(sender) === undefined
}
