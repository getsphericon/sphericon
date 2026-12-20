import { useQuery } from '@tanstack/react-query'
import type * as z from 'zod'

import { parseSchema, useSchemaParts } from '../../forms/schemaForm.ts'
import type { SchemaParts } from '../../forms/schemaForm.ts'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  IntegrationChannel,
  ProviderCapability,
  ProviderSetup,
  SiteProviderCatalogEntry,
} from '../../generated/site/types.gen.ts'
import {
  zConnectedSmsConfigInput,
  zConnectedTelegramConfigInput,
  zIntegrationChannel,
} from '../../generated/site/zod.gen.ts'
import { docsLink } from '../../utils/docs.ts'

// The senders the app draws a form of its own for; every other sender is a generic one, drawn from
// its Provider's use schema (ADR 0319).
export type ConnectTile = 'connectedSms' | 'connectedTelegram'

export const CONNECTED_SENDER_CHANNEL: Record<ConnectTile, IntegrationChannel> = {
  connectedSms: 'sms',
  connectedTelegram: 'telegram',
}

// The typed sender kind a Provider's senders still use, and the Capability it needs. Telegram
// senders keep their typed kind until #3320 moves them onto the generic sender, and an SMS sender
// is typed for every Provider that offers the Capability until #3319 does. The catalog's `setup`
// no longer says which: it is `accountSchema` for every Provider that sends (ADR 0319).
const TYPED_SENDERS = new Map<string, { tile: ConnectTile; capability: ProviderCapability }>([
  ['telegram', { tile: 'connectedTelegram', capability: 'telegramBot' }],
])

// The Providers whose Connections a sender of each typed kind takes, null for every Provider that
// describes its SMS senders.
export const TYPED_SENDER_PROVIDERS: Record<ConnectTile, readonly string[] | null> = {
  connectedSms: null,
  connectedTelegram: ['telegram'],
}

const senderShapes: Record<ConnectTile, Record<string, z.ZodType>> = {
  connectedSms: zConnectedSmsConfigInput.shape,
  connectedTelegram: zConnectedTelegramConfigInput.shape,
}

// A sender field is required when the contract's schema refuses it blank, and optional when it takes
// blank (the From name, the configuration set): the one rule that puts a field up front or under
// Advanced settings, for every Provider.
export function senderFieldRequired(kind: ConnectTile, name: string) {
  const schema = senderShapes[kind][name]
  return schema !== undefined && !schema.safeParse('').success
}

// The config keys that are not a field a person fills in.
const NOT_FIELDS = new Set(['kind', 'connectionId', 'settings'])

// The paths, as a form that holds the sender names them, of the config fields that sit under
// Advanced settings: the ones senderFieldRequired does not ask for up front.
export function advancedConfigFields(tile: ConnectTile) {
  return Object.keys(senderShapes[tile])
    .filter((name) => !NOT_FIELDS.has(name) && !senderFieldRequired(tile, name))
    .map((name) => `config.${name}`)
}

const SENDER_CHANNELS = zIntegrationChannel.options

const CAPABILITY_OF_CHANNEL: Record<IntegrationChannel, ProviderCapability> = {
  email: 'emailSend',
  sms: 'smsSend',
  telegram: 'telegramBot',
}

// The use schema of the Provider's sender on the Channel, '' when it publishes none (ADR 0319).
export function senderUseSchema(provider: SiteProviderCatalogEntry, channel: IntegrationChannel) {
  return provider.useSchemas[CAPABILITY_OF_CHANNEL[channel]] ?? ''
}

// The Channels whose senders are drawn from the Provider's use schema: the ones it publishes a
// schema for that no typed kind serves for it.
export function genericSenderChannels(provider: SiteProviderCatalogEntry) {
  const tile = sendingProviderTile(provider)
  const typed = tile && CONNECTED_SENDER_CHANNEL[tile]
  return SENDER_CHANNELS.filter(
    (channel) => channel !== typed && senderUseSchema(provider, channel) !== '',
  )
}

export function usesConnectionSettings(setup: ProviderSetup) {
  return setup === 'accountSchema'
}

// Whether the app sets the Provider up with senders it draws from the Provider's use schemas: its
// account has the manifest's fields and no typed kind serves a Channel of it.
export function connectsGenerically(provider: SiteProviderCatalogEntry) {
  return (
    sendingProviderTile(provider) === undefined &&
    usesConnectionSettings(provider.setup) &&
    genericSenderChannels(provider).length > 0
  )
}

// Whether an account of the Provider takes a sender of the app's own: a typed kind's, or one drawn
// from a use schema.
export function takesSenders(provider: SiteProviderCatalogEntry) {
  return sendingProviderTile(provider) !== undefined || genericSenderChannels(provider).length > 0
}

export function sendingProviderTile(provider: SiteProviderCatalogEntry): ConnectTile | undefined {
  if (!usesConnectionSettings(provider.setup)) {
    return undefined
  }
  const typed = TYPED_SENDERS.get(provider.providerId)
  if (typed) {
    return provider.capabilities.includes(typed.capability) ? typed.tile : undefined
  }
  return provider.capabilities.includes('smsSend') ? 'connectedSms' : undefined
}

// The account fields up front and the ones under Advanced settings, by the one rule for every
// Provider: required with no default is up front. Defaults for secrets are ignored. The schema
// determines which fields the form draws (ADR 0307).
export function accountFieldSections(raw: string) {
  const { required = [], properties = {} } = parseSchema(raw)
  const names = Object.entries(properties)
  const isMain = ([name, field]: (typeof names)[number]) =>
    required.includes(name) &&
    (typeof field === 'boolean' || field.writeOnly || field.default === undefined)
  return {
    main: names.filter((entry) => isMain(entry)).map(([name]) => name),
    advanced: names.filter((entry) => !isMain(entry)).map(([name]) => name),
  }
}

const setupGuides = new Map([
  ['mailgun', docsLink('integration-mailgun')],
  ['plivo', docsLink('integration-plivo')],
  ['postmark', docsLink('integration-postmark')],
  ['ses', docsLink('integration-ses')],
  ['shopify', docsLink('integration-shopify')],
  ['smtp', docsLink('integration-smtp')],
  ['telegram', docsLink('integration-telegram')],
  ['twilio', docsLink('integration-twilio')],
  ['vonage', docsLink('integration-vonage')],
])

// setupGuide is our page about a Provider, or the manifest's own for one we do not ship.
export function setupGuide(entry: { providerId: string; documentationUrl: string }) {
  return setupGuides.get(entry.providerId) ?? entry.documentationUrl
}

// What a sender's SMS use schema form needs: the schema of a Connection's Provider, and the parts
// that hold its RJSF forms (ADR 0307).
export interface SmsSenderSetup {
  schemaFor: (connectionId: string) => string | undefined
  parts: SchemaParts
  validators: ReturnType<typeof useSchemaParts>['validators']
}

export function useSmsSenderSetup(workspaceId: string, enabled: boolean) {
  const query = useQuery({
    ...siteConnectionsCatalogOptions({ path: { workspaceId } }),
    enabled,
  })
  const connections = useQuery({
    ...siteConnectionsListOptions({ path: { workspaceId } }),
    enabled,
  })
  const schemas = useSchemaParts()
  return {
    ...schemas,
    failed: enabled && (query.isError || connections.isError),
    loading: enabled && (query.isPending || connections.isPending),
    schemaFor(connectionId: string) {
      const connection = connections.data?.find((item) => item.id === connectionId)
      const provider = query.data?.find((entry) => entry.providerId === connection?.providerId)
      return provider?.smsSendSchema || undefined
    },
  }
}
