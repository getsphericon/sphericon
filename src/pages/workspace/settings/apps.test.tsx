import { expect, test } from 'vitest'

import { handleSiteWorkspacesList } from '../../../generated/site/msw.gen.ts'
import { Route as appsRoute } from '../../../routes/workspaces/$workspaceId/settings/apps.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { AppsPage } from './apps.tsx'

test('a Member can open the Make setup guide without creating a connection', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace()] }))
  const { screen } = await renderWithRouter(
    <AppsPage />,
    routeMount(appsRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Make' })).toBeVisible()
  await expect.element(screen.getByText('Google Sheets · Watch New Rows')).toBeVisible()
  await expect.element(screen.getByText('Record a customer event in Sphericon')).toBeVisible()
  await screen.getByRole('button', { name: 'Set up Make' }).click()

  const guide = screen.getByRole('dialog', { name: 'Set up Make' })
  await expect
    .element(guide.getByRole('link', { name: 'API access' }))
    .toHaveAttribute('href', '/workspaces/101/settings/api-keys')
  await expect.element(guide.getByText(/"action": "spreadsheet.row_added"/)).toBeVisible()
  await expect.element(guide.getByRole('link', { name: 'Activity' })).toBeVisible()
  await expect
    .element(guide.getByRole('link', { name: 'Open Make' }))
    .toHaveAttribute('href', 'https://www.make.com/')
  await expect.element(screen.getByText(/^(Connected|Disconnected)$/)).not.toBeInTheDocument()
  await expectAccessible()
})

test('an empty Apps catalog offers no external setup path', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace()] }))
  const { screen } = await renderWithRouter(
    <AppsPage catalog={[]} />,
    routeMount(appsRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByText('No external apps are available.')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: /^Set up/ })).not.toBeInTheDocument()
  await expectAccessible()
})
