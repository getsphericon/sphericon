import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type { SiteAdSpendLoadResource } from '../../../generated/site-orval/models.ts'
import { getSiteAdSpendLoadsListMockHandler } from '../../../generated/site-orval/site-ad-spend/site-ad-spend.msw.ts'
import { getSiteAdSpendLoadsUndoUrl } from '../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as importsRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend_/imports.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { AdSpendImportsPage } from './imports.tsx'

const LATER: SiteAdSpendLoadResource = {
  id: '8',
  createdAt: '2026-03-15T09:30:00Z',
  loadedBy: 'Ann Lee',
  rowCount: 1240,
  rowsLeft: 1180,
  replacedRows: 300,
}

// Every row of it went to the later file.
const EARLIER: SiteAdSpendLoadResource = {
  id: '7',
  createdAt: '2026-03-14T09:30:00Z',
  loadedBy: null,
  rowCount: 60,
  rowsLeft: 0,
  replacedRows: 0,
}

beforeEach(() => {
  worker.use(getSiteAdSpendLoadsListMockHandler(page([LATER, EARLIER])))
})

async function renderImports() {
  return renderWithRouter(<AdSpendImportsPage />, routeMount(importsRoute, { workspaceId: '101' }))
}

test('undoes a file once the person has seen what goes and what does not come back', async () => {
  const sent: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['ad_spend:manage'] })]),
    http.post(getSiteAdSpendLoadsUndoUrl('101', LATER.id), recording(sent)),
  )
  const { screen } = await renderImports()
  const later = screen.getByRole('row', { name: /Ann Lee/ })
  const earlier = screen.getByRole('row', { name: /Former member/ })
  await expect.element(earlier).toBeVisible()
  await expect.element(earlier.getByRole('button')).not.toBeInTheDocument()
  await expectAccessible()

  await later.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Undo import' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Undo import' })
  const consequence = dialog.getByText(
    '1,180 rows of ad spend are deleted. To have them back, import the file again. 300 of the rows had replaced earlier ones, which do not come back.',
  )
  await expect.element(consequence).toBeVisible()
  expect(sent).toEqual([])
  await dialog.getByRole('button', { name: 'Undo import' }).click()

  await expect.poll(() => sent).toEqual([{ confirmedRows: 1180 }])
})

test('offers no undo without the permission', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]))
  const { screen } = await renderImports()
  const later = screen.getByRole('row', { name: /Ann Lee/ })

  await expect.element(later).toBeVisible()
  await expect.element(later.getByRole('button')).not.toBeInTheDocument()
})
