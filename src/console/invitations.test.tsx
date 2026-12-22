import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { StaffPermission } from '../generated/staff-orval/models.ts'
import type {
  StaffInvitationInput,
  StaffInvitationLinkInput,
  StaffActivationStartInput,
  StaffActivationConfirmInput,
  StaffLoginInput,
  StaffSecondFactorInput,
} from '../generated/staff-orval/models.ts'
import {
  getStaffInvitationsListUrl,
  getStaffInvitationsCreateUrl,
} from '../generated/staff-orval/staff-invitations/staff-invitations.ts'
import { getStaffMeGetUrl } from '../generated/staff-orval/staff-member/staff-member.ts'
import {
  getStaffActivationLookupCreateUrl,
  getStaffActivationCreateUrl,
  getStaffActivationConfirmationCreateUrl,
  getStaffSessionDeleteUrl,
  getStaffSessionCreateUrl,
  getStaffSessionSecondFactorCreateUrl,
} from '../generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import { getStaffInstanceGetLicenseMockHandler } from '../generated/staff-orval/staffmember-instance/staffmember-instance.msw.ts'
import { Route as newInvitationRoute } from '../routes/console/_authed/invitations.new.tsx'
import { Route as invitationsRoute } from '../routes/console/_authed/invitations.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../test/leaveBeforeAnswer.ts'
import { staffLicense, staffMe, testId, TIMESTAMPS } from '../test/payloads.ts'
import { staffProblem as problem } from '../test/problem.ts'
import { recording } from '../test/recording.ts'
import { renderApp, renderWithRouter } from '../test/renderWithRouter.tsx'
import { requestGate } from '../test/requestGate.ts'
import { routeMount } from '../test/routeMount.ts'
import { signedInStaff } from '../test/staffSession.ts'
import { worker } from '../test/worker.ts'
import { ConsoleInvitationsPage, NewStaffInvitationModal } from './invitations.tsx'

const inviter = staffMe(
  [StaffPermission.staff_invitationsread, StaffPermission.staff_invitationscreate],
  { email: 'staff-owner@example.com' },
)
const invitee = { id: testId(2), email: 'new-staff@example.com', permissions: [] }
const invitation = {
  id: testId(3),
  email: invitee.email,
  permissions: [],
  expiresAt: TIMESTAMPS.createdAt,
  deliveryState: 'copy',
}
const token = 'staff-invitation-token'
const password = 'a password set by the new Staff member'
const secret = 'JBSWY3DPEHPK3PXP'

function staffInvitationJourney() {
  let staff: typeof inviter | undefined = inviter
  let pending = false
  const issued: unknown[] = []
  const inspected: unknown[] = []
  const started: unknown[] = []
  const activated: unknown[] = []
  const signedIn: unknown[] = []
  const verified: unknown[] = []
  const activationUrl = new URL(`/console/activate#${token}`, window.location.origin).href

  worker.use(
    http.get(getStaffMeGetUrl(), () => (staff ? HttpResponse.json(staff) : problem(401))),
    getStaffInstanceGetLicenseMockHandler(staffLicense()),
    http.get(getStaffInvitationsListUrl(), () =>
      HttpResponse.json({ items: pending ? [invitation] : [] }),
    ),
    http.post<PathParams, StaffInvitationInput>(
      getStaffInvitationsCreateUrl(),
      async ({ request }) => {
        issued.push(await request.json())
        pending = true
        return HttpResponse.json({ invitation, delivery: 'copy', activationUrl }, { status: 201 })
      },
    ),
    http.post<PathParams, StaffInvitationLinkInput>(
      getStaffActivationLookupCreateUrl(),
      recording(inspected, { email: invitee.email }),
    ),
    http.post<PathParams, StaffActivationStartInput>(
      getStaffActivationCreateUrl(),
      recording(started, {
        challenge: 'activate-staff',
        enrolment: { secret, uri: `otpauth://totp/Sphericon?secret=${secret}` },
      }),
    ),
    http.post<PathParams, StaffActivationConfirmInput>(
      getStaffActivationConfirmationCreateUrl(),
      async ({ request }) => {
        activated.push(await request.json())
        staff = invitee
        return HttpResponse.json(invitee)
      },
    ),
    http.delete(getStaffSessionDeleteUrl(), () => {
      staff = undefined
      return new HttpResponse(null, { status: 204 })
    }),
    http.post<PathParams, StaffLoginInput>(
      getStaffSessionCreateUrl(),
      recording(signedIn, {
        outcome: 'challenge',
        challenge: 'staff-sign-in',
        challengeLifetimeSeconds: 300,
      }),
    ),
    http.post<PathParams, StaffSecondFactorInput>(
      getStaffSessionSecondFactorCreateUrl(),
      async ({ request }) => {
        verified.push(await request.json())
        staff = invitee
        return HttpResponse.json(invitee)
      },
    ),
  )

  return { issued, inspected, started, activated, signedIn, verified }
}

