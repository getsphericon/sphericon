import { useQuery } from '@tanstack/react-query'
import { omit } from 'es-toolkit'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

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

const text = z.object({ title: z.string().optional(), description: z.string().optional() })
const localized = text.extend({ 'x-i18n': z.record(z.string(), text).optional() })
const property = localized.extend({
  type: z.literal('string'),
  writeOnly: z.boolean().optional(),
  minLength: z.number().optional(),
  maxLength: z.number().optional(),
  pattern: z
    .string()
    .transform((pattern, ctx) => {
      try {
        return RegExp(pattern, 'u')
      } catch {
        ctx.addIssue({ code: 'custom', message: 'Invalid schema pattern' })
        return z.NEVER
      }
    })
    .optional(),
  default: z.string().optional(),
  enum: z.array(z.string()).optional(),
  // Known values of a field that takes any other too.
  examples: z.array(z.string()).optional(),
  'x-labels': z.record(z.string(), z.string()).optional(),
  'x-options': z
    .object({ source: z.string(), dependsOn: z.array(z.string()).default([]) })
    .optional(),
})

const objectSchema = localized.extend({
  type: z.literal('object'),
  properties: z.record(z.string(), property),
  required: z.array(z.string()).default([]),
})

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
const NOT_FIELDS = new Set(['kind', 'connectionId', 'dependencies'])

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
// ADR 0307), which the catalog still shows with the reason: set by what the Provider sends.
export function unsupportedSenderChannel(provider: SiteProviderCatalogEntry) {
  if (provider.setup !== 'unsupportedProvider') {
    return undefined
  }
  const channels: [ProviderCapability, IntegrationChannel][] = [
    ['emailSend', 'email'],
    ['smsSend', 'sms'],
    ['telegramBot', 'telegram'],
  ]
  return channels.find(([capability]) => provider.capabilities.includes(capability))?.[1]
}

export function sendingProviderTile(provider: SiteProviderCatalogEntry) {
  const setup = senderSetups.get(provider.setup)
  return setup && provider.capabilities.includes(setup.capability) ? setup.tile : undefined
}

// The account fields up front and the ones under Advanced settings, by the one rule for every
// Provider: required with no default is up front. Only `required` and `default` are read: what the
// fields are is for the schema's form (ADR 0307).
const accountManifest = z.object({
  required: z.array(z.string()).default([]),
  properties: z
    .record(z.string(), z.object({ default: z.unknown().optional() }).loose())
    .default({}),
})

export function accountFieldSections(raw: string) {
  const { required, properties } = accountManifest.parse(raw === '' ? {} : JSON.parse(raw))
  const names = Object.entries(properties)
  const isMain = ([name, field]: (typeof names)[number]) =>
    required.includes(name) && field.default === undefined
  return {
    main: names.filter((entry) => isMain(entry)).map(([name]) => name),
    advanced: names.filter((entry) => !isMain(entry)).map(([name]) => name),
  }
}

// A field's description from the manifest, for a form that asks for the value by a field of its
// own (a store's address is the `account` of the write, not a key of an `authorization`).
export function fieldDescription(raw: string, name: string) {
  const described = z.object({
    properties: z.record(z.string(), z.object({ description: z.string().optional() }).loose()),
  })
  try {
    return described.safeParse(JSON.parse(raw)).data?.properties[name]?.description
  } catch {
    return undefined
  }
}

export type SetupField = z.output<typeof property>

export function readSetup(raw: string | undefined) {
  if (!raw) {
    return undefined
  }
  try {
    const decoded: unknown = JSON.parse(raw)
    return objectSchema.safeParse(decoded).data
  } catch {
    return undefined
  }
}

export function setupText(item: z.output<typeof localized>, language: string) {
  const translations = item['x-i18n']
  const full = translations?.[language]
  const base = translations?.[language.split('-')[0] ?? language]
  return {
    title: full?.title ?? base?.title ?? translations?.en?.title ?? item.title,
    description:
      full?.description ?? base?.description ?? translations?.en?.description ?? item.description,
  }
}

// setupChoice is the name a person reads for a value the manifest lists.
function setupChoice(field: SetupField, value: string) {
  return field['x-labels']?.[value] ?? value
}

export function setupChoices(field: SetupField) {
  return (field.enum ?? []).map((value) => ({ value, label: setupChoice(field, value) }))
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

export function validSetupValue(field: SetupField, value: string, required: boolean) {
  if (!value.trim() && required) {
    return false
  }
  if (value.length === 0) {
    return true
  }
  const length = value.match(/./gsu)?.length ?? 0
  return (
    length >= (field.minLength ?? 0) &&
    length <= (field.maxLength ?? Number.POSITIVE_INFINITY) &&
    (!field.enum || field.enum.includes(value)) &&
    (!field.pattern || field.pattern.test(value))
  )
}

export function useSmsSenderSetup(workspaceId: string, enabled: boolean) {
  const { t } = useTranslation()
  const query = useQuery({
    ...siteConnectionsCatalogOptions({ path: { workspaceId } }),
    enabled,
  })
  const connections = useQuery({
    ...siteConnectionsListOptions({ path: { workspaceId } }),
    enabled,
  })
  function fieldsFor(connectionId: string) {
    const connection = connections.data?.find((item) => item.id === connectionId)
    const provider = query.data?.find((entry) => entry.providerId === connection?.providerId)
    return readSetup(provider?.smsSendSchema)?.properties
  }

  return {
    fieldsFor,
    refine(config: { kind: string; from?: string; connectionId?: string }, ctx: z.RefinementCtx) {
      if (config.kind !== 'connectedSms') {
        return
      }
      const field = fieldsFor(config.connectionId ?? '')?.from
      if (!field || !validSetupValue(field, config.from?.trim() ?? '', true)) {
        ctx.addIssue({
          code: 'custom',
          path: ['config', 'from'],
          message: t(($) => $.settings.connections.invalidSetting),
        })
      }
    },
  }
}
