import type { ComboboxItem, OptionsFilter } from '@mantine/core'
import { camelCase } from 'es-toolkit'
import { useCallback, useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { ChannelStateChannel, SystemEventAction } from '../generated/site/types.gen.ts'
import { actionFilter } from '../utils/actionFilter.ts'
import type { CodeKey } from '../utils/codeKey.ts'
import { AUDIT_ENTRY_EVENT, PAGE_VIEW_ACTION } from '../utils/systemEvents.ts'
import type { WordedAction } from '../utils/systemEvents.ts'

type WordedActionKey = CodeKey<WordedAction>

// The actions the app words. Any other is a customer's own, shown as tracked even when its name
// happens to camel-case to a worded one's key (`email_sent`).
const wordedActions = new Set<string>([
  ...Object.values(SystemEventAction),
  PAGE_VIEW_ACTION,
  AUDIT_ENTRY_EVENT,
])

// useEventActionLabel names an Event action for a person: an action the system records (`email.*`,
// `marketing.*`, `contact.*`, `automation.*`, `telegram.*`, `sms.*`, and the bus's `audit.entry` a webhook subscribes to)
// and the first-party tracker's `page.view` by its words, any other action as it was tracked. The
// action itself stays what is stored, filtered and sent; only the screen shows the words, kept
// under the action's CodeKey, which the compiler checks for every worded action.
export function useEventActionLabel() {
  const { t } = useTranslation()
  return useMemo(() => {
    const words: Record<WordedActionKey, string> = t(($) => $.eventActions, { returnObjects: true })
    const worded = (key: string): key is WordedActionKey => Object.hasOwn(words, key)
    return (action: string): string => {
      const key = camelCase(action)
      return wordedActions.has(action) && worded(key) ? words[key] : action
    }
  }, [t])
}

// useEventActionFilter is the search of a picker of Event actions: an option matches by its words or
// by its code.
export function useEventActionFilter(): OptionsFilter {
  const labelOf = useEventActionLabel()
  return actionFilter(({ value }) => labelOf(value))
}

// The channel a System event's code starts with (`email.opened`), for every action the app words.
type ActionChannel<A extends string> = A extends `${infer Channel}.${string}` ? Channel : never

// The groups a picker of Event actions shows, in this order: the System events by what they happen
// on (the Contact, each Channel, an Automation, the website, the Workspace), then the customer's
// own actions.
const EVENT_ACTION_GROUPS = [
  'contact',
  ...Object.values(ChannelStateChannel),
  'automation',
  'website',
  'workspace',
  'custom',
] as const
type EventActionGroupKey = (typeof EVENT_ACTION_GROUPS)[number]

// The group of each worded action's channel; the compiler checks that every channel has one.
const channelGroups: Record<ActionChannel<WordedAction>, EventActionGroupKey> = {
  contact: 'contact',
  marketing: 'contact',
  email: ChannelStateChannel.EMAIL,
  sms: ChannelStateChannel.SMS,
  telegram: ChannelStateChannel.TELEGRAM,
  automation: 'automation',
  page: 'website',
  onsite_form: 'website',
  audit: 'workspace',
}

const isChannel = (channel: string): channel is keyof typeof channelGroups =>
  Object.hasOwn(channelGroups, channel)

function groupOf(action: string): EventActionGroupKey {
  const channel = action.slice(0, action.indexOf('.'))
  return wordedActions.has(action) && isChannel(channel) ? channelGroups[channel] : 'custom'
}

export interface EventActionGroup {
  group: string
  items: ComboboxItem[]
}

// useEventActionGroups sorts the options of a picker of Event actions into groups (Mantine's
// `{ group, items }` data): the System events by channel and by their words, the customer's own
// actions last and by their code. A group with no action is left out.
export function useEventActionGroups() {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  return useCallback(
    (actions: Iterable<string>): EventActionGroup[] => {
      const grouped = Map.groupBy(new Set(actions), groupOf)
      return EVENT_ACTION_GROUPS.flatMap((key) => {
        const items = (grouped.get(key) ?? [])
          .map((value) => ({ value, label: labelOf(value) }))
          .toSorted((a, b) => a.label.localeCompare(b.label))
        return items.length === 0 ? [] : [{ group: t(($) => $.eventActionGroups[key]), items }]
      })
    },
    [t, labelOf],
  )
}

// useSortedEventActions is useEventActionGroups' order for a picker that shows no groups (a data
// grid's filter): one list, the System events first.
export function useSortedEventActions() {
  const groups = useEventActionGroups()
  return useCallback(
    (actions: Iterable<string>): ComboboxItem[] => groups(actions).flatMap(({ items }) => items),
    [groups],
  )
}

// codeGroups is the data of useEventActionGroups for a field whose value is the code itself (an
// Autocomplete, a TagsInput): such a field puts an option's label in its value, so its options carry
// the code alone, worded by their renderOption (EventActionOption) and searched by
// useEventActionFilter.
export function codeGroups(groups: EventActionGroup[]) {
  return groups.map(({ group, items }) => ({ group, items: items.map(({ value }) => value) }))
}
