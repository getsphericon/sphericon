import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import { StaffPermission } from '../generated/staff-orval/models.ts'
import type {
  StaffMemberResource,
  StaffReconfirmTOTPInput,
} from '../generated/staff-orval/models.ts'
import { getStaffMembersListMockHandler } from '../generated/staff-orval/staff-members/staff-members.msw.ts'
import {
  getStaffMembersListUrl,
  getStaffMembersGrantUrl,
} from '../generated/staff-orval/staff-members/staff-members.ts'
import { getStaffSessionTotpConfirmationCreateUrl } from '../generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import { Route as consoleMembersRoute } from '../routes/console/_authed/members.tsx'
import { inTurn } from '../test/answers.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import {
  confirmStaffSession,
  reconfirmationRequired,
  signedInStaff,
  staffSessionDialog,
} from '../test/staffSession.ts'
import { worker } from '../test/worker.ts'
import { ConsoleMembersPage } from './members.tsx'

const PAGE = routeMount(consoleMembersRoute)
const EMAIL = 'colleague@sphericon.test'

test('granting a permission can confirm TOTP and retry on the same account', async () => {
  let member: StaffMemberResource = { id: testId(7), email: EMAIL, permissions: [] }
  const attempts: { id: string; permission: string }[] = []
  const codes: string[] = []
  const grant = inTurn(reconfirmationRequired, () => {
    member = { ...member, permissions: [StaffPermission.jobsread] }
    return new HttpResponse(null, { status: 204 })
  })
  worker.use(
    signedInStaff([
      StaffPermission.staff_membersread,
      StaffPermission.staff_grantsgrant,
      StaffPermission.jobsread,
    ]),
    http.get(getStaffMembersListUrl(), () => HttpResponse.json({ items: [member] })),
    http.put<{ memberId: string; permission: string }>(
      getStaffMembersGrantUrl(':memberId', ':permission'),
      ({ params: { memberId, permission } }) => {
        attempts.push({ id: memberId, permission })
        return grant()
      },
    ),
    http.post<PathParams, StaffReconfirmTOTPInput>(
      getStaffSessionTotpConfirmationCreateUrl(),
      async ({ request }) => {
        const { code } = await request.json()
        codes.push(code)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleMembersPage />, PAGE)
  const permissions = screen.getByRole('button', { name: `Permissions for ${EMAIL}` })
  await expect.element(permissions).toBeInTheDocument()
  await expectAccessible()

  await permissions.click()
  const dialog = screen.getByRole('dialog', { name: `Permissions for ${EMAIL}` })
  await expectAccessible()
  await dialog.getByRole('combobox', { name: 'Permission' }).click()
  await expect.element(screen.getByRole('option', { name: 'Retry jobs' })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'View jobs' }).click()
  await dialog.getByRole('button', { name: 'Grant permission' }).click()

  await expect.element(staffSessionDialog(screen)).toBeInTheDocument()
  await expectAccessible()
  await confirmStaffSession(screen, '123456')

  await expect.element(dialog.getByText('View jobs')).toBeInTheDocument()
  expect(codes).toEqual(['123456'])
  const request = { id: member.id, permission: StaffPermission.jobsread }
  expect(attempts).toEqual([request, request])
})

test('viewing Staff members can include disabled identities without showing changes', async () => {
  worker.use(
    signedInStaff([StaffPermission.staff_membersread]),
    getStaffMembersListMockHandler({
      items: [
        {
          id: testId(7),
          email: EMAIL,
          permissions: [StaffPermission.jobsread],
          disabledAt: '2026-12-01T10:00:00Z',
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleMembersPage />, PAGE)
  await expect.element(screen.getByText('Disabled', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: `Actions for ${EMAIL}` }))
    .not.toBeInTheDocument()

  await screen.getByRole('button', { name: `Permissions for ${EMAIL}` }).click()
  const dialog = screen.getByRole('dialog', { name: `Permissions for ${EMAIL}` })
  await expect.element(dialog.getByText('View jobs')).toBeInTheDocument()
  await expect
    .element(dialog.getByRole('button', { name: 'Revoke View jobs' }))
    .not.toBeInTheDocument()
  await expect
    .element(dialog.getByRole('button', { name: 'Grant permission' }))
    .not.toBeInTheDocument()
})
