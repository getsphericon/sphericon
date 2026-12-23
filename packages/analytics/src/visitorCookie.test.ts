import { expect, test } from 'vitest'

import { cookieDomains } from './visitorCookie.ts'

test.each([
  ['example.com', ['example.com', undefined]],
  ['shop.example.com', ['example.com', 'shop.example.com', undefined]],
  [
    'www.shop.example.co.uk',
    ['co.uk', 'example.co.uk', 'shop.example.co.uk', 'www.shop.example.co.uk', undefined],
  ],
  ['localhost', [undefined]],
  ['192.0.2.10', [undefined]],
  ['[2001:db8::1]', [undefined]],
])('a cookie of %s tries the widest domain first', (host, expected) => {
  const domains = cookieDomains(host)

  expect(domains).toEqual(expected)
})
