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
import {
  getSiteDomainJoinGetMockHandler,
  getSiteJoinDomainsListMockHandler,
} from '../../generated/site-orval/site-join-domains/site-join-domains.msw.ts'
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
import { renderTeam, TEAM } from '../../test/renderTeam.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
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

test('each tab is a link to its path, and switching keeps to it', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace]), ...members(), invites([invitation]))
  const { screen, router } = await renderTeam()

  await expect.element(screen.getByText(member.email)).toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByRole('tab', { name: 'Members' })).toHaveAttribute('href', TEAM)
  await expect
    .element(screen.getByRole('tab', { name: 'Access' }))
    .toHaveAttribute('href', `${TEAM}/access`)
  await expect
    .element(screen.getByRole('tab', { name: 'Pending invitations' }))
    .toHaveAttribute('href', `${TEAM}/invitations`)
  await screen.getByRole('tab', { name: 'Pending invitations' }).click()
  await expect.element(screen.getByText(invitation.email)).toBeVisible()
  expect(router.state.location.pathname).toBe(`${TEAM}/invitations`)
  await expect.element(screen.getByRole('link', { name: 'Invite member' })).toBeVisible()
  await expect
    .element(screen.getByRole('tabpanel').getByRole('link', { name: 'Invite member' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText(member.email)).not.toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Members' }).click()
  await expect.element(screen.getByText(member.email)).toBeVisible()
  expect(router.state.location.pathname).toBe(TEAM)
})

test('the path of the Invitations opens their tab', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace]), ...members(), invites([invitation]))
  const { screen } = await renderTeam(`${TEAM}/invitations`)

  await expect.element(screen.getByText(invitation.email)).toBeVisible()
  await expect
    .element(screen.getByRole('tab', { name: 'Pending invitations' }))
    .toHaveAttribute('aria-selected', 'true')
})

test('shows the Join domains on the Access tab to who manages them', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspaceWith(['join_domains:manage'])]),
    ...members(),
    getSiteDomainJoinGetMockHandler({ enabled: false, notifyMe: true, revision: 1 }),
    getSiteJoinDomainsListMockHandler([]),
  )
  const { screen, router } = await renderTeam()

  await screen.getByRole('tab', { name: 'Access' }).click()
  await expect.element(screen.getByRole('heading', { name: 'Domain access' })).toBeVisible()
  expect(router.state.location.pathname).toBe(`${TEAM}/access`)
})

test('opens the Access tab from a link to it', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspaceWith(['join_domains:manage'])]),
    ...members(),
    getSiteDomainJoinGetMockHandler({ enabled: false, notifyMe: true, revision: 1 }),
    getSiteJoinDomainsListMockHandler([]),
  )
  const { screen } = await renderTeam(`${TEAM}/access`)

  await expect.element(screen.getByRole('heading', { name: 'Domain access' })).toBeVisible()
  await expect
    .element(screen.getByRole('tab', { name: 'Access' }))
    .toHaveAttribute('aria-selected', 'true')
})

test('who manages no way in sees no Access tab, and reads why at its address', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspaceWith([])]), ...members())
  const { screen } = await renderTeam(`${TEAM}/access`)

  await expect
    .element(screen.getByText(/do not have permission to manage how people join/))
    .toBeVisible()
  await expect.element(screen.getByRole('tab', { name: 'Members' })).toBeVisible()
  await expect.element(screen.getByRole('tab', { name: 'Access' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('hides the invite action without permission to manage members', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspaceWith([])]), ...members())
  const { screen } = await renderTeam()
  await expect.element(screen.getByText(member.email)).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Invite member' })).not.toBeInTheDocument()
})

test.each([TEAM, `${TEAM}/invitations`])(
  'Invite on %s leads to the dialog over the Invitations',
  async (from) => {
    worker.use(getSiteWorkspacesListMockHandler([workspace]), ...members(), invites([invitation]))
    const { screen, router } = await renderTeam(from)

    const invite = screen.getByRole('link', { name: 'Invite member' })
    await expect.element(invite).toHaveAttribute('href', `${TEAM}/invitations/new`)
    await invite.click()

    await expect.element(screen.getByRole('dialog', { name: 'Invite' })).toBeVisible()
    expect(router.state.location.pathname).toBe(`${TEAM}/invitations/new`)
  },
)

test('the path of a new Invitation opens the dialog, and closing it stays on the Invitations', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace]), ...members(), invites([invitation]))
  const { screen, router } = await renderTeam(`${TEAM}/invitations/new`)

  const dialog = screen.getByRole('dialog', { name: 'Invite' })
  await expect.element(dialog).toBeVisible()
  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(screen.getByText(invitation.email)).toBeVisible()
  expect(router.state.location.pathname).toBe(`${TEAM}/invitations`)
})

test('says why at the path of a new Invitation without permission to manage members', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspaceWith(['join_domains:manage'])]),
    ...members(),
    invites([]),
  )
  const { screen } = await renderTeam(`${TEAM}/invitations/new`)

  const dialog = screen.getByRole('dialog', { name: 'Invite' })
  await expect.element(dialog.getByText(/do not have permission to add this/)).toBeVisible()
  await expect.element(dialog.getByLabelText(/^Email addresses/)).not.toBeInTheDocument()
})

