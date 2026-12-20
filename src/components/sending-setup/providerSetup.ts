import { parseSchema } from '../../forms/schemaForm.ts'
import type {
  IntegrationChannel,
  ProviderCapability,
  ProviderSetup,
  SiteProviderCatalogEntry,
} from '../../generated/site/types.gen.ts'
import { zIntegrationChannel } from '../../generated/site/zod.gen.ts'
import { docsLink } from '../../utils/docs.ts'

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
// schema for (ADR 0319).
export function genericSenderChannels(provider: SiteProviderCatalogEntry) {
  return SENDER_CHANNELS.filter((channel) => senderUseSchema(provider, channel) !== '')
}

export function usesConnectionSettings(setup: ProviderSetup) {
  return setup === 'accountSchema'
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
  ['twilio', docsLink('integration-twilio')],
  ['vonage', docsLink('integration-vonage')],
])

// setupGuide is our page about a Provider, or the manifest's own for one we do not ship.
export function setupGuide(entry: { providerId: string; documentationUrl: string }) {
  return setupGuides.get(entry.providerId) ?? entry.documentationUrl
}
