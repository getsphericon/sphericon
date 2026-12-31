import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import es from '../../locales/es/translation.json' with { type: 'json' }
import { getSitePublicPreferencesReadMockHandler } from '../generated/site-orval/site-consent/site-consent.msw.ts'
import { getSitePublicConfirmationsReadUrl } from '../generated/site-orval/site-consent/site-consent.ts'
import { getSiteInstanceGetReleaseMockHandler } from '../generated/site-orval/site-instance/site-instance.msw.ts'
import { getSiteSecondFactorGetStatusMockHandler } from '../generated/site-orval/site-second-factor/site-second-factor.msw.ts'
import {
  getSiteWorkspaceDeletionsListMockHandler,
  getSiteWorkspacesListMockHandler,
} from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { hex, workspace } from '../test/payloads.ts'
import { renderApp } from '../test/renderWithRouter.tsx'
import { worker } from '../test/worker.ts'

const brand = {
  accentColor: hex('1a73e8'),
  textColor: hex('202124'),
  backgroundColor: hex('ffffff'),
  bodyFont: 'Arial, sans-serif',
  buttonTextColor: hex('ffffff'),
  buttonRadius: 4,
  logoUrl: '',
}

// The browser prefers languages until the test ends.
function browserPrefers(...languages: string[]) {
  const preferred = vi.spyOn(navigator, 'languages', 'get').mockReturnValue(languages)
  onTestFinished(() => preferred.mockRestore())
}

// The reads of a Preference page's test link and of an open confirmation page.
function serveRecipientPages() {
  worker.use(
    getSitePublicPreferencesReadMockHandler({
      test: true,
      workspaceName: 'Acme',
      brand,
      channel: 'email',
      destination: { label: 'a***@example.com' },
      firstAction: { kind: 'everything' },
      sources: [{ source: { kind: 'everything' }, state: 'receiving', covered: false }],
      topics: [],
      hasContact: true,
      widening: 'unavailable',
    }),
    http.get(getSitePublicConfirmationsReadUrl(':token'), () =>
      HttpResponse.json({ expired: false, workspaceName: 'Acme', brand }),
    ),
  )
}

test('a browser that prefers Spanish reads the recipient pages in Spanish', async () => {
  browserPrefers('es-MX')
  serveRecipientPages()
  const { router } = await renderApp('/preferences?token=link')

  await expect.element(page.getByText(es.preferences.testLink)).toBeVisible()
  await expect.poll(() => document.title).toBe(`${es.preferences.title} · sphericon`)
  expect(document.documentElement.lang).toBe('es')

  await router.navigate({ to: '/confirm', search: { token: 'link' } })
  await expect
    .element(page.getByRole('button', { name: es.confirmSubscription.confirm }))
    .toBeVisible()
})

test.each([
  [['de', 'es'], 'es', es.confirmSubscription.confirm],
  [['de'], 'en', 'Confirm subscription'],
])(
  'a browser that prefers %s reads the confirmation page in %s',
  async (preferred, language, confirm) => {
    browserPrefers(...preferred)
    serveRecipientPages()
    await renderApp('/confirm?token=link')

    await expect.element(page.getByRole('button', { name: confirm })).toBeVisible()
    expect(document.documentElement.lang).toBe(language)
  },
)

test('a signed-in page keeps the Instance’s language', async () => {
  browserPrefers('es-MX')
  serveRecipientPages()
  worker.use(
    getSiteInstanceGetReleaseMockHandler({}),
    getSiteSecondFactorGetStatusMockHandler({
      enabled: false,
      pending: false,
      recoveryCodesRemaining: 0,
      passwordSet: true,
      identityProofFresh: false,
    }),
    getSiteWorkspacesListMockHandler([workspace({ id: '1', name: 'Acme' })]),
    getSiteWorkspaceDeletionsListMockHandler([]),
  )
  const { router } = await renderApp('/preferences?token=link')
  await expect.poll(() => document.documentElement.lang).toBe('es')

  await router.navigate({ to: '/account' })

  await expect.poll(() => document.title).toBe('Profile · sphericon')
  expect(document.documentElement.lang).toBe('en')
})
