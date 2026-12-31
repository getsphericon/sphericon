import { DataList } from '@mantine/core'
import { omit } from 'es-toolkit'
import { http } from 'msw'
import { expect, test } from 'vitest'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type {
  Permission,
  SiteRevenueSettingsResource,
  SiteWorkspaceResource,
  SiteUpdateRevenueSettingsInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetRevenueSettingsMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesUpdateRevenueSettingsUrl } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { revisioned } from '../../../test/revisioned.ts'
import { settingOf } from '../../../test/settings.ts'
import { worker } from '../../../test/worker.ts'
import { RevenueSettingRows } from './RevenueSettingRows.tsx'

const workspace = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    collectKey: 'ck',
    postalAddress: null,
    permissions,
    role: 'member',
  })

const unset: SiteRevenueSettingsResource = {
  authoritativeOrderFeeds: [],
  reportingCurrency: null,
  attributionWindowDays: 5,
  adWindowDays: 30,
  revision: 1,
}

// The rows in a list of their own, as the general settings hold them.
const rows = (permissions: Permission[]) => (
  <QueryBoundary fallback={<BlockSkeleton />} errorTitle="Could not load">
    <DataList>
      <RevenueSettingRows workspace={workspace(permissions)} />
    </DataList>
  </QueryBoundary>
)

// A Workspace with no Reporting currency yet, for who configures revenue. Returns the sent updates.
function serveRevenue(): unknown[] {
  const stored = revisioned<SiteRevenueSettingsResource>(unset)
  const bodies: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['revenue:configure'])]),
    getSiteWorkspacesGetRevenueSettingsMockHandler(() => stored.current),
    http.put<{ workspaceId: string }, SiteUpdateRevenueSettingsInput>(
      getSiteWorkspacesUpdateRevenueSettingsUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        bodies.push(body)
        // The read revision is not a change: the store moves its own.
        return stored.write(() => omit(body, ['revision']))
      },
    ),
  )
  return bodies
}

// A read gives a currency not chosen yet as null, which the update takes and keeps (ADR 0206).
test('revenue:configure saves the attribution window before a currency is chosen', async () => {
  const bodies = serveRevenue()
  const { screen } = await renderWithRouter(rows(['revenue:configure']))

  await screen.getByRole('button', { name: 'Edit attribution window' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Attribution window (days)' })
  await expectAccessible()
  await dialog.getByRole('textbox', { name: /Attribution window/ }).fill('7')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(settingOf(screen, 'Attribution window (days)').getByText('7'))
    .toBeInTheDocument()
  expect(bodies).toEqual([
    { reportingCurrency: null, attributionWindowDays: 7, adWindowDays: 30, revision: 1 },
  ])
})
