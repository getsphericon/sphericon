import type {
  IntegrationChannel,
  SiteIntegrationResource,
} from '../../generated/site-orval/models.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSetupChecklistGetSuspenseQueryOptions } from '../../generated/site-orval/site-setup-checklist/site-setup-checklist.ts'

export function senderSetupOptions(workspaceId: string) {
  // DNS and route health can change independently of frontend writes.
  return getSiteSetupChecklistGetSuspenseQueryOptions(workspaceId, { query: { staleTime: 0 } })
}

// The senders a Broadcast or an Automation step offers. A sender is made in another tab (the
// editor opens sender setup there, ADR 0298), and the person comes back to the editor within the
// 30 seconds a read stays fresh, so the list is read again whenever the window regains focus,
// whatever its age: `'always'` turns the library's default, which skips a fresh read, for this list.
export function editorSendersOptions(workspaceId: string) {
  return getSiteIntegrationsListSuspenseQueryOptions(workspaceId, {
    query: { refetchOnWindowFocus: 'always' },
  })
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
    case 'whatsapp':
      break
  }
  return undefined
}

// A Built-in provider's sender (the Test inbox) sends nothing outside and has no account (ADR 0319);
// the server reports it.
export function isBuiltIn(sender: SiteIntegrationResource) {
  return sender.builtIn
}

// How a phone sender's callbacks reach its hook, which the server reports on a generic sender of the
// SMS or the WhatsApp Channel; undefined for a sender of another Channel.
export function callbackSetupOf(sender: SiteIntegrationResource) {
  return sender.config.callbackSetup
}

// The Callback setup of the Connection's own address, on a sender whose Provider also posts to it.
export function accountCallbackOf(sender: SiteIntegrationResource) {
  return sender.config.accountCallback
}

// The token to paste beside the hook URL, on a sender whose Provider asks for one and whose callbacks
// the app could not set.
export function verifyTokenOf(sender: SiteIntegrationResource) {
  return sender.config.verifyToken
}

// A Connection's phone sender: its Provider's callbacks are pointed at the sender's hook.
export function isConnectedSms(sender: SiteIntegrationResource) {
  return callbackSetupOf(sender) !== undefined
}

// What a Channel's sender offers once it exists: only an email sender has a test send, and only an
// email sender has setup left to continue when it is ready (its domain and business details).
const emailOnly: Record<IntegrationChannel, boolean> = {
  email: true,
  sms: false,
  telegram: false,
  whatsapp: false,
}

// Whether the sender has delivery notifications to set up: an email sender whose Provider lets a
// caller choose an Inbound adapter, and a Connection's SMS sender, whose Callback setup is shown.
export function takesDeliveryNotices(sender: SiteIntegrationResource) {
  const email = emailOnly[sender.channel] && !isBuiltIn(sender)
  return isConnectedSms(sender) || (email && sender.inboundAdapters.length > 0)
}

export function deliveryNoticesSet(sender: SiteIntegrationResource) {
  return deliveryFeedback(sender) === undefined && accountCallbackOf(sender)?.setup !== 'manual'
}

export function hasTestSend(sender: SiteIntegrationResource) {
  return emailOnly[sender.channel] && sender.enabled
}
