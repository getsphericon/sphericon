import { expect, test } from 'vitest'

import { findLinks, rewriteLinks } from './links.ts'
import cases from './testdata/links.json' with { type: 'json' }

test.each(cases)('$text', ({ text, links, rewritten }) => {
  expect(findLinks(text)).toEqual(links)
  expect(rewriteLinks(text, () => '[link]')).toBe(rewritten)
})

test('the replacement receives each link in reading order', () => {
  const text = 'Shop https://a.example/x, then https://b.example/y. Bye'
  expect(rewriteLinks(text, (link) => `<${link}>`)).toBe(
    'Shop <https://a.example/x>, then <https://b.example/y>. Bye',
  )
})
