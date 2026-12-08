import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page } from 'vitest/browser'

import {
  handleSiteInvitationsCreate,
  handleSiteInvitationsDelete,
  handleSiteInvitationsList,
  handleSiteMembershipsDelete,
  handleSiteMembershipsList,
  handleSiteMembershipsResetSecondFactor,
  handleSiteMembershipsUpdate,
  handleSiteUserGetMe,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type {
  Permission,
  SiteInvitationResource,
  SiteMembershipResource,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { Route as teamRoute } from '../../routes/workspaces/$workspaceId/settings/team.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { InvitationsSection } from './InvitationsSection.tsx'
import { MembersSection } from './MembersSection.tsx'
import { TeamPage } from './settings/team.tsx'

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
const me = () => handleSiteUserGetMe({ body: ME })
const members = () => [me(), handleSiteMembershipsList({ body: [member] })]
const invites = (items: SiteInvitationResource[]) => handleSiteInvitationsList({ body: items })

test('switches between members and pending invitations on the team page', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace] }), ...members(), invites([invitation]))
  const { screen } = await renderWithRouter(
    <TeamPage />,
    routeMount(teamRoute, { workspaceId: workspace.id }),
  )

  await expect.element(screen.getByText(member.email)).toBeVisible()
  await expectAccessible()
  await screen.getByRole('tab', { name: 'Pending invitations' }).click()
  await expect.element(screen.getByText(invitation.email)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Invite member' })).toBeVisible()
  await expect
    .element(screen.getByRole('tabpanel').getByRole('button', { name: 'Invite member' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText(member.email)).not.toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Members' }).click()
  await expect.element(screen.getByText(member.email)).toBeVisible()
})

test('hides the invite action without permission to manage members', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspaceWith([])] }), ...members())
  const { screen } = await renderWithRouter(
    <TeamPage />,
    routeMount(teamRoute, { workspaceId: workspace.id }),
  )
  await expect.element(screen.getByText(member.email)).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Invite member' }))
    .not.toBeInTheDocument()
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
  worker.use(me(), handleSiteMembershipsList({ body: [member, joined] }), invites([]))
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)

  await expect.element(screen.getByText('Joined by domain')).toBeInTheDocument()
})

test('invites a member and reveals the invite link', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...members(),
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteInvitationsCreate(
      recording(bodies, { inviteUrl: 'https://app.test/invite/abc', resource: invitation }, 201),
    ),
  )
  const { screen } = await renderWithRouter(
    <TeamPage />,
    routeMount(teamRoute, { workspaceId: workspace.id }),
  )

  await screen.getByRole('button', { name: 'Invite member' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Email/).fill(' new@example.com ')
  await dialog.getByRole('button', { name: 'Invite' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this invite link/ }))
    .toHaveValue('https://app.test/invite/abc')
  await expectAccessible()
  expect(bodies).toEqual([{ email: 'new@example.com', role: 'member' }])

  // Closing the modal drops the link.
  await screen.getByRole('button', { name: 'Copy' }).click()
  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this invite link/ }))
    .not.toBeInTheDocument()
})

// A long link is one unbroken word: it must leave its Copy button whole and inside the dialog.
test('on a narrow screen a long invite link leaves its Copy button whole', async () => {
  const inviteUrl = `https://sphericon.example.com/invite/${'a1B2c3D4e5F6g7H8'.repeat(12)}`
  worker.use(
    ...members(),
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteInvitationsCreate({ body: { inviteUrl, resource: invitation }, status: 201 }),
  )
  await page.viewport(390, 800)
  const { screen } = await renderWithRouter(
    <TeamPage />,
    routeMount(teamRoute, { workspaceId: workspace.id }),
  )

  await screen.getByRole('button', { name: 'Invite member' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Email/).fill('new@example.com')
  await dialog.getByRole('button', { name: 'Invite' }).click()

  const copy = dialog.getByRole('button', { name: 'Copy' })
  await expect.element(copy).toBeVisible()
  const button = copy.element()
  const box = dialog.element().getBoundingClientRect()
  expect(button.getBoundingClientRect().left).toBeGreaterThanOrEqual(box.left)
  expect(button.getBoundingClientRect().right).toBeLessThanOrEqual(box.right)
  // Nothing in the button is squeezed and clipped, its text included.
  for (const part of [button, ...button.querySelectorAll('*')]) {
    expect(part.scrollWidth).toBeLessThanOrEqual(part.clientWidth)
  }
  await copy.click()
})

test('revokes an invitation after confirmation', async () => {
  let revoked = false
  worker.use(
    ...members(),
    invites([invitation]),
    handleSiteInvitationsDelete(() => {
      revoked = true
      return new HttpResponse(null, { status: 204 })
    }),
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

test('removes a member after confirmation', async () => {
  let removed = false
  worker.use(
    ...members(),
    invites([]),
    handleSiteMembershipsDelete(() => {
      removed = true
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen } = await renderWithRouter(<MembersSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Remove' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => removed).toBe(true)
  await expect.element(screen.getByText('Member removed')).toBeInTheDocument()
})

test('changes a member role', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...members(),
    invites([]),
    handleSiteMembershipsUpdate(recording(bodies, { ...member, role: 'admin' })),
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
    handleSiteMembershipsUpdate(async () => {
      await gate.promise
      return HttpResponse.json({ ...member, role: 'admin' })
    }),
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
  return [me(), handleSiteMembershipsList({ body: [member, sam] }), invites([])]
}

test('a member with second_factor:manage resets another member Second factor', async () => {
  let reset = false
  worker.use(
    ...teamWithSam(),
    handleSiteMembershipsResetSecondFactor(({ params }) => {
      reset = params.id === testId(2)
      return new HttpResponse(null, { status: 204 })
    }),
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
  await expect.element(screen.getByRole('menuitem', { name: 'Remove' })).toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Reset 2FA' })).not.toBeInTheDocument()
})