test('Staff can issue an invitation and the recipient can activate and sign in with TOTP', async () => {
  await page.viewport(1280, 800)
  const requests = staffInvitationJourney()
  const { screen, router } = await renderApp('/console/invitations')
  await expect.element(screen.getByText('No pending Staff invitations')).toBeVisible()
  await expectAccessible()

  await screen.getByRole('link', { name: 'Invite Staff member' }).first().click()
  expect(router.state.location.pathname).toBe('/console/invitations/new')
  const createDialog = screen.getByRole('dialog', { name: 'Invite Staff member' })
  await expectAccessible()
  await createDialog.getByLabelText(/^Email/).fill(invitee.email)
  await createDialog.getByRole('button', { name: 'Invite Staff member' }).click()

  const issuedDialog = screen.getByRole('dialog', { name: 'Staff invitation created' })
  const activationLink = issuedDialog.getByRole('textbox', { name: 'Activation link' })
  await expect.element(activationLink).toBeVisible()
  await expectAccessible()
  const link = new URL(activationLink.element().getAttribute('value') ?? '')
  // The link is shown on the list's address and is part of none (ADR 0348).
  expect(router.state.location.href).toBe('/console/invitations')
  expect(requests.issued).toEqual([{ email: invitee.email, permissions: [] }])
  await issuedDialog.getByRole('button', { name: 'Close' }).click()
  await expect.element(screen.getByText('Direct delivery')).toBeVisible()
  await screen.getByRole('button', { name: inviter.email, exact: false }).click()
  await screen.getByRole('menuitem', { name: 'Sign out' }).click()
  await expect.element(screen.getByRole('heading', { name: 'Staff sign in' })).toBeVisible()

  router.history.push(link.pathname + link.hash)
  const activationPassword = screen.getByLabelText(/^Password/)
  await expect.element(screen.getByText(`This invitation is for ${invitee.email}.`)).toBeVisible()
  await expectAccessible()
  await activationPassword.fill(password)
  await screen.getByRole('button', { name: 'Set password' }).click()
  await expect.element(screen.getByLabelText('Or enter this key')).toHaveValue(secret)
  await expectAccessible()
  await screen.getByLabelText(/^Authentication code/).fill('123456')
  await screen.getByRole('button', { name: 'Activate Staff account' }).click()
  await expect
    .element(screen.getByRole('button', { name: invitee.email, exact: false }))
    .toBeVisible()
  expect(requests.inspected).toEqual([{ token }])
  expect(requests.started).toEqual([{ token, password }])
  expect(requests.activated).toEqual([{ challenge: 'activate-staff', code: '123456' }])

  await screen.getByRole('button', { name: invitee.email, exact: false }).click()
  await screen.getByRole('menuitem', { name: 'Sign out' }).click()
  await expect.element(screen.getByRole('heading', { name: 'Staff sign in' })).toBeVisible()
  await expectAccessible()
  await screen.getByLabelText(/^Email/).fill(invitee.email)
  await screen.getByLabelText(/^Password/).fill(password)
  await screen.getByRole('button', { name: 'Sign in' }).click()

  const code = screen.getByLabelText(/^Authentication code/)
  await expect.element(code).toBeVisible()
  await expectAccessible()
  await code.fill('654321')
  await expect
    .element(screen.getByRole('button', { name: invitee.email, exact: false }))
    .toBeVisible()
  expect(requests.signedIn).toEqual([{ email: invitee.email, password }])
  expect(requests.verified).toEqual([{ challenge: 'staff-sign-in', code: '654321' }])
})

