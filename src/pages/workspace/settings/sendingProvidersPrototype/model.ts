// PROTOTYPE (throwaway): the Sending providers page grouped by Provider, read from the real lists.
import type {
  ConnectionResource,
  IntegrationChannel,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
  SiteSetupSender,
} from '../../../../generated/site/types.gen.ts'
import { deliveryFeedback } from '../../../../components/sending-setup/senderSetup.ts'

export interface Account {
  connection: ConnectionResource
  senders: SiteIntegrationResource[]
  attention: boolean
  sent24h: number
}

export interface ProviderGroup {
  providerId: string
  provider: SiteProviderCatalogEntry | undefined
  name: string
  accounts: Account[]
  channels: IntegrationChannel[]
  senders: number
  paused: number
  attention: number
  sent24h: number
}

const SENDING = new Set(['emailSend', 'smsSend', 'telegramBot'])
// A Provider's Channels are what its adapter can send (catalog capabilities), not which senders
// exist yet: an account with no senders still says what it is for.
const CHANNEL_OF: Record<string, IntegrationChannel> = {
  emailSend: 'email',
  smsSend: 'sms',
  telegramBot: 'telegram',
}

export const channelLabel: Record<IntegrationChannel, string> = {
  email: 'Email',
  sms: 'SMS',
  telegram: 'Telegram',
}

export function senderNeedsAttention(sender: SiteIntegrationResource) {
  return (
    Boolean(sender.authorizationRefused) ||
    sender.providerLimit.warnings.some((w) => w !== 'unlimited') ||
    deliveryFeedback(sender) !== undefined
  )
}

export function senderAddress({ config, provider }: SiteIntegrationResource) {
  switch (config.kind) {
    case 'smtp':
    case 'connectedSmtp':
    case 'ses':
    case 'sesCompatible':
    case 'connectedSes':
      return config.from
    case 'connectedSms':
      return config.settings.from
    case 'telegram':
    case 'connectedTelegram':
      return `@${config.username}`
    case 'inbox':
      break
  }
  return provider
}

function connectionOf(sender: SiteIntegrationResource) {
  return 'connectionId' in sender.config ? sender.config.connectionId : undefined
}

export function isTelegram(group: ProviderGroup) {
  return group.provider?.capabilities.includes('telegramBot') ?? false
}

export function providerGroups(
  connections: ConnectionResource[],
  catalog: SiteProviderCatalogEntry[],
  senders: SiteIntegrationResource[],
): ProviderGroup[] {
  const byProvider = new Map<string, ProviderGroup>()
  for (const connection of connections) {
    const provider = catalog.find((entry) => entry.providerId === connection.providerId)
    const own = senders.filter((sender) => connectionOf(sender) === connection.id)
    const sends = provider?.capabilities.some((c) => SENDING.has(c)) ?? false
    if (!sends && own.length === 0) {
      continue
    }
    const account: Account = {
      connection,
      senders: own,
      attention: own.some(senderNeedsAttention),
      sent24h: own.reduce((sum, s) => sum + s.providerLimit.sentLast24h, 0),
    }
    const group = byProvider.get(connection.providerId) ?? {
      providerId: connection.providerId,
      provider,
      name: provider?.displayName ?? connection.providerId,
      accounts: [],
      channels: [],
      senders: 0,
      paused: 0,
      attention: 0,
      sent24h: 0,
    }
    group.accounts.push(account)
    const channels = [
      ...(provider?.capabilities ?? []).flatMap((c) => CHANNEL_OF[c] ?? []),
      ...own.map((sender) => sender.channel),
    ]
    for (const channel of channels) {
      if (!group.channels.includes(channel)) {
        group.channels.push(channel)
      }
    }
    group.senders += own.length
    group.paused += connection.paused ? 1 : 0
    group.attention += account.attention ? 1 : 0
    group.sent24h += account.sent24h
    byProvider.set(connection.providerId, group)
  }
  return [...byProvider.values()].sort((a, b) => a.name.localeCompare(b.name))
}

export function testInboxes(senders: SiteIntegrationResource[]) {
  return senders.filter((sender) => sender.config.kind === 'inbox')
}

// What is left to set up for a sender, from the setup checklist the account page reads today.
export function leftToSetUp(readiness: SiteSetupSender | undefined): string[] {
  if (!readiness) {
    return []
  }
  const left: string[] = []
  if (readiness.status === 'pendingDns') {
    left.push('Sending domain DNS')
  }
  if (readiness.needsPostalAddress) {
    left.push('Postal address')
  }
  if (readiness.needsConsent) {
    left.push('Consent statement')
  }
  if (!readiness.transactionalReady) {
    left.push('Transactional: set as default')
  }
  return left
}
