import { expect, test } from 'vitest'

import { handleStaffAuthLogin, handleStaffAuthSecondFactor } from '../generated/staff/msw.gen.ts'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { problem } from '../test/problem.ts'
import { recording } from '../test/recording.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { ConsoleLoginPage } from './login.tsx'

const staff = { id: testId(1), email: 'ops@example.com' }

// The entry the test router starts on, and the console home a sign-in opens.
const START = '/workspaces/101'
const CONSOLE_HOME = routeMount(consoleHomeRoute).initialPath

test('a TOTP challenge asks for a code and opens the console', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleStaffAuthLogin({ body: { outcome: 'challenge', challenge: 'signed' } }),
    handleStaffAuthSecondFactor(recording(bodies, staff)),
  )
  const { screen, router } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()
  await screen.getByLabelText(/^Authentication code/).fill('123456')
  expect(router.state.location.pathname).toBe(START)
  await screen.getByRole('button', { name: 'Verify' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(CONSOLE_HOME)
  expect(bodies).toEqual([{ challenge: 'signed', code: '123456' }])
})

test('first login shows the enrolment secret and confirms it with the first code', async () => {
  worker.use(
    handleStaffAuthLogin({
      body: {
        outcome: 'enrolment',
        challenge: 'signed',
        enrolment: {
          secret: 'JBSWY3DPEHPK3PXP',
          uri: 'otpauth://totp/x',
        },
      },
    }),
    handleStaffAuthSecondFactor({ body: staff }),
  )
  const { screen, router } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()

  await expect.element(screen.getByText('JBSWY3DPEHPK3PXP')).toBeInTheDocument()
  await expectAccessible()
  await screen.getByLabelText(/^Authentication code/).fill('654321')
  await screen.getByRole('button', { name: 'Confirm and sign in' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(CONSOLE_HOME)
})

test('a wrong password shows the error and stays on the password step', async () => {
  worker.use(handleStaffAuthLogin(() => problem(401, { detail: 'Invalid credentials' })))
  const { screen, router } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('wrong')
  await screen.getByRole('button', { name: 'Sign in' }).click()

  await expect.element(screen.getByText('Invalid credentials')).toBeInTheDocument()
  expect(router.state.location.pathname).toBe(START)
})

// A refused login counts against the throttle, which keeps no attempt without an address.
test('a login with an empty address or password shows it as required and sends nothing', async () => {
  const bodies: unknown[] = []
  worker.use(handleStaffAuthLogin(recording(bodies, { outcome: 'challenge', challenge: 'signed' })))
  const { screen } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Password/).fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()
  await expect
    .element(screen.getByLabelText(/^Email/))
    .toHaveAccessibleDescription('This field is required')

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('')
  await screen.getByRole('button', { name: 'Sign in' }).click()
  await expect
    .element(screen.getByLabelText(/^Password/))
    .toHaveAccessibleDescription('This field is required')
  expect(bodies).toEqual([])
})

test('a rate-limited attempt says how long to wait', async () => {
  worker.use(handleStaffAuthLogin(() => problem(429, { retryAfter: 90 })))
  const { screen } = await renderWithRouter(<ConsoleLoginPage />)

  await screen.getByLabelText(/^Email/).fill('ops@example.com')
  await screen.getByLabelText(/^Password/).fill('secret')
  await screen.getByRole('button', { name: 'Sign in' }).click()

  await expect.element(screen.getByText(/Try again in 2 minutes/)).toBeInTheDocument()
})
