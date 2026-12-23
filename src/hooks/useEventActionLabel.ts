import type { ComboboxItem, OptionsFilter } from '@mantine/core'
import { camelCase } from 'es-toolkit'
import { useCallback } from 'react'
import { useTranslation } from 'react-i18next'

import {
  ChannelStateChannel,
  InstanceActivityAction,
  WebhookOperationalAction,
} from '../generated/site-orval/models.ts'
import { systemEventCatalogue } from '../generated/systemEvents.ts'
import { actionFilter } from '../utils/actionFilter.ts'
import type { CodeKey } from '../utils/codeKey.ts'
import { PAGE_VIEW_ACTION } from '../utils/systemEvents.ts'
import type { WordedAction } from '../utils/systemEvents.ts'

type WordedActionKey = CodeKey<WordedAction | InstanceActivityAction | WebhookOperationalAction>

// The groups a picker of Event actions shows, in this order: the System events by what they happen
// on (the Contact, each Channel, an Automation, the website, the Workspace), then the customer's
// own actions.
const EVENT_ACTION_GROUPS = [
  'contact',
  ...Object.values(ChannelStateChannel),
  'automation',
  'message',
  'website',
  'workspace',
  'custom',
] as const

type EventActionGroupKey = (typeof EVENT_ACTION_GROUPS)[number]

// The actions the app words, with the group each is shown in. Any other is a customer's own, shown
// as tracked even when its name happens to camel-case to a worded one's key (`message_sent`).
const wordedActions = new Map<string, EventActionGroupKey>([
  ...Object.entries(systemEventCatalogue).map(([action, { group }]) => [action, group] as const),
  [PAGE_VIEW_ACTION, 'website'],
  ...[...Object.values(WebhookOperationalAction), ...Object.values(InstanceActivityAction)].map(
    (action) => [action, 'workspace'] as const,
  ),
])

const wordedKeys = new Set<string>([...wordedActions.keys()].map((action) => camelCase(action)))

const isWordedKey = (key: string): key is WordedActionKey => wordedKeys.has(key)

// useEventActionLabel names an Event action for a person: an action the system records (`email.*`,
// `marketing.*`, `contact.*`, `automation.*`, `telegram.*`, `sms.*`, and the bus's `audit.entry` a webhook subscribes to)
// and the first-party tracker's `page.view` by its words, any other action as it was tracked. The
// action itself stays what is stored, filtered and sent; only the screen shows the words, kept
// under the action's CodeKey, which the compiler checks for every worded action.
export function useEventActionLabel() {
  const { t } = useTranslation()
  return useCallback(
    // Only the one key is read: a label is drawn per row, and `returnObjects` translates them all.
    (action: string): string => {
      const key = camelCase(action)
      return wordedActions.has(action) && isWordedKey(key) ? t(($) => $.eventActions[key]) : action
    },
    [t],
  )
}

// useEventActionFilter is the search of a picker of Event actions: an option matches by its words or
// by its code.
export function useEventActionFilter(): OptionsFilter {
  const labelOf = useEventActionLabel()
  return actionFilter(({ value }) => labelOf(value))
}

const groupOf = (action: string): EventActionGroupKey => wordedActions.get(action) ?? 'custom'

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
