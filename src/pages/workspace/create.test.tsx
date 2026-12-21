import { expect, test } from 'vitest'

import {
  handleSiteWorkspacesCreate,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type { SiteWorkspaceResource } from '../../generated/site/types.gen.ts'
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
    handleSiteWorkspacesList({ body: [] }),
    handleSiteWorkspacesCreate(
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
  worker.use(handleSiteWorkspacesList({ body: [existing] }))
  const { screen } = await renderWithRouter(<CreateWorkspacePage />, MOUNT)

  await expect.element(screen.getByRole('link', { name: 'Cancel' })).toBeInTheDocument()
})

test('an unverified User is told to verify the email first', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [] }),
    handleSiteWorkspacesCreate(() =>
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
