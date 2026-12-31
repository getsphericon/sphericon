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
