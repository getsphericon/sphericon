import { useQuery } from '@tanstack/react-query'
import { omit } from 'es-toolkit'
import * as z from 'zod'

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
  zSiteConnectedSesConfigInput,
  zSiteConnectedSmtpConfigInput,
} from '../../generated/site/zod.gen.ts'
import { docsLink } from '../../utils/docs.ts'

export type ConnectTile = 'connectedSes' | 'connectedSmtp' | 'connectedSms' | 'connectedTelegram'

export const CONNECTED_SENDER_CHANNEL: Record<ConnectTile, IntegrationChannel> = {
  connectedSes: 'email',
  connectedSmtp: 'email',
  connectedSms: 'sms',
  connectedTelegram: 'telegram',
}

const senderSetups = new Map<ProviderSetup, { tile: ConnectTile; capability: ProviderCapability }>([
  ['ses', { tile: 'connectedSes', capability: 'emailSend' }],
  ['smtp', { tile: 'connectedSmtp', capability: 'emailSend' }],
  ['telegram', { tile: 'connectedTelegram', capability: 'telegramBot' }],
  ['sms', { tile: 'connectedSms', capability: 'smsSend' }],
])

const senderShapes: Record<ConnectTile, Record<string, z.ZodType>> = {
  connectedSes: zSiteConnectedSesConfigInput.shape,
  connectedSmtp: zSiteConnectedSmtpConfigInput.shape,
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

// The sender's config as a form checks it before its account is saved: the contract's schema
// without the account's id, which the first write returns.
export function unsavedAccountConfig(tile: ConnectTile) {
  return z.object(omit(senderShapes[tile], ['connectionId']))
}

export function usesConnectionSettings(setup: ProviderSetup) {
  return senderSetups.has(setup)
}

// The Channel of a Provider the app cannot set up (its manifest's setup is one the server refused,
// ADR 0307), which the catalog still shows with the reason: the Channel of the first sender setup
// whose capability the Provider has, from the same table that draws a sender's tile.
export function unsupportedSenderChannel(provider: SiteProviderCatalogEntry) {
  if (provider.setup !== 'unsupportedProvider') {
    return undefined
  }
  const setup = [...senderSetups.values()].find(({ capability }) =>
    provider.capabilities.includes(capability),
  )
  return setup && CONNECTED_SENDER_CHANNEL[setup.tile]
}

export function sendingProviderTile(provider: SiteProviderCatalogEntry) {
  const setup = senderSetups.get(provider.setup)
  return setup && provider.capabilities.includes(setup.capability) ? setup.tile : undefined
}

// The account fields up front and the ones under Advanced settings, by the one rule for every
// Provider: required with no default is up front. What the fields are is for the schema's form
// (ADR 0307).
export function accountFieldSections(raw: string) {
  const { required = [], properties = {} } = parseSchema(raw)
  const names = Object.entries(properties)
  const isMain = ([name, field]: (typeof names)[number]) =>
    required.includes(name) && (typeof field === 'boolean' || field.default === undefined)
  return {
    main: names.filter((entry) => isMain(entry)).map(([name]) => name),
    advanced: names.filter((entry) => !isMain(entry)).map(([name]) => name),
  }
}

// A field's description from the manifest, for a form that asks for the value by a field of its
// own (a store's address is the `account` of the write, not a key of an `authorization`).
export function fieldDescription(raw: string, name: string) {
  try {
    const field = parseSchema(raw).properties?.[name]
    return typeof field === 'object' ? field.description : undefined
  } catch {
    return undefined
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

export function useSmsSenderSetup(workspaceId: string, enabled: boolean): SmsSenderSetup {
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
    schemaFor(connectionId) {
      const connection = connections.data?.find((item) => item.id === connectionId)
      const provider = query.data?.find((entry) => entry.providerId === connection?.providerId)
      return provider?.smsSendSchema || undefined
    },
  }
}
