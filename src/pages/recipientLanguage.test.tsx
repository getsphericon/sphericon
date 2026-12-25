import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test, vi } from 'vitest'
import { page } from 'vitest/browser'

import { getSitePublicPreferencesReadMockHandler } from '../generated/site-orval/site-consent/site-consent.msw.ts'
import { getSitePublicConfirmationsReadUrl } from '../generated/site-orval/site-consent/site-consent.ts'
import { getSiteInstanceGetReleaseMockHandler } from '../generated/site-orval/site-instance/site-instance.msw.ts'
import { getSiteSecondFactorGetStatusMockHandler } from '../generated/site-orval/site-second-factor/site-second-factor.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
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

test.each([
  {
    preferred: 'ru-RU',
    language: 'ru',
    preferences: 'Настройки сообщений',
    testLink: 'Это тестовая ссылка.',
    confirm: 'Подтвердить подписку',
  },
  {
    preferred: 'es-MX',
    language: 'es',
    preferences: 'Preferencias de mensajes',
    testLink: 'Este es un enlace de prueba.',
    confirm: 'Confirmar suscripción',
  },
])(
  'a browser that prefers $preferred reads the recipient pages in $language',
  async ({ preferred, language, preferences, testLink, confirm }) => {
    browserPrefers(preferred)
    serveRecipientPages()
    const { router } = await renderApp('/preferences?token=link')

    await expect.element(page.getByText(testLink)).toBeVisible()
    await expect.poll(() => document.title).toBe(`${preferences} · sphericon`)
    expect(document.documentElement.lang).toBe(language)

    await router.navigate({ to: '/confirm', search: { token: 'link' } })
    await expect.element(page.getByRole('button', { name: confirm })).toBeVisible()
  },
)

test.each([
  [['de', 'ru'], 'ru', 'Подтвердить подписку'],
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
  browserPrefers('ru-RU')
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
  )
  const { router } = await renderApp('/preferences?token=link')
  await expect.poll(() => document.documentElement.lang).toBe('ru')

  await router.navigate({ to: '/account' })

  await expect.poll(() => document.title).toBe('Profile · sphericon')
  expect(document.documentElement.lang).toBe('en')
})
