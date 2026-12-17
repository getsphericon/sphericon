import type {
  ConnectionResource,
  SendingDomainResource,
  SiteIntegrationResource,
  SiteWorkspaceResource,
  TemplatePurpose,
} from '../../generated/site/types.gen.ts'
import { senderDomain } from './senderDomain.ts'

export type EmailSendingUse = TemplatePurpose

function authorized(sender: SiteIntegrationResource, connection: ConnectionResource | undefined) {
  const { config } = sender
  return (
    (!('connectionId' in config) ||
      (connection?.id === config.connectionId && !connection.paused)) &&
    !('compatible' in config && !config.compatible) &&
    !('configurationSetMissing' in config && config.configurationSetMissing) &&
    !sender.authorizationRefused &&
    !sender.providerLimit.warnings.includes('providerStopped')
  )
}

export function emailSenderReadiness({
  workspace,
  sender,
  connection,
  domain,
  intendedUse,
}: {
  workspace: SiteWorkspaceResource
  sender: SiteIntegrationResource
  connection: ConnectionResource | undefined
  domain: SendingDomainResource | null
  intendedUse: EmailSendingUse
}) {
  const fromDomain = senderDomain(sender)
  const senderAvailable = sender.enabled && sender.discardedAt === null && fromDomain !== ''
  const domainVerified = domain?.domain === fromDomain && domain.verified
  const needsPostalAddress = intendedUse === 'marketing' && workspace.postalAddress === null
  const needsConsent = intendedUse === 'marketing' && workspace.consentStatementRequired
  const held = workspace.suspendedAt !== null || workspace.holds.length > 0
  const routeReady = senderAvailable && authorized(sender, connection) && domainVerified && !held
  return {
    needsPostalAddress,
    needsConsent,
    missingFeedback: sender.inboundAdapters.length > 0 && sender.inbound === null,
    routeReady,
    ready: routeReady && !needsPostalAddress && !needsConsent,
  }
}
