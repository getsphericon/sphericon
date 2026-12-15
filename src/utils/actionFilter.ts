import type { ComboboxItem, ComboboxParsedItem, OptionsFilter } from '@mantine/core'

// actionFilter is the search of a picker of actions whose words wordsOf gives: an option matches by
// its words or by its code, so "spam" finds email.complained and "email.opened" finds Opened an
// email.
export function actionFilter(wordsOf: (option: ComboboxItem) => string): OptionsFilter {
  return ({ options, search }) => {
    const needle = search.trim().toLowerCase()
    if (needle === '') {
      return options
    }
    const matches = (option: ComboboxItem) =>
      [option.value, wordsOf(option)].some((text) => text.toLowerCase().includes(needle))
    // A grouped picker (useEventActionGroups) keeps each group with the options that match, and
    // leaves out a group with none.
    return options.flatMap((option): ComboboxParsedItem[] => {
      if (!('group' in option)) {
        return matches(option) ? [option] : []
      }
      const items = option.items.filter(matches)
      return items.length === 0 ? [] : [{ ...option, items }]
    })
  }
}

// labelledActionFilter is the search of a picker whose options carry their words as their label.
export const labelledActionFilter = actionFilter(({ label }) => label)
