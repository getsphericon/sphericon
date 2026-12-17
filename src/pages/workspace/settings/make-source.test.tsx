import { expect, test } from 'vitest'

import { handleSiteWorkspacesList } from '../../../generated/site/msw.gen.ts'
import { Route as makeRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/make.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { MakeSourcePage } from './make-source.tsx'

test('a Member without permissions reads how to send events from Make', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace({ permissions: [] })] }))
  const { screen } = await renderWithRouter(
    <MakeSourcePage />,
    routeMount(makeRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByRole('heading', { name: 'Make', exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'URL' }))
    .toHaveValue(`${window.location.origin}/api/events`)
  await expect
    .element(screen.getByRole('textbox', { name: 'API key header' }))
    .toHaveValue('Authorization')
  await expect.element(screen.getByText(/"action": "spreadsheet.row_added"/)).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Open API access' }))
    .toHaveAttribute('href', '/workspaces/101/settings/api-keys')
  await expect
    .element(screen.getByRole('link', { name: 'Open Activity' }))
    .toHaveAttribute('href', expect.stringContaining('/activity?action=spreadsheet.row_added'))
  await expectAccessible()
})
