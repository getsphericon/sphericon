import { mergeTag, readsVariable } from '@sphericon/liquid'

import type { IntegrationChannel } from '../generated/site-orval/models.ts'

// The merge tags every send binds from the Contact's core fields (outboundmessages.Bindings, whose
// contactTag is the server's side of this vocabulary). A merge tag is no Condition attribute: the
// country tag renders the country's name, for one.
// It is an object because check:copies reads a list of these names as a copy of ContactAttribute.
const contactTag = {
  firstName: 'first_name',
  lastName: 'last_name',
  email: 'email',
  city: 'city',
  country: 'country',
  locale: 'locale',
} as const

export const CONTACT_TAGS = Object.values(contactTag)

// The Telegram start link of the message's Contact, on the Workspace's default Telegram bot: it
// renders empty when the Workspace has none. A token is issued only for a message that uses it.
const TELEGRAM_START_TAG = 'telegram_start_url'

// The source-scoped unsubscribe link a message may carry (ADR 0078, ADR 0255): on Telegram and SMS it
// opts the Destination out of the message's source on its Channel only; an email's footer links it.
const UNSUBSCRIBE_URL_TAG = 'unsubscribe_url'

// The Workspace's Postal address, in its country's layout, which an email's footer carries (ADR 0255).
const POSTAL_ADDRESS_TAG = 'postal_address'

// The same address on one line, its lines joined by a comma and a space.
const POSTAL_ADDRESS_LINE_TAG = 'postal_address_line'

// The tags of an email's footer, in the order the variable menu lists them.
const EMAIL_FOOTER_TAGS = [
  UNSUBSCRIBE_URL_TAG,
  POSTAL_ADDRESS_TAG,
  POSTAL_ADDRESS_LINE_TAG,
] as const

// The Liquid of a block as its render writes it, in order: its texts and addresses, and each
// variable as its merge tag.
function liquidOf(block: unknown): string[] {
  if (typeof block === 'string') {
    return [block]
  }
  if (typeof block !== 'object' || block === null) {
    return []
  }
  if ('type' in block && block.type === 'variable' && 'props' in block) {
    const { props } = block
    const named = typeof props === 'object' && props !== null && 'name' in props
    return named && typeof props.name === 'string' ? [mergeTag(props.name)] : []
  }
  return Object.values(block).flatMap((value) => liquidOf(value))
}

// Whether a block of a document (BlockNote's, as stored) uses a tag of the footer: a render of the
// block would read it (ADR 0255), as the server decides it. The name as text is none.
export function usesFooterTag(block: unknown): boolean {
  const source = liquidOf(block).join(' ')
  return EMAIL_FOOTER_TAGS.some((tag) => readsVariable(source, tag))
}

// A merge tag a message binds on its Channel, whoever sends it.
type ChannelTag =
  | (typeof CONTACT_TAGS)[number]
  | typeof TELEGRAM_START_TAG
  | typeof UNSUBSCRIBE_URL_TAG
  | typeof POSTAL_ADDRESS_TAG
  | typeof POSTAL_ADDRESS_LINE_TAG

// The action of the Event an Automation's Enrollment began on (#752). An Automation's messages bind
// that Event as `event`, the shape a Rule's HTTP action binds: `event.action` and `event.properties`.
export const EVENT = 'event'
const EVENT_ACTION_TAG = `${EVENT}.action`

// The Event a Wait for event of the name arrived on, which an Enrollment keeps for its later Steps
// (ADR 0136): they bind it as `awaited.<name>`, the shape of `event`. It renders nothing where the
// Enrollment keeps no copy.
export function awaitedEvent(name: string): string {
  return `awaited.${name}`
}

// The merge tag of the action of that Event.
export function awaitedActionTag(name: string): string {
  return `${awaitedEvent(name)}.action`
}

// The response an HTTP step of the name got, which an Enrollment keeps for its later Steps (ADR
// 0161): they bind it as `http.<name>`, its `status` and the JSON object its `body` carried. It
// renders nothing where the Enrollment keeps none.
export function httpResponse(name: string): string {
  return `http.${name}`
}

// The merge tag of the status of that response.
function httpStatusTag(name: string): string {
  return `${httpResponse(name)}.status`
}

// Where a source's properties are: an HTTP step's response holds them in its body, an Event in its
// properties.
function propertiesOf(source: string): string {
  return source.startsWith('http.') ? 'body' : 'properties'
}

const PLAIN_NAME = /^[A-Za-z_][A-Za-z0-9_]*$/

