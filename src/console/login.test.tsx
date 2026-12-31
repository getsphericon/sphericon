import { http } from 'msw'
import type { PathParams } from 'msw'
import { expect, test, vi } from 'vitest'

import type { StaffSecondFactorInput, StaffLoginInput } from '../generated/staff-orval/models.ts'
import {
  getStaffSessionCreateMockHandler,
  getStaffSessionSecondFactorCreateMockHandler,
} from '../generated/staff-orval/staffmember-auth/staffmember-auth.msw.ts'
import {
  getStaffSessionSecondFactorCreateUrl,
  getStaffSessionCreateUrl,
} from '../generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'
import { Route as loginRoute } from '../routes/console/sign-in.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { staffProblem as problem } from '../test/problem.ts'
import { idle } from '../test/queryClients.ts'
import { recording } from '../test/recording.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { ConsoleLoginPage } from './login.tsx'

const staff = { id: testId(1), email: 'ops@example.com' }

// The entry the test router starts on, and the Staff console home a sign-in opens.
const START = '/workspaces/101'
const CONSOLE_HOME = routeMount(consoleHomeRoute).initialPath

test('a complete TOTP code opens the Staff console automatically', async () => {
  const bodies: unknown[] = []
  worker.use(
    getStaffSessionCreateMockHandler({
      outcome: 'challenge',
      challenge: 'signed',
      challengeLifetimeSeconds: 300,
    }),
    http.post<PathParams, StaffSecondFactorInput>(
      getStaffSessionSecondFactorCreateUrl(),
      recording(bodies, staff),
    ),
  )
  const { screen, router } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()
  const firstDigit = screen.getByLabelText(/^Authentication code/)
  await firstDigit.fill('12345')
  expect(router.state.location.pathname).toBe(START)
  expect(bodies).toEqual([])
  await screen.getByLabelText('Digit 6').fill('6')

  await expect.poll(() => router.state.location.pathname).toBe(CONSOLE_HOME)
  expect(bodies).toEqual([{ challenge: 'signed', code: '123456' }])
})

test('first login shows the enrolment secret and confirms it with the first code', async () => {
  worker.use(
    getStaffSessionCreateMockHandler({
      outcome: 'enrolment',
      challenge: 'signed',
      challengeLifetimeSeconds: 300,
      enrolment: {
        secret: 'JBSWY3DPEHPK3PXP',
        uri: 'otpauth://totp/x',
      },
    }),
    getStaffSessionSecondFactorCreateMockHandler(staff),
  )
  const { screen, router } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()

  await screen.getByRole('button', { name: 'Show setup key' }).click()
  await expect
    .element(screen.getByLabelText('Setup key', { exact: true }))
    .toHaveValue('JBSWY3DPEHPK3PXP')
  const copy = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined)
  try {
    await screen.getByRole('button', { name: 'Copy Setup key' }).click()
    expect(copy).toHaveBeenCalledWith('JBSWY3DPEHPK3PXP')
  } finally {
    copy.mockRestore()
  }
  await expectAccessible()
  await screen.getByLabelText(/^Authentication code/).fill('654321')

  await expect.poll(() => router.state.location.pathname).toBe(CONSOLE_HOME)
})

