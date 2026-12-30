import { expect, test } from 'vitest'

import type { ProviderCategory } from '../generated/site-orval/models.ts'
import { catalogGroups } from './catalogGroups.ts'
import type { CatalogService } from './catalogGroups.ts'

const commerce = { id: 'commerce', title: 'Commerce' }
const crm = { id: 'crm', title: 'CRM' }

function service(name: string, categories: ProviderCategory[], description = ''): CatalogService {
  return { entry: { displayName: name, categories }, description }
}

const store = service('Example Store', [commerce, crm], 'Sells things')
const sales = service('Example Sales', [crm], 'Keeps DEALS')
const own = service('Own adapter', [])
const second = service('Second Store', [commerce])
const SERVICES = [own, store, sales, second]

function grouped(query: string) {
  const groups = catalogGroups(SERVICES, {
    query,
    locale: 'en',
    title: (category) => category?.title ?? 'Other',
  })
  return groups.map(({ title, services }) => [title, services])
}

test('a service is once, under its first Category, and one with none is in the last group', () => {
  expect(grouped('')).toEqual([
    ['Commerce', [store, second]],
    ['CRM', [sales]],
    ['Other', [own]],
  ])
})

test.each([
  {
    name: 'a part of a name in any case',
    query: 'sTOR',
    found: [['Commerce', [store, second]]],
  },
  { name: 'a part of a description', query: 'deals', found: [['CRM', [sales]]] },
  { name: 'spaces around the text', query: '  own ', found: [['Other', [own]]] },
  { name: 'a text nothing holds', query: 'absent', found: [] },
])('the search by $name narrows the groups', ({ query, found }) => {
  expect(grouped(query)).toEqual(found)
})
