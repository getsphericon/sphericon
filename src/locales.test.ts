import { camelCase } from 'es-toolkit'
import { expect, test } from 'vitest'

import en from '../locales/en/translation.json' with { type: 'json' }
import { InstanceActivityAction, WebhookOperationalAction } from './generated/site-orval/models.ts'
import { systemEventCatalogue } from './generated/systemEvents.ts'
import { PAGE_VIEW_ACTION } from './utils/systemEvents.ts'

function entries(node: unknown, path: string[] = []): [string, string][] {
  if (typeof node === 'string') {
    return [[path.join('.'), node]]
  }
  if (typeof node !== 'object' || node === null) {
    return []
  }
  return Object.entries(node).flatMap(([key, child]) => entries(child, [...path, key]))
}

// A quantity a string prints is `{{count, number}}` (#1022, ADR 0096): bare, it is written in the
// Instance's language whatever Regional format the User chose.
test('a count in a string is always written with the number format', () => {
  const bare = entries(en).filter(([, text]) => text.includes('{{count}}'))

  expect(bare.map(([key]) => key)).toEqual([])
})

test('every built-in event choice has a localized label and group', () => {
  const actions = [
    ...Object.keys(systemEventCatalogue),
    ...Object.values(WebhookOperationalAction),
    ...Object.values(InstanceActivityAction),
    PAGE_VIEW_ACTION,
  ]
  expect(Object.keys(en.eventActions).toSorted()).toEqual(
    actions.map((action) => camelCase(action)).toSorted(),
  )
  for (const { group } of Object.values(systemEventCatalogue)) {
    expect(en.eventActionGroups[group]).toBeTruthy()
  }
})
