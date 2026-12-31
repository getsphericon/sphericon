import type {
  ConnectionDetails,
  IntegrationChannel,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../generated/site-orval/models.ts'
import { emailIntegration, siteProvider, noProviderLimit, standing, testId } from './payloads.ts'

export const object = (required: string[], properties: Record<string, unknown>) =>
  JSON.stringify({ type: 'object', required, properties, additionalProperties: false })

// Providers no part of the app has heard of, described by their manifests alone (ADR 0319).
export const madeUpProvider: SiteProviderCatalogEntry = siteProvider({
  providerId: 'fixture-sender',
  displayName: 'Fixture Sender',
  description: 'A made-up Provider that sends email and SMS.',
  categories: [{ id: 'email', title: 'Email' }],
  capabilities: ['emailSend', 'smsSend'],
  setup: 'accountSchema',
  accountSchema: object(['apiKey'], { apiKey: { type: 'string', title: 'API key' } }),
  useSchemas: {
    emailSend: object(['from'], { from: { type: 'string', title: 'From', 'x-identity': true } }),
    smsSend: object(['from'], { from: { type: 'string', title: 'From', 'x-identity': true } }),
  },
  sendersPerAccount: 'many',
  accountNoun: 'workspace',
  accountNounPlural: 'workspaces',
})

// A made-up messenger that takes one sender per account and calls its account a bot.
export const madeUpBotProvider: SiteProviderCatalogEntry = siteProvider({
  providerId: 'fixture-bot',
  displayName: 'Fixture Bot',
  description: 'A made-up messenger.',
  categories: [{ id: 'chat', title: 'Chat' }],
  capabilities: ['telegramBot'],
  setup: 'accountSchema',
  accountSchema: object(['token'], { token: { type: 'string', title: 'Token' } }),
  useSchemas: {
    telegramBot: object(['handle'], {
      handle: { type: 'string', title: 'Handle', 'x-identity': true },
    }),
  },
  sendersPerAccount: 'one',
  accountNoun: 'bot',
  accountNounPlural: 'bots',
})

// A made-up Built-in provider: it has no account and keeps what it is given.
export const madeUpBuiltInProvider: SiteProviderCatalogEntry = siteProvider({
  providerId: 'fixture-inbox',
  displayName: 'Fixture Inbox',
  description: 'Keeps messages instead of sending them.',
  categories: [{ id: 'email', title: 'Email' }],
  capabilities: ['emailSend'],
  setup: 'unavailable',
  useSchemas: { emailSend: object([], {}) },
  builtIn: true,
})

// An account whose stored settings the app cannot read: it holds every sender through it.
export const unreadableStanding = standing({
  settingsFault: 'unreadable',
  settingsStoppedAt: '2026-03-01T12:00:00Z',
  hold: 'settings_unusable',
})

// An account whose credentials the provider refused: it holds every sender through it.
export const refusedStanding = standing({
  refusedAt: '2026-03-01T12:00:00Z',
  hold: 'provider_refused',
})

export function connection(
  id: number,
  providerId: string,
  extra: Partial<ConnectionDetails> = {},
): ConnectionDetails {
  return {
    id: testId(id),
    name: `${providerId} account`,
    providerId,
    settingsVersion: 1,
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    canSetPause: true,
    canDelete: true,
    canCheck: true,
    senderChannels: ['email'],
    senderBlockedBy: null,
    troubles: [],
    revision: 1,

    ...noProviderLimit(),
    wonDealsCountedSince: null,
    subscribersVouchedSince: null,
    subscribersUnread: false,
    standing: standing(),
    status: 'working',
    waitingDeliveries: 0,
    ...extra,
  }
}

// A sender of a made-up Provider on the generic sender, shown by its identity field.
export function genericSender(
  id: number,
  config: {
    providerId: string
    connectionId?: string
    address: string
    channel?: IntegrationChannel
  },
  extra: Partial<SiteIntegrationResource> = {},
) {
  const { providerId, connectionId, address, channel = 'email' } = config
  return emailIntegration(testId(id), address || providerId, {
    provider: 'generic',
    channel,
    // The server reports a sender with no account as the Built-in provider's.
    builtIn: connectionId === undefined,
    config: {
      kind: 'generic',
      providerId,
      ...(connectionId !== undefined && { connectionId }),
      channel,
      values: address ? { from: address } : {},
      address,
    },
    ...extra,
  })
}
