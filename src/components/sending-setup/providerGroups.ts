import type {
  ConnectionResource,
  ConnectionStatus,
  IntegrationChannel,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../../generated/site-orval/models.ts'

// The Channels a Provider can send on, as the server reports them (the catalog entry's
// `sendingChannels`): an account with no sender still says what it is for.
export function sendingChannels(provider: SiteProviderCatalogEntry | undefined) {
  return provider?.sendingChannels ?? []
}

function sendsMessages(provider: SiteProviderCatalogEntry | undefined) {
  return sendingChannels(provider).length > 0
}

export function connectionIdOf(sender: SiteIntegrationResource) {
  return sender.config.connectionId
}

// The address a sender is shown by: the value of its Provider's `x-identity` field, which the
// server puts on it.
export function senderAddress({ config, provider }: SiteIntegrationResource) {
  return config.address || provider
}

// Whether an account of the status is counted on its Provider's row: held, or needing a look. A pause
// is the Member's own doing.
const ASKS_FOR_A_MEMBER: Record<ConnectionStatus, boolean> = {
  paused: false,
  settings_unusable: true,
  provider_stopped: true,
  provider_refused: true,
  needs_attention: true,
  needs_setup: false,
  working: false,
}

export interface ProviderAccount {
  connection: ConnectionResource
  senders: SiteIntegrationResource[]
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
      channels: [...sendingChannels(provider)],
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
    // The Provider's row leads to both: an account that needs a look, and one with a sender that does.
    const attention =
      ASKS_FOR_A_MEMBER[connection.status] || own.some((sender) => sender.needsAttention)
    group.accounts.push({ connection, senders: own })
    group.paused += connection.status === 'paused' ? 1 : 0
    group.attention += attention ? 1 : 0
  }
  for (const sender of senders) {
    const group = groupOf(sender.config.providerId)
    group.senders.push(sender)
    if (!group.channels.includes(sender.channel)) {
      group.channels.push(sender.channel)
    }
  }
  return [...groups.values()].toSorted((a, b) => a.name.localeCompare(b.name))
}
