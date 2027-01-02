import { expect, test, vi } from 'vitest'

import {
  getTrackerConsent,
  identify,
  initTracking,
  onTrackerConsentChange,
  reset,
  setTrackerConsent,
  subscribeToPush,
  telegramStartLink,
  track,
  trackPageView,
  withVisitor,
} from './index.ts'

// A framework renders the page on its server with the module imported: there is no window, and a
// server's module state is shared by the requests of everyone.
test('on a server every call does nothing and sends nothing', async () => {
  const fetchStub = vi.fn<typeof fetch>()
  vi.stubGlobal('fetch', fetchStub)

  initTracking({ collectKey: 'ck_test', baseUrl: 'https://collect.example' })
  onTrackerConsentChange(() => undefined)()
  setTrackerConsent('granted')
  track('rendered')
  trackPageView({ path: '/', url: '/', title: '', referrer: '', locale: 'en' })
  await identify({ email: 'ada@example.com', identityToken: 'signed.by.server' })
  reset()
  const link = await telegramStartLink()
  const push = await subscribeToPush()
  const address = withVisitor('https://shop.example/')

  expect(typeof window).toBe('undefined')
  expect(getTrackerConsent()).toBe('pending')
  expect(link).toBeNull()
  expect(push).toBe('unavailable')
  expect(address).toBe('https://shop.example/')
  expect(fetchStub).not.toHaveBeenCalled()
})
