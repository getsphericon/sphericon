import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  Permission,
  SiteInvitationResource,
  SiteMembershipResource,
  SiteWorkspaceResource,
  SiteCreateInvitationInput,
  SiteUpdateMembershipInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteInvitationsListMockHandler,
  getSiteInvitationsResendMockHandler,
} from '../../generated/site-orval/site-invitations/site-invitations.msw.ts'
import {
  getSiteInvitationsCreateUrl,
  getSiteInvitationsDeleteUrl,
} from '../../generated/site-orval/site-invitations/site-invitations.ts'
import { getSiteJoinLinkGetMockHandler } from '../../generated/site-orval/site-join-link/site-join-link.msw.ts'
import { getSiteMembershipsListMockHandler } from '../../generated/site-orval/site-memberships/site-memberships.msw.ts'
import {
  getSiteMembershipsDeactivateUrl,
  getSiteMembershipsReactivateUrl,
  getSiteMembershipsDeleteUrl,
  getSiteMembershipsUpdateUrl,
  getSiteMembershipsResetSecondFactorUrl,
} from '../../generated/site-orval/site-memberships/site-memberships.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import {
  NEW_INVITATION,
  renderTeam,
  TEAM_ACCESS,
  TEAM_INVITATIONS,
} from '../../test/renderTeam.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { InvitationsSection } from './InvitationsSection.tsx'
import { MembersSection } from './MembersSection.tsx'

// The Workspace as the signed-in User sees it: managing the members needs members:manage and
// resetting a Second factor second_factor:manage.
const workspaceWith = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    postalAddress: null,
    permissions,
    role: 'member',
  })
const workspace = workspaceWith(['members:manage'])

const member: SiteMembershipResource = {
  id: testId(1),
  userId: testId(10),
  email: 'ann@example.com',
  name: 'Ann',
  role: 'member',
  source: 'invitation',
  createdAt: '2026-01-01T00:00:00Z',
  deactivatedAt: null,
  hasJoinLink: false,
}

const invitation: SiteInvitationResource = {
  invitedByEmail: null,
  byOrganization: false,
  id: testId(5),
  email: 'new@example.com',
  role: 'admin',
  expiresAt: '2026-02-01T00:00:00Z',
  createdAt: '2026-01-01T00:00:00Z',
}

// The signed-in User: Ann, the member above (nobody resets their own Second factor here).
const ME = {
  id: testId(10),
  name: 'Ann',
  email: 'ann@example.com',
  emailVerified: true,
  timezone: null,
  regionalFormat: null,
  signupSurveyDue: false,
  organizations: [],
  createdAt: '2026-01-01T00:00:00Z',
}
const me = () => getSiteUserGetMeMockHandler(ME)
const members = () => [
  me(),
  getSiteMembershipsListMockHandler([member]),
  // The invite dialog shows the Join link, none made yet.
  getSiteJoinLinkGetMockHandler({}),
]
const invites = (items: SiteInvitationResource[]) => getSiteInvitationsListMockHandler(items)

test('who manages no way in sees no Access tab, and reads why at its address', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspaceWith([])]), ...members())
  const { screen } = await renderTeam(TEAM_ACCESS)

  await expect
    .element(screen.getByText(/do not have permission to manage how people join/))
    .toBeVisible()
  await expect.element(screen.getByRole('tab', { name: 'Members' })).toBeVisible()
  await expect.element(screen.getByRole('tab', { name: 'Access' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('invites several addresses and reveals each invite link and the skipped addresses', async () => {
  const bodies: unknown[] = []
  let listed: SiteInvitationResource[] = []
  worker.use(
    ...members(),
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteInvitationsListMockHandler(() => listed),
    http.post<{ workspaceId: string }, SiteCreateInvitationInput>(
      getSiteInvitationsCreateUrl(':workspaceId'),
      recording(
        bodies,
        {
          invitations: [
            { inviteUrl: 'https://app.test/invite/abc', resource: invitation },
            {
              inviteUrl: 'https://app.test/invite/def',
              resource: { ...invitation, id: testId(6), email: 'other@example.com' },
            },
          ],
          skipped: [
            { email: 'ann@example.com', reason: 'already_member' },
            { email: 'gone@example.com', reason: 'deactivated_member' },
          ],
        },
        201,
      ),
    ),
  )
  const { screen, router } = await renderTeam(NEW_INVITATION)

  const dialog = screen.getByRole('dialog')
  listed = [invitation]
  await dialog
    .getByLabelText(/^Email addresses/)
    .fill(' new@example.com, other@example.com\nann@example.com  new@example.com ')
  const role = dialog.getByRole('radiogroup', { name: 'Role' })
  await expect.element(role.getByRole('radio', { name: 'member' })).toBeChecked()
  await role.getByRole('radio', { name: 'admin' }).click()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Invite' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: 'new@example.com' }))
    .toHaveValue('https://app.test/invite/abc')
  await expect
    .element(screen.getByRole('textbox', { name: 'other@example.com' }))
    .toHaveValue('https://app.test/invite/def')
  await expect.element(screen.getByText('ann@example.com: already a member')).toBeVisible()
  await expect
    .element(screen.getByText('gone@example.com: Deactivated member, Reactivate instead'))
    .toBeVisible()
  await expectAccessible()
  expect(bodies).toEqual([
    {
      emails: ['new@example.com', 'other@example.com', 'ann@example.com', 'new@example.com'],
      role: 'admin',
    },
  ])

  // Closing the modal drops the links, and the new Invitation is in the list; none is in the address.
  expect(router.state.location.pathname).toBe(NEW_INVITATION)
  expect(router.state.location.searchStr).toBe('')
  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: 'new@example.com' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: 'new@example.com' })).toBeVisible()
  expect(router.state.location.pathname).toBe(TEAM_INVITATIONS)
})

