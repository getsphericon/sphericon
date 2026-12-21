import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleStaffInstanceGetLicense,
  handleStaffMeGet,
  handleStaffMeReplaceAuthenticator,
  handleStaffMeStartAuthenticatorReplacement,
} from '../generated/staff/msw.gen.ts'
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
    handleStaffMeGet(() => session()),
    handleStaffInstanceGetLicense({ body: staffLicense() }),
    handleStaffMeStartAuthenticatorReplacement({
      body: {
        challenge: 'staff-replacement',
        enrolment: { secret: 'JBSWY3DPEHPK3PXP', uri: 'otpauth://totp/staff' },
      },
    }),
    handleStaffMeReplaceAuthenticator(async (info) => {
      session = () => problem(401, { detail: 'unauthorized' })
      return await recording(bodies)(info)
    }),
  )
  const { screen, router } = await renderApp('/console/account')
  await expect.element(screen.getByRole('heading', { name: 'Account settings' })).toBeVisible()
  await expectAccessible()

  await screen.getByRole('button', { name: 'Replace authenticator' }).click()
  await screen.getByRole('button', { name: 'Generate setup key' }).click()
  await expect.element(screen.getByLabelText('Or enter this key')).toHaveValue('JBSWY3DPEHPK3PXP')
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
    handleStaffMeGet(signedIn),
    handleStaffInstanceGetLicense({ body: staffLicense() }),
    handleStaffMeStartAuthenticatorReplacement({
      body: {
        challenge: 'staff-replacement',
        enrolment: { secret: 'JBSWY3DPEHPK3PXP', uri: 'otpauth://totp/staff' },
      },
    }),
    handleStaffMeReplaceAuthenticator(recording(bodies)),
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
    handleStaffMeGet(() => session()),
    handleStaffInstanceGetLicense({ body: staffLicense() }),
    handleStaffMeStartAuthenticatorReplacement(() => {
      session = () => problem(401, { detail: 'unauthorized' })
      return problem(401, { detail: 'unauthorized' })
    }),
  )
  const { screen, router } = await renderApp('/console/account')
  await screen.getByRole('button', { name: 'Replace authenticator' }).click()
  await screen.getByRole('button', { name: 'Generate setup key' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/console/sign-in')
})
