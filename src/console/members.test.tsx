import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleStaffAuthReconfirmTotp,
  handleStaffMeGet,
  handleStaffMembersGrant,
  handleStaffMembersList,
} from '../generated/staff/msw.gen.ts'
import { ProblemCode, StaffPermission } from '../generated/staff/types.gen.ts'
import type { StaffMemberResource } from '../generated/staff/types.gen.ts'
import { Route as consoleMembersRoute } from '../routes/console/_authed/members.tsx'
import { inTurn } from '../test/answers.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { problem } from '../test/problem.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { ConsoleMembersPage } from './members.tsx'

const PAGE = routeMount(consoleMembersRoute)
const EMAIL = 'colleague@sphericon.test'

test('granting a permission can confirm TOTP and retry on the same account', async () => {
  let member: StaffMemberResource = { id: testId(7), email: EMAIL, permissions: [] }
  const attempts: { id: string; permission: string }[] = []
  const codes: string[] = []
  const grant = inTurn(
    () => problem(403, { code: ProblemCode.STAFF_TOTP_RECONFIRMATION_REQUIRED }),
    () => {
      member = { ...member, permissions: [StaffPermission.JOBS_READ] }
      return new HttpResponse(null, { status: 204 })
    },
  )
  worker.use(
    handleStaffMeGet({
      body: {
        id: testId(1),
        email: 'manager@sphericon.test',
        permissions: [
          StaffPermission.STAFF_MEMBERS_READ,
          StaffPermission.STAFF_GRANTS_GRANT,
          StaffPermission.JOBS_READ,
        ],
      },
    }),
    handleStaffMembersList(() => HttpResponse.json({ items: [member] })),
    handleStaffMembersGrant(({ params: { id, permission } }) => {
      attempts.push({ id, permission })
      return grant()
    }),
    handleStaffAuthReconfirmTotp(async ({ request }) => {
      const { code } = await request.json()
      codes.push(code)
      return new HttpResponse(null, { status: 204 })
    }),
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

  const confirm = screen.getByRole('dialog', { name: 'Confirm your Staff session' })
  await expect.element(confirm).toBeInTheDocument()
  await expectAccessible()
  await confirm.getByLabelText(/^Authentication code/).fill('123456')
  await confirm.getByRole('button', { name: 'Confirm code' }).click()

  await expect.element(dialog.getByText('View jobs')).toBeInTheDocument()
  expect(codes).toEqual(['123456'])
  const request = { id: member.id, permission: StaffPermission.JOBS_READ }
  expect(attempts).toEqual([request, request])
})

test('viewing Staff members can include disabled identities without showing changes', async () => {
  worker.use(
    handleStaffMeGet({
      body: {
        id: testId(1),
        email: 'reader@sphericon.test',
        permissions: [StaffPermission.STAFF_MEMBERS_READ],
      },
    }),
    handleStaffMembersList({
      body: {
        items: [
          {
            id: testId(7),
            email: EMAIL,
            permissions: [StaffPermission.JOBS_READ],
            disabledAt: '2026-12-01T10:00:00Z',
          },
        ],
      },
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
  await expectAccessible()
})
