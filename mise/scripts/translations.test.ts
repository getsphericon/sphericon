import { expect, test } from 'vitest'

import { problems } from './translations.ts'

const complete = {
  en: { 'page.title': 'Hello {{name}}', 'console.title': 'Settings' },
  ru: { 'page.title': 'Привет, {{name}}' },
  es: { 'page.title': 'Hola, {{name}}' },
}

test('a text of the console alone needs no translation', () => {
  expect(problems(complete, ['page.'])).toEqual([])
})

test('a recipients’ text that lacks a language fails', () => {
  expect(problems({ ...complete, es: {} }, ['page.'])).toEqual(['es lacks page.title'])
})

test('a text one language has is wanted in every other', () => {
  expect(problems({ ...complete, es: {} }, [])).toEqual(['es lacks page.title'])
})

test('a translation that loses an interpolation fails', () => {
  const lost = { ...complete, ru: { 'page.title': 'Привет' } }
  expect(problems(lost, ['page.'])).toEqual(['ru fills page.title with [], English with [name]'])
})

test('a plural text is wanted in every form of each language', () => {
  const catalogs = {
    en: { n_one: '{{count}} day', n_other: '{{count}} days' },
    ru: { n_one: '{{count}} день', n_few: '{{count}} дня', n_other: '{{count}} дня' },
    es: { n_one: '{{count}} día', n_many: '{{count}} días', n_other: '{{count}} días' },
  }
  expect(problems(catalogs, [])).toEqual(['ru lacks n_many'])
})
