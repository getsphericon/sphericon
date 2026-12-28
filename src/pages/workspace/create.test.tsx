import { http } from 'msw'
import type { PathParams } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteWorkspaceResource,
  SiteCreateWorkspaceInput,
  SiteNewWorkspaceResource,
} from '../../generated/site-orval/models.ts'
import { getSiteNewWorkspaceGetMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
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

// What a User is asked besides the name: nothing, as on a selfhosted Instance.
const asked = (over: Partial<SiteNewWorkspaceResource> = {}) =>
  getSiteNewWorkspaceGetMockHandler({
    organizations: [],
    organizationNameRequired: false,
    organizationName: '',
    ...over,
  })

beforeEach(() => {
  worker.use(asked())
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

test('an owner of several organizations chooses the one the workspace goes to', async () => {
  const bodies: unknown[] = []
  worker.use(
    asked({
      organizations: [
        { id: '10', name: 'Acme Group' },
        { id: '11', name: 'Globex Group' },
      ],
    }),
    getSiteWorkspacesListMockHandler([existing]),
    http.post<PathParams, SiteCreateWorkspaceInput>(
      getSiteWorkspacesCreateUrl(),
      recording(bodies, { ...existing, id: 'NewWs001', name: 'Brand' }, 201),
    ),
  )
  const { screen } = await renderWithRouter(<CreateWorkspacePage />, MOUNT)

  await screen.getByRole('combobox', { name: /^Organization/ }).click()
  await screen.getByRole('option', { name: 'Globex Group' }).click()
  await expectAccessible()
  await screen.getByLabelText(/^Workspace name/).fill('Brand')
  await screen.getByRole('button', { name: 'Create workspace' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Brand', organizationId: '11' }])
})

test('the organization of the page the user came from is chosen already', async () => {
  const bodies: unknown[] = []
  worker.use(
    asked({
      organizations: [
        { id: '10', name: 'Acme Group' },
        { id: '11', name: 'Globex Group' },
      ],
    }),
    getSiteWorkspacesListMockHandler([existing]),
    http.post<PathParams, SiteCreateWorkspaceInput>(
      getSiteWorkspacesCreateUrl(),
      recording(bodies, { ...existing, id: 'NewWs001', name: 'Brand' }, 201),
    ),
  )
  const { screen } = await renderWithRouter(<CreateWorkspacePage />, {
    ...MOUNT,
    initialPath: `${MOUNT.initialPath}?organization=11`,
  })

  await screen.getByLabelText(/^Workspace name/).fill('Brand')
  await screen.getByRole('button', { name: 'Create workspace' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Brand', organizationId: '11' }])
})

test('a user who owns no organization names one of their own', async () => {
  const bodies: unknown[] = []
  worker.use(
    asked({ organizationNameRequired: true, organizationName: 'Initrode' }),
    getSiteWorkspacesListMockHandler([existing]),
    http.post<PathParams, SiteCreateWorkspaceInput>(
      getSiteWorkspacesCreateUrl(),
      recording(bodies, { ...existing, id: 'NewWs001', name: 'Brand' }, 201),
    ),
  )
  const { screen } = await renderWithRouter(<CreateWorkspacePage />, MOUNT)

  const organizationName = screen.getByLabelText(/^Organization name/)
  await expect.element(organizationName).toHaveValue('Initrode')
  await expectAccessible()
  await organizationName.fill('Initrode Labs')
  await screen.getByLabelText(/^Workspace name/).fill('Brand')
  await screen.getByRole('button', { name: 'Create workspace' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Brand', organizationName: 'Initrode Labs' }])
})

test('a creation refused beside a suspended workspace says why', async () => {
  const why = 'a workspace of this organization is suspended'
  worker.use(
    getSiteWorkspacesListMockHandler([existing]),
    http.post<PathParams, SiteCreateWorkspaceInput>(getSiteWorkspacesCreateUrl(), () =>
      siteRefusal(409, { fields: {}, form: why, code: 'workspace_suspended_in_organization' }),
    ),
  )
  const { screen } = await renderWithRouter(<CreateWorkspacePage />, MOUNT)

  await screen.getByLabelText(/^Workspace name/).fill('Brand')
  await screen.getByRole('button', { name: 'Create workspace' }).click()

  await expect.element(screen.getByText(why)).toBeInTheDocument()
})
