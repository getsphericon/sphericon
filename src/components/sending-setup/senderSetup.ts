import {
  siteIntegrationsListOptions,
  siteSetupChecklistGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  IntegrationChannel,
  SiteIntegrationConfig,
  SiteIntegrationResource,
} from '../../generated/site/types.gen.ts'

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
): { warning: 'smsCallbacks' | 'missing' | 'noAdapter'; canSetUp: boolean } | undefined {
  // The Callback setup is the adapter's to decide, whichever the Provider: a sender whose
  // callbacks the app could not set shows the hook URL to paste.
  if (callbackSetupOf(sender) === 'manual') {
    return { warning: 'smsCallbacks', canSetUp: true }
  }
  switch (sender.channel) {
    case 'email': {
      if (isBuiltIn(sender) || sender.inbound !== null) {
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

// A Built-in provider's sender (the Test inbox) is a generic sender with no Connection: it sends
// nothing outside and has no account (ADR 0319).
function isBuiltInConfig(
  config: SiteIntegrationConfig,
): config is Extract<SiteIntegrationConfig, { kind: 'generic' }> {
  return config.kind === 'generic' && config.connectionId === undefined
}

export function isBuiltIn(sender: SiteIntegrationResource) {
  return isBuiltInConfig(sender.config)
}

// How an SMS sender's callbacks reach its hook, which the server reports on a generic sender of the
// SMS Channel; undefined for a sender of another Channel.
export function callbackSetupOf(sender: SiteIntegrationResource) {
  return sender.config.kind === 'generic' ? sender.config.callbackSetup : undefined
}

// A Connection's SMS sender: its Provider's callbacks are pointed at the sender's hook.
export function isConnectedSms(sender: SiteIntegrationResource) {
  return callbackSetupOf(sender) !== undefined
}

// Whether the sender has delivery notifications to set up: an email sender whose Provider lets a
// caller choose an Inbound adapter, and a Connection's SMS sender, whose Callback setup is shown.
export function takesDeliveryNotices(sender: SiteIntegrationResource) {
  const email = sender.channel === 'email' && !isBuiltIn(sender)
  return isConnectedSms(sender) || (email && sender.inboundAdapters.length > 0)
}

export function deliveryNoticesSet(sender: SiteIntegrationResource) {
  return deliveryFeedback(sender) === undefined
}

// What a Channel's sender offers once it exists: only an email sender has a test send, and only an
// email sender has setup left to continue when it is ready (its domain and business details).
const emailOnly: Record<IntegrationChannel, boolean> = { email: true, sms: false, telegram: false }

export function hasTestSend(sender: SiteIntegrationResource) {
  return emailOnly[sender.channel] && sender.enabled
}

export function hasSetupAfterReady(channel: IntegrationChannel) {
  return emailOnly[channel]
}
