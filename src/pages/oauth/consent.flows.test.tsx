import { http, HttpResponse } from 'msw'
import type { PathParams, HttpResponseResolver } from 'msw'
import { expect, test } from 'vitest'

import type { SiteOAuthApprovalInput } from '../../generated/site-orval/models.ts'
import { getSiteOAuthDescribeMockHandler } from '../../generated/site-orval/site-oauth/site-oauth.msw.ts'
import { getSiteOAuthApproveUrl } from '../../generated/site-orval/site-oauth/site-oauth.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { OAuthConsent } from './consent.tsx'

const request = {
  clientId: 'fixture-client',
  redirectUri: 'https://connector.example/callback',
  codeChallenge: 'a'.repeat(43),
  state: 'xyz',
  scope: 'contacts:read',
}

const workspace = (id: string, name: string) =>
  workspacePayload({
    id,
    name,
    collectKey: 'omck',
    postalAddress: null,
  })

function serve(
  workspaces: ReturnType<typeof workspace>[],
  decide: HttpResponseResolver<PathParams, SiteOAuthApprovalInput>,
) {
  worker.use(
    getSiteWorkspacesListMockHandler(workspaces),
    getSiteOAuthDescribeMockHandler({
      clientName: 'Fixture Connector',
      redirectUri: request.redirectUri,
      localRedirect: false,
      scopes: ['contacts:read'],
      sendScopes: [],
      setupScopes: [],
      requiredPermissions: {},
    }),
    http.post<PathParams, SiteOAuthApprovalInput>(getSiteOAuthApproveUrl(), decide),
  )
}

test('the decision targets the workspace the user picked', async () => {
  const ids: string[] = []
  serve([workspace('1', 'Acme'), workspace('102', 'Beta')], async ({ request: req }) => {
    const { workspaceId } = await req.json()
    ids.push(workspaceId)
    return HttpResponse.json({ redirectUrl: '#done' })
  })
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByRole('combobox', { name: 'Workspace' }).click()
  await screen.getByRole('option', { name: 'Beta' }).click()
  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect.poll(() => ids).toEqual(['102'])
})

test('without a workspace Deny says one is needed and decides nothing', async () => {
  let decided = false
  serve([], () => {
    decided = true
    return HttpResponse.json({ redirectUrl: '#done' })
  })
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByRole('button', { name: 'Deny' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Workspace' }))
    .toHaveAccessibleDescription('This field is required')
  expect(decided).toBe(false)
})

test('an unexpected failure is toasted with the API detail', async () => {
  serve([workspace('1', 'Acme')], () =>
    siteRefusal(500, { fields: {}, form: 'the code store is down' }),
  )
  const { screen } = await renderWithRouter(<OAuthConsent request={request} />)

  await screen.getByRole('button', { name: 'Allow access' }).click()

  await expect.element(screen.getByText('Authorization failed')).toBeInTheDocument()
  await expect.element(screen.getByText('the code store is down')).toBeInTheDocument()
})
