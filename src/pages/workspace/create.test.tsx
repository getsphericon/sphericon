import { http } from 'msw'
import type { PathParams } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteWorkspaceResource,
  SiteCreateWorkspaceInput,
  SiteNewWorkspaceResource,
} from '../../generated/site-orval/models.ts'
import { getSiteNewWorkspaceGetMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesCreateUrl } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as newWorkspaceRoute } from '../../routes/workspaces/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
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
      recording(bodies, { ...existing, id: '102', name: 'Brand' }, 201),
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
      recording(bodies, { ...existing, id: '102', name: 'Brand' }, 201),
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
