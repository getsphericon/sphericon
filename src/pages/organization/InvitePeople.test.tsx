import { HttpResponse, http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type { SiteOrganizationWorkspaceResource } from '../../generated/site-orval/models.ts'
import { getSiteOrganizationInvitationsCreateUrl } from '../../generated/site-orval/site-organization-invitations/site-organization-invitations.ts'
import { getSiteOrganizationPeopleListMockHandler } from '../../generated/site-orval/site-organization-people/site-organization-people.msw.ts'
import { getSiteOrganizationWorkspacesListUrl } from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { Route as newRoute } from '../../routes/organizations/$organizationId/people/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteUser } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { InvitePeopleModal } from './InvitePeople.tsx'

const INVITE = routeMount(newRoute, { organizationId: '10' })

const workspace = (
  over: Partial<SiteOrganizationWorkspaceResource>,
): SiteOrganizationWorkspaceResource => ({
  id: '1',
  name: 'Bakery',
  owners: [],
  suspendedAt: null,
  discardedAt: null,
  eraseAt: null,
  ...over,
})

beforeEach(() => {
  worker.use(
    getSiteUserGetMeMockHandler(
      siteUser({
        organizations: [
          {
            id: '10',
            name: 'Acme Group',
            role: 'owner',
            accountLinkAvailable: false,
            deletionAvailable: false,
          },
        ],
      }),
    ),
    getSiteOrganizationPeopleListMockHandler(() => ({
      items: [],
      page: 1,
      pageSize: 20,
      totalItems: 0,
      totalPages: 0,
    })),
    http.get(getSiteOrganizationWorkspacesListUrl(':organizationId'), () =>
      HttpResponse.json([
        workspace({}),
        workspace({ id: '2', name: 'Cycles' }),
        workspace({ id: '3', name: 'Florist', suspendedAt: '2026-01-05T00:00:00Z' }),
        workspace({ id: '4', name: 'Dental', discardedAt: '2026-01-05T00:00:00Z' }),
      ]),
    ),
  )
})

test('an organization owner invites addresses into several workspaces with a role in each', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post(
      getSiteOrganizationInvitationsCreateUrl(':organizationId'),
      recording(
        bodies,
        {
          invitations: [
            { id: '31', email: 'ada@example.com', inviteUrl: 'https://example.com/invitations/t' },
          ],
          skipped: [
            {
              email: 'ada@example.com',
              workspaceId: '2',
              workspaceName: 'Cycles',
              reason: 'already_member',
            },
          ],
        },
        201,
      ),
    ),
  )
  const { screen } = await renderWithRouter(<InvitePeopleModal />, INVITE)
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByRole('combobox', { name: 'Bakery' })).toBeVisible()
  // A suspended or deleted Workspace takes no new member, so it is not offered.
  await expect.element(dialog.getByRole('combobox', { name: 'Florist' })).not.toBeInTheDocument()
  await expect.element(dialog.getByRole('combobox', { name: 'Dental' })).not.toBeInTheDocument()
  await expectAccessible()

  await dialog.getByLabelText(/^Email addresses/).fill('ada@example.com')
  await dialog.getByRole('button', { name: 'Invite', exact: true }).click()
  await expect.element(dialog.getByText('Choose a role in at least one Workspace')).toBeVisible()

  await dialog.getByRole('combobox', { name: 'Bakery' }).click()
  await screen.getByRole('option', { name: 'admin' }).click()
  await dialog.getByRole('button', { name: 'Invite', exact: true }).click()

  await expect
    .element(dialog.getByText('ada@example.com is already a member of Cycles'))
    .toBeVisible()
  expect(bodies).toEqual([
    { emails: ['ada@example.com'], workspaces: [{ workspaceId: '1', role: 'admin' }] },
  ])
})
