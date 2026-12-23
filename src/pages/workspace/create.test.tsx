import { http } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteWorkspaceResource,
  SiteCreateWorkspaceInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteWorkspaceDeletionsListMockHandler,
  getSiteWorkspacesListMockHandler,
} from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesCreateUrl } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { Route as newWorkspaceRoute } from '../../routes/workspaces/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { CreateWorkspacePage } from './create.tsx'

const MOUNT = routeMount(newWorkspaceRoute)

const existing: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
})

test('a User with no workspace creates one by name and lands in it', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([]),
    http.post<PathParams, SiteCreateWorkspaceInput>(
      getSiteWorkspacesCreateUrl(),
      recording(bodies, { ...existing, id: 'NewWs001', name: 'Brand' }, 201),
    ),
  )
  const { screen, router } = await renderWithRouter(<CreateWorkspacePage />, MOUNT)

  await expect
    .element(screen.getByRole('heading', { name: 'Create a workspace' }))
    .toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByRole('link', { name: 'Cancel' })).not.toBeInTheDocument()
  await screen.getByLabelText(/^Workspace name/).fill('  Brand  ')
  await screen.getByRole('button', { name: 'Create workspace' }).click()

  // The name goes as typed: the server trims it.
  await expect.poll(() => bodies).toEqual([{ name: '  Brand  ' }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(overviewRoute, { workspaceId: 'NewWs001' }).initialPath)
})

test('a User with workspaces can cancel back to the app', async () => {
  worker.use(getSiteWorkspacesListMockHandler([existing]))
  const { screen } = await renderWithRouter(<CreateWorkspacePage />, MOUNT)

  await expect.element(screen.getByRole('link', { name: 'Cancel' })).toBeInTheDocument()
})

test('an unverified User is told to verify the email first', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([]),
    http.post<PathParams, SiteCreateWorkspaceInput>(getSiteWorkspacesCreateUrl(), () =>
      siteRefusal(403, {
        fields: {},
        form: 'verify your email first: follow the link we sent to your address',
        code: 'email_verification_required',
      }),
    ),
  )
  const { screen } = await renderWithRouter(<CreateWorkspacePage />, MOUNT)

  await screen.getByLabelText(/^Workspace name/).fill('Brand')
  await screen.getByRole('button', { name: 'Create workspace' }).click()

  await expect
    .element(screen.getByText('verify your email first: follow the link we sent to your address'))
    .toBeInTheDocument()
})

test('a User whose workspaces are all deleted finds them in the account menu', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([]),
    getSiteWorkspaceDeletionsListMockHandler([
      {
        id: '3',
        name: 'Initech',
        discardedAt: '2026-02-01T00:00:00Z',
        eraseAt: '2026-03-03T00:00:00Z',
        onlyOwner: false,
      },
    ]),
  )
  const { screen } = await renderWithRouter(<CreateWorkspacePage />, MOUNT)

  await screen.getByRole('button', { name: /^Account menu/ }).click()

  await expect.element(screen.getByRole('menuitem', { name: 'Restore Initech' })).toBeVisible()
})
