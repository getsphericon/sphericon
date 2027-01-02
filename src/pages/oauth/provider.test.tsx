import { http, HttpResponse } from 'msw'
import { expect, onTestFinished, test } from 'vitest'

import type { SiteCompleteConnectionOAuthInput } from '../../generated/site-orval/models.ts'
import { getSiteConnectionsCreateOAuthAttemptCompletionUrl } from '../../generated/site-orval/site-connections/site-connections.ts'
import { Route } from '../../routes/oauth/provider.tsx'
import { Route as serviceRoute } from '../../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as connectionRoute } from '../../routes/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, routePath, withSearch } from '../../test/routeMount.ts'
import { connection } from '../../test/sendingProviders.ts'
import { worker } from '../../test/worker.ts'
import { clearOAuthDraft, readOAuthDraft, rememberOAuthDraft } from '../../utils/oauthDraft.ts'
import { ProviderOAuthPage } from './provider.tsx'

// The state of an authorization, as StartOAuth writes it: the Workspace, the Connection authorized
// again (0 for a new one), a nonce and the Provider. Nothing else says where it was started from.
const AGAIN = '101.45.MFRGGZDFMZTWQ2LK.example-ads'
const NEW = '101.0.MFRGGZDFMZTWQ2LK.example-ads'
const PARAMS = { workspaceId: '101', providerId: 'example-ads' }

const saved = connection(45, 'example-ads')

// Answers the completion of any authorization with the saved Connection, and returns what was sent.
function serveCompletion() {
  const sent: SiteCompleteConnectionOAuthInput[] = []
  worker.use(
    http.post<{ workspaceId: string }, SiteCompleteConnectionOAuthInput>(
      getSiteConnectionsCreateOAuthAttemptCompletionUrl(':workspaceId'),
      async ({ request }) => {
        sent.push(await request.json())
        return HttpResponse.json(saved)
      },
    ),
  )
  return sent
}

test.each([
  {
    name: 'of a Connection authorized again leads back to it',
    state: AGAIN,
    link: 'Open the connection',
    href: routePath(connectionRoute, { ...PARAMS, connectionId: '45' }),
  },
  {
    name: 'of a new Connection leads to its service',
    state: NEW,
    link: 'Continue setup',
    href: routePath(serviceRoute, PARAMS),
  },
  {
    name: 'whose state does not say where it began leads to Integrations',
    state: '101.attempt',
    link: 'Back to Integrations',
    href: '/workspaces/101/settings/integrations',
  },
])('a refused authorization $name', async ({ state, link, href }) => {
  const { screen } = await renderWithRouter(
    <ProviderOAuthPage />,
    withSearch(routeMount(Route), { state, error: 'access_denied' }),
  )

  await expect.element(screen.getByText('The authorization was not saved')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Save authorization' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: link })).toHaveAttribute('href', href)
  await expectAccessible()
})

test.each([
  { name: 'authorized again', state: AGAIN },
  { name: 'made by it', state: NEW },
])('a finished authorization leads to the Connection $name', async ({ state }) => {
  // The Provider's query goes to the server as it came, for its signature to be verified.
  const callbackQuery = `state=${state}&code=provider%2fcode&note=one+two`
  const sent = serveCompletion()
  const { screen } = await renderWithRouter(<ProviderOAuthPage />, {
    route: Route,
    initialPath: `${routePath(Route)}?${callbackQuery}`,
  })

  await screen.getByRole('button', { name: 'Save authorization' }).click()

  await expect.element(screen.getByText('Authorization saved')).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open the connection' }))
    .toHaveAttribute('href', routePath(connectionRoute, { ...PARAMS, connectionId: saved.id }))
  expect(sent).toEqual([{ callbackQuery }])
  await expectAccessible()
})

test('a finished authorization drops what the tab kept for a retry', async () => {
  rememberOAuthDraft('101', `https://ads.example.com/authorize?state=${NEW}`, {
    providerId: 'example-ads',
    draft: { name: 'Brand account', account: 'example-advertiser' },
  })
  onTestFinished(() => clearOAuthDraft('101'))
  serveCompletion()
  const { screen } = await renderWithRouter(
    <ProviderOAuthPage />,
    withSearch(routeMount(Route), { state: NEW, code: 'code' }),
  )

  await screen.getByRole('button', { name: 'Save authorization' }).click()

  await expect.element(screen.getByText('Authorization saved')).toBeVisible()
  expect(readOAuthDraft('101')).toBeUndefined()
})
