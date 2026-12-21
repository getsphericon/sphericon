import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteCompleteConnectionOAuthInput } from '../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogMockHandler } from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteConnectionsCreateOAuthAttemptCompletionUrl } from '../../generated/site-orval/site-connections/site-connections.ts'
import { Route } from '../../routes/oauth/provider.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { SHOPIFY_SETUP_PROVIDER, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ProviderOAuthPage } from './provider.tsx'

test('an interrupted authorization can return to Data sources and restart setup', async () => {
  const { screen } = await renderWithRouter(
    <ProviderOAuthPage />,
    withSearch(routeMount(Route), { state: '101.attempt', error: 'access_denied' }),
  )
  await expect.element(screen.getByText(/Authorization was interrupted/)).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Save authorization' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Back to Data sources' }))
    .toHaveAttribute('href', '/workspaces/101/settings/data-sources')
  await expectAccessible()
})

test.each([
  {
    capabilities: SHOPIFY_SETUP_PROVIDER.capabilities,
    path: 'stores/new?providerId=store-provider',
  },
  {
    capabilities: [...SHOPIFY_SETUP_PROVIDER.capabilities, 'eventSource'],
    path: 'platforms/store-provider',
  },
] as const)(
  'a successful authorization returns the member to $path',
  async ({ capabilities, path }) => {
    const id = testId(45)
    const callbackQuery = 'state=101.attempt&code=provider%2fcode&note=one+two'
    worker.use(
      getSiteConnectionsCatalogMockHandler([
        {
          ...SHOPIFY_SETUP_PROVIDER,
          providerId: 'store-provider',
          capabilities: [...capabilities],
        },
      ]),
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
            orderSubscriptionState: 'inactive',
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
      .toHaveAttribute('href', `/workspaces/101/settings/data-sources/${path}`)
    await expectAccessible()
  },
)
