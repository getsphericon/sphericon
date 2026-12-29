import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test } from 'vitest'

import type { SiteCompleteConnectionOAuthInput } from '../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsCreateOAuthAttemptCompletionMockHandler,
} from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteConnectionsCreateOAuthAttemptCompletionUrl } from '../../generated/site-orval/site-connections/site-connections.ts'
import { Route } from '../../routes/oauth/provider.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { connection } from '../../test/sendingProviders.ts'
import { worker } from '../../test/worker.ts'
import { clearStoreOAuth, rememberStoreOAuth } from '../../utils/storeOAuth.ts'
import { ProviderOAuthPage } from './provider.tsx'

test('an interrupted authorization can return to Data sources and restart setup', async () => {
  const { screen } = await renderWithRouter(
    <ProviderOAuthPage />,
    withSearch(routeMount(Route), { state: '101.attempt', error: 'access_denied' }),
  )
  await expect.element(screen.getByText('The authorization was not saved')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Save authorization' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Back to Data sources' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources')
  await expectAccessible()
})

test('a successful authorization returns the member to the Data source', async () => {
  const id = testId(45)
  worker.use(getSiteConnectionsCatalogMockHandler([]))
  const callbackQuery = 'state=101.attempt&code=provider%2fcode&note=one+two'
  worker.use(
    http.post<{ workspaceId: string }, SiteCompleteConnectionOAuthInput>(
      getSiteConnectionsCreateOAuthAttemptCompletionUrl(':workspaceId'),
      async ({ request }) => {
        expect(await request.json()).toEqual({ callbackQuery })
        return HttpResponse.json({
          id,
          name: 'Test store',
          providerId: 'store-provider',
          settingsVersion: 1,
          paused: false,
          managed: false,
          canChangeAuthorization: true,
          canSetPause: true,
          canDelete: true,
          canCheck: true,
          senderChannels: [],
          senderBlockedBy: null,
          troubles: [],
          revision: 1,
        })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ProviderOAuthPage />, {
    route: Route,
    initialPath: `/oauth/provider?${callbackQuery}`,
  })
  await screen.getByRole('button', { name: 'Save authorization' }).click()
  await expect
    .element(screen.getByRole('link', { name: 'Open store connections' }))
    .toHaveAttribute(
      'href',
      `/workspaces/101/settings/data-sources/platforms/store-provider/connections/${id}`,
    )
  await expectAccessible()
})

test('an authorization started from Ad platforms returns there', async () => {
  rememberStoreOAuth('101', 'https://ads.example.com/authorize?state=101.attempt', {
    providerId: 'fixture-ad-platform',
    page: 'adPlatforms',
  })
  onTestFinished(() => clearStoreOAuth('101'))
  const { screen } = await renderWithRouter(
    <ProviderOAuthPage />,
    withSearch(routeMount(Route), { state: '101.attempt', error: 'access_denied' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Open ad platforms' }))
    .toHaveAttribute('href', '/workspaces/101/settings/ad-platforms')
})

test('a saved authorization started from Ad platforms still returns there', async () => {
  rememberStoreOAuth('101', 'https://ads.example.com/authorize?state=101.attempt', {
    providerId: 'fixture-ad-platform',
    page: 'adPlatforms',
  })
  onTestFinished(() => clearStoreOAuth('101'))
  worker.use(
    getSiteConnectionsCatalogMockHandler([]),
    getSiteConnectionsCreateOAuthAttemptCompletionMockHandler(
      connection(45, 'fixture-ad-platform'),
    ),
  )
  const { screen } = await renderWithRouter(
    <ProviderOAuthPage />,
    withSearch(routeMount(Route), { state: '101.attempt', code: 'code' }),
  )

  await screen.getByRole('button', { name: 'Save authorization' }).click()

  await expect.element(screen.getByText('Authorization saved')).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Account authorization' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open ad platforms' })).toBeVisible()
})
