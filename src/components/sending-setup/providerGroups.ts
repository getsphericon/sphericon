import type {
  ConnectionResource,
  IntegrationChannel,
  ProviderCapability,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../../generated/site/types.gen.ts'

// The Channel each sending Capability sends on: a Provider's Channels are what its adapter can send
// (the catalog), not which senders exist yet, so an account with no sender still says what it is for.
const CHANNEL_OF_CAPABILITY: Partial<Record<ProviderCapability, IntegrationChannel>> = {
  emailSend: 'email',
  smsSend: 'sms',
  telegramBot: 'telegram',
}

// The Channels a Provider's catalog entry can send on, in the catalog's order.
export function sendingChannels(provider: SiteProviderCatalogEntry | undefined) {
  return (provider?.capabilities ?? []).flatMap((capability) => {
    const channel = CHANNEL_OF_CAPABILITY[capability]
    return channel ? [channel] : []
  })
}

function sendsMessages(provider: SiteProviderCatalogEntry | undefined) {
  return sendingChannels(provider).length > 0
}

// The Provider a sender sends through: its generic config names it, a typed one has its Connection's.
export function senderProviderId(
  sender: SiteIntegrationResource,
  connections: ConnectionResource[],
) {
  const { config } = sender
  if (config.kind === 'generic') {
    return config.providerId
  }
  if ('connectionId' in config) {
    return connections.find((connection) => connection.id === config.connectionId)?.providerId
  }
  return sender.provider
}

export function connectionIdOf(sender: SiteIntegrationResource) {
  return 'connectionId' in sender.config ? sender.config.connectionId : undefined
}

// The address a sender is shown by: the value of its Provider's `x-identity` field, which the
// server puts on a generic sender, or the typed kind's own until it moves onto the generic one.
export function senderAddress({ config, provider }: SiteIntegrationResource) {
  switch (config.kind) {
    case 'generic':
      return config.address || provider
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
    default:
      return provider
  }
}

// Whether a sender needs a Member's attention, as the server reports it: its Provider refused the
// authorization, its settings carry a warning or its Provider limit does (ADR 0305).
function senderNeedsAttention(sender: SiteIntegrationResource) {
  return (
    sender.authorizationRefused === true ||
    sender.warnings.length > 0 ||
    sender.providerLimit.warnings.some((warning) => warning !== 'unlimited')
  )
}

export interface ProviderAccount {
  connection: ConnectionResource
  senders: SiteIntegrationResource[]
  attention: boolean
}

// One row of the list: a Provider with its accounts and the senders that send through them. A
// Built-in provider has no account; its senders stand on the group itself.
export interface ProviderGroup {
  providerId: string
  provider: SiteProviderCatalogEntry | undefined
  name: string
  builtIn: boolean
  accounts: ProviderAccount[]
  senders: SiteIntegrationResource[]
  channels: IntegrationChannel[]
  paused: number
  attention: number
}

export function providerGroups(
  connections: ConnectionResource[],
  catalog: SiteProviderCatalogEntry[],
  senders: SiteIntegrationResource[],
): ProviderGroup[] {
  const entries = new Map(catalog.map((entry) => [entry.providerId, entry]))
  const groups = new Map<string, ProviderGroup>()
  const groupOf = (providerId: string) => {
    const provider = entries.get(providerId)
    const existing = groups.get(providerId)
    if (existing) {
      return existing
    }
    const group: ProviderGroup = {
      providerId,
      provider,
      name: provider?.displayName ?? providerId,
      builtIn: provider?.builtIn ?? false,
      accounts: [],
      senders: [],
      channels: sendingChannels(provider),
      paused: 0,
      attention: 0,
    }
    groups.set(providerId, group)
    return group
  }
  for (const entry of catalog) {
    if (entry.builtIn && sendsMessages(entry)) {
      groupOf(entry.providerId)
    }
  }
  for (const connection of connections) {
    const own = senders.filter((sender) => connectionIdOf(sender) === connection.id)
    if (!sendsMessages(entries.get(connection.providerId)) && own.length === 0) {
      continue
    }
    const group = groupOf(connection.providerId)
    const attention = own.some((sender) => senderNeedsAttention(sender))
    group.accounts.push({ connection, senders: own, attention })
    group.paused += connection.paused ? 1 : 0
    group.attention += attention ? 1 : 0
  }
  for (const sender of senders) {
    const providerId = senderProviderId(sender, connections)
    if (providerId === undefined) {
      continue
    }
    const group = groupOf(providerId)
    group.senders.push(sender)
    if (!group.channels.includes(sender.channel)) {
      group.channels.push(sender.channel)
    }
  }
  return [...groups.values()].toSorted((a, b) => a.name.localeCompare(b.name))
}

// The Provider's accounts by its own word: a bot, an account (the manifest's noun).
export function nounLabel(noun: string) {
  return noun.charAt(0).toUpperCase() + noun.slice(1)
}
