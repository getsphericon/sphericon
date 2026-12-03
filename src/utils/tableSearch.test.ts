import { expect, test } from 'vitest'

import { draftAfterNavigation } from './tableSearch.ts'

test('its own navigation keeps the text typed while it was on its way', () => {
  expect(draftAfterNavigation('acme co', 'acme', { term: 'acme' })).toBe('acme co')
})

test('its own clearing navigation keeps the input empty', () => {
  expect(draftAfterNavigation('', undefined, { term: undefined })).toBe('')
})

test('a Clear filter takes the term out and drops the text pending after it', () => {
  expect(draftAfterNavigation('acme co', undefined, null)).toBe('')
})

test('Back or a link shows the term of the route', () => {
  expect(draftAfterNavigation('acme', 'ac', null)).toBe('ac')
})

test('a change that lands with another term than the one sent comes from outside', () => {
  expect(draftAfterNavigation('acme', 'other', { term: 'acme' })).toBe('other')
})

test('a change to the term the input shows keeps its spaces', () => {
  expect(draftAfterNavigation(' acme ', 'acme', null)).toBe(' acme ')
})
