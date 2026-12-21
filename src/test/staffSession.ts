import { ProblemCode } from '../generated/staff-orval/models.ts'
import type { StaffPermission } from '../generated/staff-orval/models.ts'
import { getStaffMeGetMockHandler } from '../generated/staff-orval/staff-member/staff-member.msw.ts'
import { staffMe } from './payloads.ts'
import { staffProblem as problem } from './problem.ts'
import type { Screen } from './renderWithProviders.tsx'

// The handler that signs in a Staff member with the permissions given, every one without.
export function signedInStaff(permissions?: StaffPermission[]) {
  return getStaffMeGetMockHandler(staffMe(permissions))
}

// The refusal of a write made on a Staff session whose TOTP confirmation is stale.
export function reconfirmationRequired() {
  return problem(403, { code: ProblemCode.staff_totp_reconfirmation_required })
}

// The dialog that asks a Staff member to confirm their session.
export function staffSessionDialog(screen: Screen) {
  return screen.getByRole('dialog', { name: 'Confirm your Staff session' })
}

// Confirms the Staff session with the code, in the dialog the refusal opened.
export async function confirmStaffSession(screen: Screen, code: string) {
  const dialog = staffSessionDialog(screen)
  await dialog.getByLabelText(/^Authentication code/).fill(code)
  await dialog.getByRole('button', { name: 'Confirm code' }).click()
}
