import { expect, test } from 'vitest'

import { getSitePersonalTokensListMockHandler } from '../../../generated/site-orval/site-personal-tokens/site-personal-tokens.msw.ts'
import { getSiteTokensListMockHandler } from '../../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/http-api.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { ApiKeysPage } from './api-keys.tsx'
import { HttpApiSourcePage } from './http-api-source.tsx'

const mount = {
  ...routeMount(httpApiRoute, { workspaceId: '101' }),
  destinations: [{ route: apiKeysRoute, ui: <ApiKeysPage /> }],
}

test('a Member can read the scope and find API access without managing Workspace tokens', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSitePersonalTokensListMockHandler([]),
    getSiteTokensListMockHandler([]),
  )
  const { screen } = await renderWithRouter(<HttpApiSourcePage />, mount)

  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('events:write', { exact: true })).toBeVisible()
  await expectAccessible()
  await screen.getByRole('link', { name: 'API access' }).click()
  await expect.element(screen.getByRole('heading', { name: 'API access' })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add API token' })).not.toBeInTheDocument()
})

test('the HTTP API guide shows an authenticated sample for this instance', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ apiUrl: 'https://api.example.com' })]))
  const { screen } = await renderWithRouter(<HttpApiSourcePage />, mount)

  await expect.element(screen.getByRole('heading', { name: 'HTTP API', level: 1 })).toBeVisible()
  const sample = screen.getByRole('region', { name: 'Sample request' })
  await expect.element(sample).toBeVisible()
  expect(sample.element().textContent).toContain('POST "https://api.example.com/events"')
  expect(sample.element().textContent).toContain('Authorization: Bearer WORKSPACE_API_TOKEN')
  expect(sample.element().textContent).toContain('"action": "setup.test"')
  await expect.element(screen.getByRole('tab')).not.toBeInTheDocument()
})

test('the HTTP API guide says how a server verifies an address, with a request for this instance', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ apiUrl: 'https://api.example.com' })]))
  const { screen } = await renderWithRouter(<HttpApiSourcePage />, mount)

  const setup = screen.getByRole('region', { name: 'Verified email addresses' })
  await expect.element(setup).toBeVisible()
  const steps = setup.getByRole('listitem')
  await expect.element(steps.nth(0).getByText(/^When the person registers/)).toBeVisible()
  await expect.element(steps.nth(1).getByText(/^Verify the address on your site/)).toBeVisible()
  await expect.element(steps.nth(2).getByText(/^Send emailVerified: true/)).toBeVisible()
  await expect.element(setup.getByText(/^curl/)).toBeVisible()
  const request = setup.element().textContent
  expect(request).toContain('POST "https://api.example.com/contacts/batch"')
  expect(request).toContain('Authorization: Bearer WORKSPACE_API_TOKEN')
  expect(request).toContain('"emailVerified": true')
  await expect.element(setup.getByText('contacts:write', { exact: true })).toBeVisible()
  await expect
    .element(setup.getByRole('button', { name: 'Copy verified address request' }))
    .toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Copy sample request' })).toBeVisible()
  await expect.element(setup.getByText(/^A browser cannot verify/)).not.toBeInTheDocument()
  await expect
    .element(setup.getByRole('link', { name: 'Send marketing email only to verified addresses' }))
    .toHaveAttribute('href', '/workspaces/101/settings/privacy')
  await expect
    .element(setup.getByRole('link', { name: 'Verified addresses guide' }))
    .toHaveAttribute('href', 'https://getsphericon.com/docs/guide/verified-address')
  await expectAccessible()
})