test('an activation with a blank authentication code sends nothing', async () => {
  const requests = staffInvitationJourney()
  const { screen } = await renderApp(`/console/activate#${token}`)

  await screen.getByLabelText(/^Password/).fill(password)
  await screen.getByRole('button', { name: 'Set password' }).click()
  await screen.getByRole('button', { name: 'Activate Staff account' }).click()

  await expect.element(screen.getByText('This field is required')).toBeVisible()
  expect(requests.activated).toEqual([])
})

const LIST = routeMount(invitationsRoute)
const NEW = routeMount(newInvitationRoute).initialPath

async function renderInvitations(permissions: StaffPermission[], initialPath = LIST.initialPath) {
  worker.use(
    signedInStaff(permissions),
    http.get(getStaffInvitationsListUrl(), () => HttpResponse.json({ items: [] })),
  )
  return renderWithRouter(<ConsoleInvitationsPage />, {
    ...LIST,
    initialPath,
    destinations: [{ route: newInvitationRoute, ui: <NewStaffInvitationModal /> }],
  })
}

test('the address of a new invitation opens the form over the list, and closing returns', async () => {
  const { screen, router } = await renderInvitations(inviter.permissions, NEW)

  const dialog = screen.getByRole('dialog', { name: 'Invite Staff member' })
  await expect.element(dialog.getByLabelText(/^Email/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST.initialPath)
})

test('tells a Staff member who may not invite so at the address of a new invitation', async () => {
  const { screen } = await renderInvitations([StaffPermission.staff_invitationsread], NEW)

  const dialog = screen.getByRole('dialog', { name: 'Invite Staff member' })
  await expect
    .element(
      dialog.getByText('You do not have permission to add this. A Staff member who can grant', {
        exact: false,
      }),
    )
    .toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('the empty list offers Invite Staff member at its address, under the header one', async () => {
  worker.use(
    signedInStaff(inviter.permissions),
    http.get(getStaffInvitationsListUrl(), () => HttpResponse.json({ items: [] })),
  )
  const { screen } = await renderInvitations(inviter.permissions)
  await expect.element(screen.getByText('No pending Staff invitations')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Invite Staff member' })
  await expect.element(links.last()).toHaveAttribute('href', NEW)
  expect(links.first().element()).not.toBe(links.last().element())
})

test('the empty list offers no Add to who has none in the header', async () => {
  worker.use(
    signedInStaff([StaffPermission.staff_invitationsread]),
    http.get(getStaffInvitationsListUrl(), () => HttpResponse.json({ items: [] })),
  )
  const { screen } = await renderInvitations([StaffPermission.staff_invitationsread])
  await expect.element(screen.getByText('No pending Staff invitations')).toBeVisible()

  await expect
    .element(screen.getByRole('link', { name: 'Invite Staff member' }))
    .not.toBeInTheDocument()
})

const HELD_INVITATION = { invitation, delivery: 'copy', activationUrl: 'https://app.test/i' }

async function sendHeldInvitation() {
  const gate = requestGate()
  worker.use(
    http.post(getStaffInvitationsCreateUrl(), async () => {
      await gate.hold()
      return HttpResponse.json(HELD_INVITATION, { status: 201 })
    }),
  )
  worker.use(
    signedInStaff(inviter.permissions),
    http.get(getStaffInvitationsListUrl(), () => HttpResponse.json({ items: [] })),
  )
  const rendered = await renderInvitations(inviter.permissions, NEW)
  const dialog = rendered.screen.getByRole('dialog', { name: 'Invite Staff member' })
  await dialog.getByLabelText(/^Email/).fill(invitee.email)
  await dialog.getByRole('button', { name: 'Invite Staff member' }).click()
  return { ...rendered, gate, dialog }
}

test('a success that arrives after the person left does not pull them back', async () => {
  const sent = await sendHeldInvitation()
  await leaveBeforeAnswer(sent)
  expect(sent.router.state.location.pathname).toBe('/elsewhere')
})

test('the dialog stays open while the invitation is being sent, so its link is not lost', async () => {
  const { screen, router, gate } = await sendHeldInvitation()
  await gate.received

  await userEvent.keyboard('{Escape}')

  await expect
    .element(screen.getByRole('dialog').getByRole('button', { name: 'Close' }))
    .not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(NEW)
  gate.release()
  await expect
    .element(screen.getByRole('textbox', { name: 'Activation link' }))
    .toHaveValue(HELD_INVITATION.activationUrl)
})
