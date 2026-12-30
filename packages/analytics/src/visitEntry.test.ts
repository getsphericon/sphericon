import { expect, onTestFinished, test, vi } from 'vitest'

import { isOtherSite } from './visitEntry.ts'

// A browser on another host than the test page's: it refuses a cookie for a suffix many sites share.
function refuseCookiesFor(suffix: RegExp): void {
  let cookies = ''
  const write = vi.spyOn(document, 'cookie', 'set').mockImplementation((cookie) => {
    cookies = suffix.test(cookie) ? cookies : cookie
  })
  const read = vi.spyOn(document, 'cookie', 'get').mockImplementation(() => cookies)
  onTestFinished(() => {
    write.mockRestore()
    read.mockRestore()
  })
}

test.each([
  ['the same host', 'https://www.shop.co.uk/cart', false],
  ['the parent domain', 'https://shop.co.uk/', false],
  ['another subdomain', 'https://pay.eu.shop.co.uk/', false],
  ['another site under the shared suffix', 'https://other.co.uk/', true],
  ['a host that only ends the same', 'https://myshop.co.uk/', true],
])('of a subdomain, %s', (_, address, other) => {
  refuseCookiesFor(/domain=co\.uk/)

  const found = isOtherSite(address, 'www.shop.co.uk')

  expect(found).toBe(other)
})