test('Back to sign in abandons a pending Staff code even if the next challenge is identical', async () => {
  const answer = Promise.withResolvers<Response>()
  const asked = Promise.withResolvers<Request>()
  worker.use(
    getStaffSessionCreateMockHandler({
      outcome: 'challenge',
      challenge: 'signed',
      challengeLifetimeSeconds: 300,
    }),
    http.post<PathParams, StaffSecondFactorInput>(
      getStaffSessionSecondFactorCreateUrl(),
      async ({ request }) => {
        asked.resolve(request)
        return answer.promise
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleLoginPage />, routeMount(loginRoute))
  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  const password = screen.getByLabelText(/^Password/)
  await password.fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()
  const code = screen.getByLabelText(/^Authentication code/)
  await code.fill('123456')
  await asked.promise
  await screen.getByRole('button', { name: 'Back to sign in' }).click()
  await password.fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()
  await code.fill('7')
  answer.resolve(problem(400, { errors: { code: 'Old code refused' } }))
  await idle()
  await expect.element(code).toHaveValue('7')
  await expect.element(screen.getByText('Old code refused')).not.toBeInTheDocument()
})

test('Staff sign-in shows each refusal on the cleared field', async () => {
  worker.use(
    http.post<PathParams, StaffLoginInput>(getStaffSessionCreateUrl(), () =>
      problem(400, { errors: { password: 'Password refused' } }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleLoginPage />, routeMount(loginRoute))
  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  const password = screen.getByLabelText(/^Password/)
  await password.fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()
  await expect.element(password).toHaveAccessibleDescription('Password refused')
  await expect.element(password).toHaveValue('')

  worker.use(
    getStaffSessionCreateMockHandler({
      outcome: 'challenge',
      challenge: 'signed',
      challengeLifetimeSeconds: 300,
    }),
    http.post<PathParams, StaffSecondFactorInput>(getStaffSessionSecondFactorCreateUrl(), () =>
      problem(400, { errors: { code: 'Code refused' } }),
    ),
  )
  await password.fill('fresh')
  await screen.getByRole('button', { name: 'Sign in' }).click()
  const code = screen.getByLabelText(/^Authentication code/)
  await code.fill('123456')
  await expect.element(screen.getByText('Code refused')).toBeVisible()
  await expect.element(code).toHaveValue('')
  await expect.element(screen.getByText('Sign in failed')).not.toBeInTheDocument()
})

test('a rejected code clears and refocuses the input for an automatic retry', async () => {
  worker.use(
    getStaffSessionCreateMockHandler({
      outcome: 'challenge',
      challenge: 'signed',
      challengeLifetimeSeconds: 300,
    }),
    http.post<PathParams, StaffSecondFactorInput>(getStaffSessionSecondFactorCreateUrl(), () =>
      problem(401, { detail: 'Invalid code' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()

  const firstDigit = screen.getByLabelText(/^Authentication code/)
  await firstDigit.fill('123456')
  await expect.element(screen.getByRole('alert')).toBeVisible()
  await expect.element(screen.getByText('Sign in failed')).toBeVisible()
  await expect.element(screen.getByText('Invalid code')).toBeVisible()
  await expect.element(firstDigit).toHaveValue('')
  await expect.element(firstDigit).toHaveFocus()

  worker.use(getStaffSessionSecondFactorCreateMockHandler(staff))
  await firstDigit.fill('654321')
  await expect.poll(() => router.state.location.pathname).toBe(CONSOLE_HOME)
})

test('an expired verification step asks for the password again', async () => {
  worker.use(
    getStaffSessionCreateMockHandler({
      outcome: 'challenge',
      challenge: 'signed',
      challengeLifetimeSeconds: 1,
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()

  await expect
    .element(screen.getByRole('alert'))
    .toHaveTextContent('The verification step expired. Enter your password again.')
  await expect.element(screen.getByLabelText(/^Email/)).toHaveValue('ops@example.com')
  await expect.element(screen.getByLabelText(/^Password/)).toHaveValue('')
})

test('a wrong password shows the error and stays on the password step', async () => {
  worker.use(
    http.post<PathParams, StaffLoginInput>(getStaffSessionCreateUrl(), () =>
      problem(401, { detail: 'Invalid credentials' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('wrong')
  await screen.getByRole('button', { name: 'Sign in' }).click()

  await expect.element(screen.getByText('Invalid credentials')).toBeInTheDocument()
  expect(router.state.location.pathname).toBe(START)
})

test('a rate-limited attempt says how long to wait', async () => {
  worker.use(
    http.post<PathParams, StaffLoginInput>(getStaffSessionCreateUrl(), () =>
      problem(429, { retryAfter: 90 }),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()

  await expect.element(screen.getByText(/Try again in 2 minutes/)).toBeInTheDocument()
})
