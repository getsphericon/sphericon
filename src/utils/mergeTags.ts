import type { IntegrationChannel } from '../generated/site/types.gen.ts'

// The merge tags every send binds from the Contact's core fields (outboundmessages.Bindings, whose
// contactTag is the server's side of this vocabulary). A merge tag is no Condition attribute: the
// country tag renders the country's name, for one.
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
export const TELEGRAM_START_TAG = 'telegram_start_url'

// The source-scoped unsubscribe link a Telegram message or an SMS may carry (ADR 0078): it opts the
// Destination out of the message's source on its Channel only. Email keeps its footer.
export const UNSUBSCRIBE_URL_TAG = 'unsubscribe_url'

// A merge tag a message binds on its Channel, whoever sends it.
export type ChannelTag =
  | (typeof CONTACT_TAGS)[number]
  | typeof TELEGRAM_START_TAG
  | typeof UNSUBSCRIBE_URL_TAG

// The action of the Event an Automation's Enrollment began on (#752). An Automation's messages bind
// that Event as `event`, the shape a Rule's HTTP action binds: `event.action` and `event.properties`.
export const EVENT = 'event'
export const EVENT_ACTION_TAG = `${EVENT}.action`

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

// The merge tag of one property of an Event a message binds (`event`, or an awaitedEvent), or of
// one key of the body of an httpResponse: dotted for a plain name, bracketed for any other (a name
// with a space or a dash), null for a blank name or one a tag cannot quote.
export function propertyTag(source: string, name: string): string | null {
  const key = name.trim()
  if (key === '' || UNQUOTABLE.test(key)) {
    return null
  }
  const of = `${source}.${propertiesOf(source)}`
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

// The tags a message binds on its Channel beyond the Contact's, keyed by every Channel as the
// server's renders bind them (outboundmessages): the Telegram start link where startLinkBinding runs
// (email, Telegram), listed before the surface's bound tags, and the unsubscribe link where
// bindUnsubscribeURL runs (SMS, Telegram), listed after them.
const CHANNEL_OWN_TAGS: Record<
  IntegrationChannel,
  { before: readonly ChannelTag[]; after: readonly ChannelTag[] }
> = {
  email: { before: [TELEGRAM_START_TAG], after: [] },
  sms: { before: [], after: [UNSUBSCRIBE_URL_TAG] },
  telegram: { before: [TELEGRAM_START_TAG], after: [UNSUBSCRIBE_URL_TAG] },
}

// The merge tags a message on the Channel offers: the Contact's core fields (Bindings), the
// Channel's own and the surface's bound tags.
export function channelTags(channel: IntegrationChannel, bound: BoundTags): readonly string[] {
  const own = CHANNEL_OWN_TAGS[channel]
  return [...CONTACT_TAGS, ...own.before, ...bound.tags, ...own.after]
}

// A merge tag as it is written in a message's text, the Liquid output of the tag's name.
export function mergeTag(name: string): string {
  return `{{ ${name} }}`
}

// The text with the merge tag typed over the field's selection, or after the text when the field is
// not mounted.
export function insertTag(text: string, field: HTMLTextAreaElement | null, tag: string): string {
  const at = field?.selectionStart ?? text.length
  const end = field?.selectionEnd ?? at
  return `${text.slice(0, at)}${mergeTag(tag)}${text.slice(end)}`
}

// A merge tag a Preview fills in: each a message binds on its Channel, and the action of the Event
// an Automation's Enrollment began on.
type SampleTag = ChannelTag | typeof EVENT_ACTION_TAG

// The sample Contact a Preview resolves merge tags for, one value per tag it knows.
const SAMPLE_CONTACT: Record<SampleTag, string> = {
  first_name: 'Alex',
  last_name: 'Morgan',
  email: 'alex@example.com',
  city: 'Berlin',
  country: 'Germany',
  locale: 'en',
  [EVENT_ACTION_TAG]: 'order_placed',
  [UNSUBSCRIBE_URL_TAG]: 'https://example.com/e/u/…',
  [TELEGRAM_START_TAG]: 'https://t.me/your_bot?start=…',
}

const isSampleTag = (name: string): name is SampleTag => Object.hasOwn(SAMPLE_CONTACT, name)

const TAG = /\{\{\s*([\w.]+)\s*\}\}/g

// fillSampleTags writes the sample Contact's values where the text names a merge tag, each as the
// Channel writes a value (`encode`: Telegram escapes it for its HTML, an SMS takes it as it is); a
// tag the sample does not know renders empty, as an unbound one does.
export function fillSampleTags(text: string, encode = (value: string) => value): string {
  return text.replace(TAG, (_, name: string) =>
    encode(isSampleTag(name) ? SAMPLE_CONTACT[name] : ''),
  )
}