test('labels how a member got in', async () => {
  const joined: SiteMembershipResource = {
    ...member,
    id: testId(2),
    userId: testId(11),
    email: 'dan@example.com',
    name: 'Dan',
    source: 'domain',
  }
  worker.use(me(), getSiteMembershipsListMockHandler([member, joined]), invites([]))
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)

  await expect.element(screen.getByText('Joined by domain')).toBeInTheDocument()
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
  const { screen, router } = await renderTeam(`${TEAM}/invitations/new`)

  const dialog = screen.getByRole('dialog')
  listed = [invitation]
  await dialog
    .getByLabelText(/^Email addresses/)
    .fill(' new@example.com, other@example.com\nann@example.com  new@example.com ')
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
      role: 'member',
    },
  ])

  // Closing the modal drops the links, and the new Invitation is in the list; none is in the address.
  expect(router.state.location.pathname).toBe(`${TEAM}/invitations/new`)
  expect(router.state.location.searchStr).toBe('')
  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: 'new@example.com' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: 'new@example.com' })).toBeVisible()
  expect(router.state.location.pathname).toBe(`${TEAM}/invitations`)
})

test('shows a refused address on the field', async () => {
  worker.use(
    ...members(),
    invites([]),
    getSiteWorkspacesListMockHandler([workspace]),
    http.post<{ workspaceId: string }, SiteCreateInvitationInput>(
      getSiteInvitationsCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { 'emails[1]': 'is not a valid email address' } }),
    ),
  )
  const { screen } = await renderTeam(`${TEAM}/invitations/new`)

  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Email addresses/).fill('ok@example.com nope')
  await dialog.getByRole('button', { name: 'Invite' }).click()

  await expect.element(dialog.getByText('is not a valid email address')).toBeVisible()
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
  const { screen } = await renderTeam(`${TEAM}/invitations/new`)

  const dialog = screen.getByRole('dialog')
  const field = dialog.getByLabelText(/^Email addresses/)
  await field.fill(`ok@example.com ${'a'.repeat(321)}@example.com`)
  await dialog.getByRole('button', { name: 'Invite' }).click()

  await expect.element(field).toHaveAttribute('aria-invalid', 'true')
  await expect.element(dialog.getByText(/address 2/i)).toBeVisible()
  expect(bodies).toEqual([])
})

test('refuses an empty address field without asking the server', async () => {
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
  const { screen } = await renderTeam(`${TEAM}/invitations/new`)

  const dialog = screen.getByRole('dialog')
  const field = dialog.getByLabelText(/^Email addresses/)
  await field.fill(' , \n ')
  await dialog.getByRole('button', { name: 'Invite' }).click()

  await expect.element(field).toHaveAttribute('aria-invalid', 'true')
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
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()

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
  await screen.getByRole('dialog').getByRole('button', { name: 'Deactivate' }).click()

  await expect.poll(() => deactivated).toBe(true)
  await expect.element(screen.getByText('Member deactivated')).toBeInTheDocument()
})

test('the Deactivate dialog stays silent about the Join link of a member who made none', async () => {
  worker.use(...members(), invites([]))
  const first = await renderWithRouter(<MembersSection workspace={workspace} />)
  await first.screen.getByRole('button', { name: 'More actions' }).click()
  await first.screen.getByRole('menuitem', { name: 'Deactivate' }).click()
  await expect.element(first.screen.getByRole('dialog')).toBeVisible()
  await expect
    .element(first.screen.getByRole('dialog').getByText(/join link was made by this member/))
    .not.toBeInTheDocument()
})

test('the Deactivate dialog of a member with a Join link says it will end', async () => {
  worker.use(
    me(),
    getSiteMembershipsListMockHandler([{ ...member, hasJoinLink: true }]),
    invites([]),
  )
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Deactivate' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText(/join link was made by this member/))
    .toBeVisible()
})

test('the Delete for good dialog of a member with a Join link says it will end', async () => {
  worker.use(
    me(),
    getSiteMembershipsListMockHandler([
      { ...member, deactivatedAt: '2026-02-01T00:00:00Z', hasJoinLink: true },
    ]),
    invites([]),
  )
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete for good' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText(/join link was made by this member/))
    .toBeVisible()
})

const deactivatedMember: SiteMembershipResource = {
  ...member,
  id: testId(2),
  userId: testId(11),
  email: 'dee@example.com',
  name: 'Dee',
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
  await expect.element(row.getByText('Deactivated')).toBeVisible()
  await expect.element(row.getByRole('combobox')).not.toBeInTheDocument()

  await row.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Deactivate' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Reactivate' }).click()
  await expect.poll(() => reactivated).toBe(true)
  await expect.element(screen.getByText('Member reactivated')).toBeInTheDocument()

  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete for good' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()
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

test('locks the role select with a loader while the change is saved', async () => {
  const gate = Promise.withResolvers<undefined>()
  worker.use(
    ...members(),
    invites([]),
    http.put<{ workspaceId: string; membershipId: string }, SiteUpdateMembershipInput>(
      getSiteMembershipsUpdateUrl(':workspaceId', ':membershipId'),
      async () => {
        await gate.promise
        return HttpResponse.json({ ...member, role: 'admin' })
      },
    ),
  )
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)

  await screen.getByRole('combobox').click()
  await screen.getByRole('option', { name: 'admin' }).click()

  await expect.element(screen.getByRole('combobox')).toBeDisabled()
  await expect.element(screen.getByRole('combobox')).toHaveValue('admin')
  gate.resolve(undefined)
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
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Reset' }).click()

  await expect.poll(() => reset).toBe(true)
  await expect.element(screen.getByText('Two-factor authentication reset')).toBeInTheDocument()
})

test('a member without second_factor:manage is not offered a Second factor reset', async () => {
  worker.use(...teamWithSam())
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)

  await expect.element(screen.getByText('sam@example.com')).toBeInTheDocument()
  await screen
    .getByRole('row', { name: /sam@example\.com/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await expect.element(screen.getByRole('menuitem', { name: 'Deactivate' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Reset 2FA' })).not.toBeInTheDocument()
})