test('shows an address over the length cap on the field without asking the server', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...members(),
    invites([]),
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SiteCreateInvitationInput>(
      getSiteInvitationsCreateUrl(':workspaceId'),
      recording(bodies, { invitations: [], skipped: [] }, 201),
    ),
  )
  const { screen } = await renderTeam(NEW_INVITATION)

  const dialog = screen.getByRole('dialog')
  const field = dialog.getByLabelText(/^Email addresses/)
  await field.fill(`ok@example.com ${'a'.repeat(321)}@example.com`)
  await dialog.getByRole('button', { name: 'Invite' }).click()

  await expect.element(field).toHaveAttribute('aria-invalid', 'true')
  await expect.element(dialog.getByText(/address 2/i)).toBeVisible()
  expect(bodies).toEqual([])
})

test('resends an invitation and shows its new link once', async () => {
  worker.use(
    ...members(),
    invites([invitation]),
    getSiteInvitationsResendMockHandler({
      inviteUrl: 'https://app.test/invite/new',
      resource: invitation,
    }),
  )
  const { screen } = await renderWithRouter(<InvitationsSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Resend' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this invite link/ }))
    .toHaveValue('https://app.test/invite/new')
  await screen.getByRole('dialog').getByRole('button', { name: 'Close' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this invite link/ }))
    .not.toBeInTheDocument()
})

test('an invitation of the Organization is withdrawn from here and not resent', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    ...members(),
    invites([{ ...invitation, byOrganization: true }]),
  )
  const { screen } = await renderTeam(TEAM_INVITATIONS)
  await expect.element(screen.getByText('Sent by the Organization')).toBeVisible()
  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Resend' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Revoke' }).click()

  await expect
    .element(screen.getByRole('dialog').getByText(/no longer give access to this Workspace/))
    .toBeVisible()
})

test('revokes an invitation after confirmation', async () => {
  let revoked = false
  worker.use(
    ...members(),
    invites([invitation]),
    http.delete<{ workspaceId: string; invitationId: string }>(
      getSiteInvitationsDeleteUrl(':workspaceId', ':invitationId'),
      () => {
        revoked = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<InvitationsSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Revoke invitation' })
  await expect.element(dialog.getByText('new@example.com', { exact: true })).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Revoke' }).click()

  await expect.poll(() => revoked).toBe(true)
  await expect.element(screen.getByText('Invitation revoked')).toBeInTheDocument()
})

test('deactivates a member after confirmation', async () => {
  let deactivated = false
  worker.use(
    ...members(),
    invites([]),
    http.post<{ workspaceId: string; membershipId: string }>(
      getSiteMembershipsDeactivateUrl(':workspaceId', ':membershipId'),
      () => {
        deactivated = true
        return HttpResponse.json({ ...member, deactivatedAt: '2026-02-01T00:00:00Z' })
      },
    ),
  )
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Deactivate' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Deactivate member' })
  await expect.element(dialog.getByText('Ann', { exact: true })).toBeVisible()
  // No word of a Join link: this member made none.
  await expect
    .element(dialog.getByText(/join link was made by this member/))
    .not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Deactivate' }).click()

  await expect.poll(() => deactivated).toBe(true)
  await expect.element(screen.getByText('Member deactivated')).toBeInTheDocument()
})

test('the confirmation names a member without a name by their address', async () => {
  worker.use(me(), getSiteMembershipsListMockHandler([{ ...member, name: '' }]), invites([]))
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Deactivate' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Deactivate member' })
  await expect.element(dialog.getByText('ann@example.com', { exact: true })).toBeVisible()
})

