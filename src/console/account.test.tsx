import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type { StaffReplaceAuthenticatorInput } from '../generated/staff-orval/models.ts'
import { getStaffMeStartAuthenticatorReplacementMockHandler } from '../generated/staff-orval/staff-member/staff-member.msw.ts'
import {
  getStaffMeGetUrl,
  getStaffMeReplaceAuthenticatorUrl,
  getStaffMeStartAuthenticatorReplacementUrl,
} from '../generated/staff-orval/staff-member/staff-member.ts'
import { getStaffInstanceGetLicenseMockHandler } from '../generated/staff-orval/staffmember-instance/staffmember-instance.msw.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { staffLicense, staffMe } from '../test/payloads.ts'
import { staffProblem as problem } from '../test/problem.ts'
import { recording } from '../test/recording.ts'
import { renderApp } from '../test/renderWithRouter.tsx'
import { worker } from '../test/worker.ts'

// Built per request: a Response body is read once.
const signedIn = () => HttpResponse.json(staffMe([]))

test('Staff account settings open directly and confirm a replacement authenticator', async () => {
  const bodies: unknown[] = []
  // The server ends the session with the replacement: the next read of it is refused.
  let session = signedIn
  worker.use(
    http.get(getStaffMeGetUrl(), () => session()),
    getStaffInstanceGetLicenseMockHandler(staffLicense()),
    getStaffMeStartAuthenticatorReplacementMockHandler({
      challenge: 'staff-replacement',
      enrolment: { secret: 'JBSWY3DPEHPK3PXP', uri: 'otpauth://totp/staff' },
    }),
    http.post<PathParams, StaffReplaceAuthenticatorInput>(
      getStaffMeReplaceAuthenticatorUrl(),
      async (info) => {
        session = () => problem(401, { detail: 'unauthorized' })
        return recording(bodies)(info)
      },
    ),
  )
  const { screen, router } = await renderApp('/console/account')
  await expect.element(screen.getByRole('heading', { name: 'Account settings' })).toBeVisible()
  await expectAccessible()

  await screen.getByRole('button', { name: 'Replace authenticator' }).click()
  await screen.getByRole('button', { name: 'Generate setup key' }).click()
  await screen.getByRole('button', { name: 'Show setup key' }).click()
  await expect
    .element(screen.getByLabelText('Setup key', { exact: true }))
    .toHaveValue('JBSWY3DPEHPK3PXP')
  await expectAccessible()
  await screen.getByLabelText(/^Current password/).fill('staff password')
  await screen.getByLabelText(/^Current authenticator code/).fill('123456')
  await screen.getByLabelText(/^New authenticator code/).fill('654321')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/console/sign-in')
  expect(bodies).toEqual([
    {
      challenge: 'staff-replacement',
      currentPassword: 'staff password',
      code: '123456',
      newCode: '654321',
    },
  ])
})

test('a replacement with blank authenticator codes sends nothing', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.get(getStaffMeGetUrl(), signedIn),
    getStaffInstanceGetLicenseMockHandler(staffLicense()),
    getStaffMeStartAuthenticatorReplacementMockHandler({
      challenge: 'staff-replacement',
      enrolment: { secret: 'JBSWY3DPEHPK3PXP', uri: 'otpauth://totp/staff' },
    }),
    http.post<PathParams, StaffReplaceAuthenticatorInput>(
      getStaffMeReplaceAuthenticatorUrl(),
      recording(bodies),
    ),
  )
  const { screen } = await renderApp('/console/account')

  await screen.getByRole('button', { name: 'Replace authenticator' }).click()
  await screen.getByRole('button', { name: 'Generate setup key' }).click()
  await screen.getByLabelText(/^Current password/).fill('staff password')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByLabelText(/^Current authenticator code/))
    .toHaveAttribute('aria-invalid', 'true')
  await expect
    .element(screen.getByLabelText(/^New authenticator code/))
    .toHaveAttribute('aria-invalid', 'true')
  expect(bodies).toEqual([])
})

test('a Staff session that ended during a write leads to the login', async () => {
  let session = signedIn
  worker.use(
    http.get(getStaffMeGetUrl(), () => session()),
    getStaffInstanceGetLicenseMockHandler(staffLicense()),
    http.post(getStaffMeStartAuthenticatorReplacementUrl(), () => {
      session = () => problem(401, { detail: 'unauthorized' })
      return problem(401, { detail: 'unauthorized' })
    }),
  )
  const { screen, router } = await renderApp('/console/account')
  await screen.getByRole('button', { name: 'Replace authenticator' }).click()
  await screen.getByRole('button', { name: 'Generate setup key' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/console/sign-in')
})
