import { http } from 'msw'
import { expect, test } from 'vitest'

import type {
  Permission,
  SiteControlGroupResource,
  SiteUpdateControlGroupInput,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesGetControlGroupMockHandler,
  getSiteWorkspacesGetControlGroupReportMockHandler,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesUpdateControlGroupUrl } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as controlGroupRoute } from '../../../routes/workspaces/$workspaceId/analytics/control-group.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { ControlGroupPage } from './controlGroup.tsx'

const workspace = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    collectKey: 'ck',
    postalAddress: null,
    permissions,
    role: 'admin',
  })

const ROUTE = routeMount(controlGroupRoute, { workspaceId: '101' })

const off: SiteControlGroupResource = { enabled: false, share: 5, startedAt: null, revision: 4 }

test('revenue:configure turns the control group on at the share it chooses', async () => {
  const sent: SiteUpdateControlGroupInput[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['revenue:configure'])]),
    getSiteWorkspacesGetControlGroupMockHandler(off),
    getSiteWorkspacesGetControlGroupReportMockHandler({ periods: [] }),
    http.put<{ workspaceId: string }, SiteUpdateControlGroupInput>(
      getSiteWorkspacesUpdateControlGroupUrl(':workspaceId'),
      recording(sent, { ...off, enabled: true, startedAt: '2026-11-28T00:00:00Z', revision: 5 }),
    ),
  )

  const { screen } = await renderWithRouter(<ControlGroupPage />, ROUTE)

  await screen.getByRole('button', { name: 'Turn on' }).click()
  await screen.getByRole('textbox', { name: /Share held back/ }).fill('10')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Turn on' }).click()

  await expect.poll(() => sent).toEqual([{ enabled: true, share: 10 }])
})

test('a reset before 30 days says the period is short, then draws a new group', async () => {
  const sent: SiteUpdateControlGroupInput[] = []
  const running: SiteControlGroupResource = {
    enabled: true,
    share: 5,
    startedAt: new Date(Date.now() - 2 * 24 * 60 * 60 * 1000).toISOString(),
    revision: 6,
  }
  worker.use(
    getSiteWorkspacesListMockHandler([workspace(['revenue:configure'])]),
    getSiteWorkspacesGetControlGroupMockHandler(running),
    getSiteWorkspacesGetControlGroupReportMockHandler({ periods: [] }),
    http.put<{ workspaceId: string }, SiteUpdateControlGroupInput>(
      getSiteWorkspacesUpdateControlGroupUrl(':workspaceId'),
      recording(sent, { ...running, revision: 7 }),
    ),
  )

  const { screen } = await renderWithRouter(<ControlGroupPage />, ROUTE)

  await screen.getByRole('button', { name: 'Reset group' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/began less than 30 days ago/)).toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Reset group' }).click()

  await expect.poll(() => sent).toEqual([{ reset: true }])
})
