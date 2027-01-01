import { expect, onTestFinished, test, vi } from 'vitest'

import { isOtherSite, maskAddress, maskPageView } from './pageAddress.ts'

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

test.each([
  ['the same host', 'https://www.shop.co.uk/invitations/t0ken?utm_source=a'],
  ['another subdomain', 'https://pay.eu.shop.co.uk/invitations/t0ken?utm_source=a'],
])('a mask writes the path of an address of %s', (_, address) => {
  refuseCookiesFor(/domain=co\.uk/)

  const masked = maskAddress(address, () => '/invitations/:token', 'www.shop.co.uk')

  expect(masked).toBe(address.replace('t0ken', ':token'))
})

test('a mask leaves the address of another site as it is', () => {
  refuseCookiesFor(/domain=co\.uk/)
  const address = 'https://other.co.uk/invitations/t0ken'

  const masked = maskAddress(address, () => '/', 'www.shop.co.uk')

  expect(masked).toBe(address)
})

test('a relative address of a page view is read against the page the call was made on', () => {
  const view = {
    url: '?step=2',
    path: '/invitations/t0ken',
    referrer: `//${location.host}/invitations/t0ken`,
  }

  const masked = maskPageView(
    view,
    (url) => url.pathname.replace('t0ken', ':token'),
    `${location.origin}/invitations/t0ken`,
  )

  expect(masked).toEqual({
    url: '/invitations/:token?step=2',
    path: '/invitations/:token',
    referrer: `//${location.host}/invitations/:token`,
  })
})

const maskInvitation = (url: URL) =>
  url.pathname.replace(/^\/invitations\/(?!start)[^/]+/, '/invitations/:token')

test('a relative referrer is read against the page of the call, not the address the view gives', () => {
  const view = { url: `${location.origin}/public/page`, path: '/public/page', referrer: 't0ken' }

  const masked = maskPageView(view, maskInvitation, `${location.origin}/invitations/start`)

  expect(masked).toEqual({ ...view, referrer: '/invitations/:token' })
})

test.each([
  [
    'a subdomain',
    'https://pay.shop.example/invitations/t0ken',
    'https://pay.shop.example/invitations/:token',
  ],
  [
    'the parent domain',
    'https://shop.example/invitations/t0ken',
    'https://shop.example/invitations/:token',
  ],
  [
    'another site',
    'https://search.example/invitations/t0ken',
    'https://search.example/invitations/t0ken',
  ],
])(
  'when the browser takes no cookie, a mask writes the path of %s as %s',
  (_, address, written) => {
    refuseCookiesFor(/./)

    const masked = maskAddress(address, maskInvitation, 'www.shop.example')

    expect(masked).toBe(written)
  },
)
