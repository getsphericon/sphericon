// PROTOTYPE, never merged. The rows are the real list; the four Channels the app cannot send
// through yet get an invented state, fixed by the Contact's id. Nothing here is saved.
import {
  IconBrandTelegram,
  IconBrandWhatsapp,
  IconBrowser,
  IconDeviceMobile,
  IconMail,
  IconMessage,
  IconWorld,
} from '@tabler/icons-react'

import type { ChannelState, SiteContactListItem } from '../../../generated/site-orval/models.ts'

export const CHANNELS = [
  { id: 'email', label: 'Email', icon: IconMail },
  { id: 'sms', label: 'SMS', icon: IconMessage },
  { id: 'telegram', label: 'Telegram', icon: IconBrandTelegram },
  { id: 'whatsapp', label: 'WhatsApp', icon: IconBrandWhatsapp },
  { id: 'web_push', label: 'Web push', icon: IconBrowser },
  { id: 'mobile_push', label: 'Mobile push', icon: IconDeviceMobile },
  { id: 'site', label: 'Site', icon: IconWorld },
] as const

export type ProtoChannel = (typeof CHANNELS)[number]['id']

interface ProtoState {
  id: ChannelState
  label: string
  color: string
}

const NO_DESTINATION: ProtoState = { id: 'none', label: 'No destination', color: 'gray' }

export const STATES: ProtoState[] = [
  { id: 'may_receive', label: 'Can receive', color: 'teal' },
  { id: 'needs_confirmation', label: 'Needs confirmation', color: 'yellow' },
  { id: 'opted_out', label: 'Opted out', color: 'red' },
  { id: 'suppressed', label: 'Suppressed', color: 'red' },
  NO_DESTINATION,
]

export const stateOf = (id: ChannelState) =>
  STATES.find((state) => state.id === id) ?? NO_DESTINATION
export const channelOf = (id: ProtoChannel) =>
  CHANNELS.find((channel) => channel.id === id) ?? CHANNELS[0]

export type ProtoContact = SiteContactListItem & { states: Record<ProtoChannel, ChannelState> }

// Mostly absent, as such Channels are in a real base.
const INVENTED: ChannelState[] = [
  'none',
  'may_receive',
  'none',
  'none',
  'opted_out',
  'none',
  'may_receive',
  'none',
  'none',
  'suppressed',
  'none',
]

export function withStates(contact: SiteContactListItem): ProtoContact {
  let seed = 7
  for (const char of contact.id) {
    seed = seed * 31 + (char.codePointAt(0) ?? 0)
  }
  const pick = (salt: number) => INVENTED[Math.abs(seed + salt * 5) % INVENTED.length] ?? 'none'
  return {
    ...contact,
    states: {
      email: contact.emailState,
      sms: contact.smsState,
      telegram: contact.telegramState,
      whatsapp: pick(1),
      web_push: pick(2),
      mobile_push: pick(4),
      // A known Contact is itself the destination on the site.
      site: contact.subjectId ? 'may_receive' : 'none',
    },
  }
}

export interface ChannelFilterValue {
  channel: ProtoChannel | 'any'
  states: ChannelState[]
}

export function matches(contact: ProtoContact, filter: ChannelFilterValue | null): boolean {
  if (!filter || filter.states.length === 0) {
    return true
  }
  return filter.channel === 'any'
    ? CHANNELS.some(({ id }) => filter.states.includes(contact.states[id]))
    : filter.states.includes(contact.states[filter.channel])
}
