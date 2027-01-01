import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type { SiteOrganizationWorkspaceResource } from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationWorkspacesListUrl,
  getSiteOrganizationWorkspacesTakeOwnershipUrl,
} from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { Route as workspacesRoute } from '../../routes/organizations/$organizationId/workspaces.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteUser } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { OrganizationWorkspacesPage } from './workspaces.tsx'

const PAGE = routeMount(workspacesRoute, { organizationId: '10' })

const me = siteUser({
  id: '1',
  organizations: [
    {
      id: '10',
      name: 'Acme Group',
      role: 'owner',
      accountLinkAvailable: false,
      deletionAvailable: false,
    },
  ],
})

const row = (
  over: Partial<SiteOrganizationWorkspaceResource>,
): SiteOrganizationWorkspaceResource => ({
  id: '20',
  name: 'Acme',
  owners: [{ userId: '1', name: 'John', email: 'john@example.com' }],
  suspendedAt: null,
  discardedAt: null,
  eraseAt: null,
  ...over,
})

let listed: SiteOrganizationWorkspaceResource[]

beforeEach(() => {
  listed = [
    row({}),
    row({
      id: '21',
      name: 'Globex',
      owners: [{ userId: '2', name: 'Jane', email: 'jane@example.com' }],
      suspendedAt: '2026-01-05T00:00:00Z',
    }),
    row({
      id: '22',
      name: 'Initech',
      owners: [],
      discardedAt: '2026-01-05T00:00:00Z',
      eraseAt: '2026-02-04T00:00:00Z',
    }),
  ]
  worker.use(
    getSiteUserGetMeMockHandler(me),
    http.get(getSiteOrganizationWorkspacesListUrl(':organizationId'), () =>
      HttpResponse.json(listed),
    ),
  )
})

test('offers ownership of a live workspace of others only, and takes it once confirmed', async () => {
  const taken: string[] = []
  worker.use(
    http.post(
      getSiteOrganizationWorkspacesTakeOwnershipUrl(':organizationId', ':workspaceId'),
      ({ params }) => {
        taken.push(String(params.workspaceId))
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<OrganizationWorkspacesPage />, PAGE)

  const menuOf = (name: RegExp) =>
    screen.getByRole('row', { name }).getByRole('button', { name: 'More actions' })
  await expect.element(menuOf(/Globex/)).toBeVisible()
  await expect.element(menuOf(/Acme/)).not.toBeInTheDocument()
  await expect.element(menuOf(/Initech/)).not.toBeInTheDocument()
  await menuOf(/Globex/).click()
  await screen.getByRole('menuitem', { name: 'Make me an owner' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/Audit log/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Make me an owner' }).click()

  await expect.poll(() => taken).toEqual(['21'])
})