// A Liquid string literal has no escapes, and `}` would end the tag early.
const UNQUOTABLE = /["}]/

// Where a tag reads the properties of a source.
function eventProperties(source: string): string {
  return `${source}.${propertiesOf(source)}`
}

// The names the properties of a message's sources are under, as the editor's variable menu takes a
// property by its name: `event.properties.`, `http.<name>.body.`.
export function propertyPaths(sources: readonly string[]): string[] {
  return sources.map((source) => `${eventProperties(source)}.`)
}

// The merge tag of one property of an Event a message binds (`event`, or an awaitedEvent), or of
// one key of the body of an httpResponse: dotted for a plain name, bracketed for any other (a name
// with a space or a dash), null for a blank name or one a tag cannot quote.
export function propertyTag(source: string, name: string): string | null {
  const key = name.trim()
  if (key === '' || UNQUOTABLE.test(key)) {
    return null
  }
  const of = eventProperties(source)
  return PLAIN_NAME.test(key) ? `${of}.${key}` : `${of}["${key}"]`
}

// What a message binds beyond its Channel's tags: the merge tags of its surface, and the Events and
// responses whose properties it reads by name (PropertyTagInsert). A Broadcast's binds nothing more.
export interface BoundTags {
  tags: readonly string[]
  sources: readonly string[]
}

export const NOTHING_BOUND: BoundTags = { tags: [], sources: [] }

// What an Automation's message binds beyond the Contact's, given the names of the Wait for events
// and of the HTTP steps that can come before its Step: the merge tags of the Events' actions and of
// the responses' statuses, and the Events and responses whose properties it reads by name (`event`,
// then each `awaited.<name>`, then each `http.<name>`).
export function automationTags(awaited: readonly string[], http: readonly string[]): BoundTags {
  return {
    tags: [
      EVENT_ACTION_TAG,
      ...awaited.map((name) => awaitedActionTag(name)),
      ...http.map((name) => httpStatusTag(name)),
    ],
    sources: [
      EVENT,
      ...awaited.map((name) => awaitedEvent(name)),
      ...http.map((name) => httpResponse(name)),
    ],
  }
}

// What a Broadcast series' content binds beyond the Contact's (ADR 0135): every item of an issue as a
// ready list, how many there are, and the newest one's title, address and text. An author who wants
// another layout writes a loop over `feed.items`.
export const FEED_TAGS: BoundTags = {
  tags: [
    'feed.list',
    'feed.count',
    'feed.items.first.title',
    'feed.items.first.url',
    'feed.items.first.summary',
  ],
  sources: [],
}

// The tags a message binds on its Channel beyond the Contact's, keyed by every Channel as the
// server's renders bind them (outboundmessages): the Telegram start link where startLinkBinding runs
// (email, Telegram), listed before the surface's bound tags, and the unsubscribe link where it is
// bound (email, SMS, Telegram, WhatsApp), listed after them, with the email's Postal address tags.
const CHANNEL_OWN_TAGS: Record<
  IntegrationChannel,
  { before: readonly ChannelTag[]; after: readonly ChannelTag[] }
> = {
  email: { before: [TELEGRAM_START_TAG], after: EMAIL_FOOTER_TAGS },
  sms: { before: [], after: [UNSUBSCRIBE_URL_TAG] },
  telegram: { before: [TELEGRAM_START_TAG], after: [UNSUBSCRIBE_URL_TAG] },
  whatsapp: { before: [], after: [UNSUBSCRIBE_URL_TAG] },
}

// The merge tags a message on the Channel offers: the Contact's core fields (Bindings), the
// Channel's own and the surface's bound tags.
export function channelTags(channel: IntegrationChannel, bound: BoundTags): readonly string[] {
  const own = CHANNEL_OWN_TAGS[channel]
  return [...CONTACT_TAGS, ...own.before, ...bound.tags, ...own.after]
}

// The text with the merge tag typed over the field's selection, or after the text when the field is
// not mounted.
export function insertTag(
  text: string,
  field: HTMLTextAreaElement | HTMLInputElement | null,
  tag: string,
): string {
  const at = field?.selectionStart ?? text.length
  const end = field?.selectionEnd ?? at
  return `${text.slice(0, at)}${mergeTag(tag)}${text.slice(end)}`
}

// The href BlockNote's link toolbar gives a link typed as the unsubscribe link: it prefixes `https://`
// to any address without a scheme, so `{{ unsubscribe_url }}` comes out as
// `https://{{ unsubscribe_url }}`, which is no address. A link whose whole address is that tag is the
// tag alone (ADR 0218, ADR 0255); any other href is kept, `https://{{ shop_host }}` with its scheme.
export function withoutSchemeBeforeVariable(href: string): string {
  return href.replace(new RegExp(`^https?://(\\{\\{\\s*${UNSUBSCRIBE_URL_TAG}\\s*\\}\\})$`), '$1')
}
