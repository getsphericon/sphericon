import type { OptionsFilter } from '@mantine/core'
import { camelCase } from 'es-toolkit'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { SystemEventAction } from '../generated/site/types.gen.ts'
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
