import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page } from 'vitest/browser'

import {
  handleStaffActivationConfirmationCreate,
  handleStaffActivationLookupCreate,
  handleStaffActivationCreate,
  handleStaffSessionCreate,
  handleStaffSessionDelete,
  handleStaffSessionSecondFactorCreate,
  handleStaffInstanceGetLicense,
  handleStaffInvitationsCreate,
  handleStaffInvitationsList,
  handleStaffMeGet,
} from '../generated/staff/msw.gen.ts'
import { StaffPermission } from '../generated/staff/types.gen.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { staffLicense, staffMe, testId, TIMESTAMPS } from '../test/payloads.ts'
import { staffProblem as problem } from '../test/problem.ts'
import { recording } from '../test/recording.ts'
import { renderApp } from '../test/renderWithRouter.tsx'
import { worker } from '../test/worker.ts'

const inviter = staffMe(
  [StaffPermission.STAFF_INVITATIONS_READ, StaffPermission.STAFF_INVITATIONS_CREATE],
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
    handleStaffMeGet(() => (staff ? HttpResponse.json(staff) : problem(401))),
    handleStaffInstanceGetLicense({ body: staffLicense() }),
    handleStaffInvitationsList(() => HttpResponse.json({ items: pending ? [invitation] : [] })),
    handleStaffInvitationsCreate(async ({ request }) => {
      issued.push(await request.json())
      pending = true
      return HttpResponse.json({ invitation, delivery: 'copy', activationUrl }, { status: 201 })
    }),
    handleStaffActivationLookupCreate(recording(inspected, { email: invitee.email })),
    handleStaffActivationCreate(
      recording(started, {
        challenge: 'activate-staff',
        enrolment: { secret, uri: `otpauth://totp/Sphericon?secret=${secret}` },
      }),
    ),
    handleStaffActivationConfirmationCreate(async ({ request }) => {
      activated.push(await request.json())
      staff = invitee
      return HttpResponse.json(invitee)
    }),
    handleStaffSessionDelete(() => {
      staff = undefined
      return new HttpResponse(null, { status: 204 })
    }),
    handleStaffSessionCreate(
      recording(signedIn, {
        outcome: 'challenge',
        challenge: 'staff-sign-in',
        challengeLifetimeSeconds: 300,
      }),
    ),
    handleStaffSessionSecondFactorCreate(async ({ request }) => {
      verified.push(await request.json())
      staff = invitee
      return HttpResponse.json(invitee)
    }),
  )

  return { issued, inspected, started, activated, signedIn, verified }
}

test('Staff can issue an invitation and the recipient can activate and sign in with TOTP', async () => {
  await page.viewport(1280, 800)
  const requests = staffInvitationJourney()
  const { screen, router } = await renderApp('/console/invitations')
  await expect.element(screen.getByText('No pending Staff invitations')).toBeVisible()
  await expectAccessible()

  await screen.getByRole('button', { name: 'Invite Staff member' }).click()
  const createDialog = screen.getByRole('dialog', { name: 'Invite Staff member' })
  await expectAccessible()
  await createDialog.getByLabelText(/^Email/).fill(invitee.email)
  await createDialog.getByRole('button', { name: 'Invite Staff member' }).click()

  const issuedDialog = screen.getByRole('dialog', { name: 'Staff invitation created' })
  const activationLink = issuedDialog.getByRole('textbox', { name: 'Activation link' })
  await expect.element(activationLink).toBeVisible()
  await expectAccessible()
  const link = new URL(activationLink.element().getAttribute('value') ?? '')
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