test.each([
  { action: 'Deactivate', deactivatedAt: null },
  { action: 'Delete for good', deactivatedAt: '2026-02-01T00:00:00Z' },
])(
  'the $action dialog of a member with a Join link says it will end',
  async ({ action, deactivatedAt }) => {
    worker.use(
      me(),
      getSiteMembershipsListMockHandler([{ ...member, deactivatedAt, hasJoinLink: true }]),
      invites([]),
    )
    const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)
    await screen.getByRole('button', { name: 'More actions' }).click()
    await screen.getByRole('menuitem', { name: action }).click()
    await expect
      .element(screen.getByRole('dialog').getByText(/join link was made by this member/))
      .toBeVisible()
  },
)

const deactivatedMember: SiteMembershipResource = {
  ...member,
  id: testId(2),
  userId: testId(11),
  email: 'dee@example.com',
  name: 'Dee',
  source: 'domain',
  deactivatedAt: '2026-02-01T00:00:00Z',
}

test('lists a Deactivated member marked, with Reactivate and Delete for good', async () => {
  let reactivated = false
  let deleted = false
  worker.use(
    me(),
    getSiteMembershipsListMockHandler([member, deactivatedMember]),
    http.post<{ workspaceId: string; membershipId: string }>(
      getSiteMembershipsReactivateUrl(':workspaceId', ':membershipId'),
      () => {
        reactivated = true
        return HttpResponse.json({ ...deactivatedMember, deactivatedAt: null })
      },
    ),
    http.delete<{ workspaceId: string; membershipId: string }>(
      getSiteMembershipsDeleteUrl(':workspaceId', ':membershipId'),
      () => {
        deleted = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)

  const row = screen.getByRole('row', { name: /dee@example\.com/ })
  await expect.element(row).toBeVisible()
  await expect.element(row.getByRole('combobox')).not.toBeInTheDocument()

  await row.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Deactivate' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Reactivate' }).click()
  await expect.poll(() => reactivated).toBe(true)
  await expect.element(screen.getByText('Member reactivated')).toBeInTheDocument()

  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete for good' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Delete member for good' })
  await expect.element(dialog.getByText('Dee', { exact: true })).toBeVisible()
  await dialog.getByRole('button', { name: 'Delete' }).click()
  await expect.poll(() => deleted).toBe(true)
  await expect.element(screen.getByText('Member deleted')).toBeInTheDocument()
})

test('changes a member role', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...members(),
    invites([]),
    http.put<{ workspaceId: string; membershipId: string }, SiteUpdateMembershipInput>(
      getSiteMembershipsUpdateUrl(':workspaceId', ':membershipId'),
      recording(bodies, { ...member, role: 'admin' }),
    ),
  )
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)

  await screen.getByRole('combobox').click()
  await screen.getByRole('option', { name: 'admin' }).click()

  await expect.poll(() => bodies).toEqual([{ role: 'admin' }])
  await expect.element(screen.getByText('Role updated')).toBeInTheDocument()
})

// The signed-in User (id 10) next to Sam, who has a Second factor.
function teamWithSam() {
  const sam: SiteMembershipResource = {
    ...member,
    id: testId(2),
    userId: testId(11),
    email: 'sam@example.com',
    name: 'Sam',
  }
  return [me(), getSiteMembershipsListMockHandler([member, sam]), invites([])]
}

test('a member with second_factor:manage resets another member Second factor', async () => {
  let reset = false
  worker.use(
    ...teamWithSam(),
    http.post<{ workspaceId: string; membershipId: string }>(
      getSiteMembershipsResetSecondFactorUrl(':workspaceId', ':membershipId'),
      ({ params }) => {
        reset = params.membershipId === testId(2)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <MembersSection workspace={workspaceWith(['second_factor:manage'])} />,
  )

  await screen
    .getByRole('row', { name: /sam@example\.com/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Reset 2FA' }).click()
  const dialog = screen.getByRole('dialog', { name: "Reset member's two-factor authentication" })
  await expect.element(dialog.getByText('Sam', { exact: true })).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Reset' }).click()

  await expect.poll(() => reset).toBe(true)
  await expect.element(screen.getByText('Two-factor authentication reset')).toBeInTheDocument()
})
