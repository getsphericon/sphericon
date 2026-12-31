import { expect, test } from 'vitest'

import { flatten, problems } from './translations.ts'

const complete = {
  en: { 'page.title': 'Hello {{name}}' },
  ru: { 'page.title': 'Good day, {{name}}' },
  es: { 'page.title': 'Hola, {{name}}' },
}

test('complete catalogs have no problem', () => {
  expect(problems(complete)).toEqual([])
})

test('a catalog that lacks a key fails', () => {
  expect(problems({ ...complete, es: {} })).toEqual(['es lacks page.title'])
})

test('a catalog with a key English does not have fails', () => {
  const extra = { ...complete, ru: { ...complete.ru, 'page.gone': 'Old' } }
  expect(problems(extra)).toEqual(['ru has page.gone, which English does not'])
})

test('a translation that loses an interpolation fails', () => {
  const lost = { ...complete, ru: { 'page.title': 'Good day' } }
  expect(problems(lost)).toEqual(['ru fills page.title with [], English with [name]'])
})

test('a plural text is wanted in every form of each language', () => {
  const catalogs = {
    en: { n_one: '{{count}} day', n_other: '{{count}} days' },
    // Russian has a form of its own, few; the words themselves are not checked.
    ru: { n_one: '{{count}} one', n_few: '{{count}} few', n_other: '{{count}} other' },
    es: { n_one: '{{count}} día', n_many: '{{count}} días', n_other: '{{count}} días' },
  }
  expect(problems(catalogs)).toEqual(['ru lacks n_many'])
})

test('the plural objects of the server’s catalog read as plural keys', () => {
  expect(flatten({ 'errors.n': { one: '{{.Count}} day', other: '{{.Count}} days' } })).toEqual({
    'errors.n_one': '{{.Count}} day',
    'errors.n_other': '{{.Count}} days',
  })
})

test('a key that only ends like a plural form is a text of its own', () => {
  const catalogs = { en: { too_many: 'Too many' }, ru: { too_many: 'Over the limit' }, es: {} }
  expect(problems(catalogs)).toEqual(['es lacks too_many'])
})

test('a text that is its own key, as extraction leaves one nobody wrote, fails', () => {
  const unwritten = { ...complete, en: { 'page.title': 'page.title' } }
  expect(problems(unwritten)).toContain('en writes page.title as its own key')
})
