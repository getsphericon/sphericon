import { locators } from 'vitest/browser'
import type { Locator } from 'vitest/browser'

import type { Screen } from './renderWithProviders.tsx'

declare module 'vitest/browser' {
  interface LocatorSelectors {
    // The value of a setting (src/pages/workspace/settings/Setting.tsx): the DataList definition
    // after the term that is its label.
    getBySetting(label: string): Locator
  }
}

// ARIA prohibits naming a term or a definition, so no role query finds a DataList's value by its
// label: this one walks from the term to its definition, as a reader of the list does.
locators.extend({
  getBySetting(label: string) {
    return `xpath=.//dt[normalize-space()=${JSON.stringify(label)}]/following-sibling::dd[1]`
  },
})

// A setting of a settings page: its value, found by its label.
export const settingOf = (screen: Screen, label: string) => screen.getBySetting(label)
