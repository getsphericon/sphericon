import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleStaffInstanceGetState,
  handleStaffMeGet,
  handleStaffMeReplaceAuthenticator,
  handleStaffMeStartAuthenticatorReplacement,
} from '../generated/staff/msw.gen.ts'
import { handleStaffWorkspacesList } from '../generated/staffee/msw.gen.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { problem } from '../test/problem.ts'
import { recording } from '../test/recording.ts'
import { renderApp } from '../test/renderWithRouter.tsx'
import { worker } from '../test/worker.ts'

test('Staff account settings open directly and confirm a replacement authenticator', async () => {
  const bodies: unknown[] = []
  // The server ends the session with the replacement: the next read of it is refused.
  let session: Response = HttpResponse.json({
    id: testId(1),
    email: 'ops@example.com',
    permissions: [],
  })
  worker.use(
    handleStaffMeGet(() => session),
    handleStaffWorkspacesList(() => problem(404, 'Not found')),
    handleStaffInstanceGetState({
      body: {
        telemetry: { enabled: true, locked: false },
        noticeAcknowledged: true,
        telemetrySchemaUrl: 'https://docs.example.test/schema',
      },
    }),
    handleStaffMeStartAuthenticatorReplacement({
      body: {
        challenge: 'staff-replacement',
        enrolment: { secret: 'JBSWY3DPEHPK3PXP', uri: 'otpauth://totp/staff' },
      },
    }),
    handleStaffMeReplaceAuthenticator(async (info) => {
      session = problem(401, { detail: 'unauthorized' })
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

  await expect.poll(() => router.state.location.pathname).toBe('/console/login')
  expect(bodies).toEqual([
    {
      challenge: 'staff-replacement',
      currentPassword: 'staff password',
      code: '123456',
      newCode: '654321',
    },
  ])
})

test('a Staff session that ended during a write leads to the login', async () => {
  let session: Response = HttpResponse.json({
    id: testId(1),
    email: 'ops@example.com',
    permissions: [],
  })
  worker.use(
    handleStaffMeGet(() => session),
    handleStaffWorkspacesList(() => problem(404, 'Not found')),
    handleStaffMeStartAuthenticatorReplacement(() => {
      session = problem(401, { detail: 'unauthorized' })
      return problem(401, { detail: 'unauthorized' })
    }),
  )
  const { screen, router } = await renderApp('/console/account')
  await screen.getByRole('button', { name: 'Replace authenticator' }).click()
  await screen.getByRole('button', { name: 'Generate setup key' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/console/login')
})
