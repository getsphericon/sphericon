import { expect, test } from 'vitest'

import {
  handleSitePersonalTokensList,
  handleSiteTokensList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/http-api.tsx'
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
    handleSiteWorkspacesList({ body: [workspace({ role: 'member' })] }),
    handleSitePersonalTokensList({ body: [] }),
    handleSiteTokensList({ body: [] }),
  )
  const { screen } = await renderWithRouter(<HttpApiSourcePage />, mount)

  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('events:write', { exact: true })).toBeVisible()
  await expectAccessible()
  await screen.getByRole('link', { name: 'API access' }).click()
  await expect.element(screen.getByRole('heading', { name: 'API access' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Add API token' }))
    .not.toBeInTheDocument()
})

test('the HTTP API guide shows an authenticated sample for this instance', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace()] }))
  const { screen } = await renderWithRouter(<HttpApiSourcePage />, mount)

  await expect.element(screen.getByRole('heading', { name: 'HTTP API', level: 1 })).toBeVisible()
  const sample = screen.getByRole('region', { name: 'Sample request' })
  await expect.element(sample).toBeVisible()
  expect(sample.element().textContent).toContain(`POST "${window.location.origin}/api/events"`)
  expect(sample.element().textContent).toContain('Authorization: Bearer WORKSPACE_API_TOKEN')
  expect(sample.element().textContent).toContain('"action": "setup.test"')
  await expect.element(screen.getByRole('tab')).not.toBeInTheDocument()
})

test('a manager can open token creation from the HTTP API guide', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['tokens:manage'] })] }),
    handleSitePersonalTokensList({ body: [] }),
    handleSiteTokensList({ body: [] }),
  )
  const { screen } = await renderWithRouter(<HttpApiSourcePage />, mount)

  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await screen.getByRole('link', { name: 'API access' }).click()
  await screen.getByRole('button', { name: 'Add API token' }).click()
  await expect.element(screen.getByRole('dialog', { name: 'Create token' })).toBeVisible()
})
