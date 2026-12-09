import { expect, test } from 'vitest'

import { handleSiteAuthForgotPassword } from '../../generated/site/msw.gen.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import { renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { ForgotPasswordPage } from './forgot-password.tsx'

test('a password reset request opens a confirmation page that can be reopened', async () => {
  // The API returns 202 whether or not the address exists.
  const requests: unknown[] = []
  worker.use(handleSiteAuthForgotPassword(recording(requests, {}, 202)))
  const { screen, router } = await renderApp('/forgot-password')

  await screen.getByLabelText(/^Email/).fill('user@example.com')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Send reset link' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/forgot-password/check-email')
  await screen.unmount()

  const reopened = await renderApp('/forgot-password/check-email')
  await expect
    .element(reopened.screen.getByRole('heading', { name: 'Check your email' }))
    .toBeVisible()
  await expectAccessible()
  expect(requests).toEqual([{ email: 'user@example.com' }])
  await reopened.screen.getByRole('link', { name: 'Enter another email address' }).click()
  await expect.element(reopened.screen.getByLabelText(/^Email/)).toHaveValue('')
})

test('tells how many minutes to wait when the 429 carries a retry time', async () => {
  worker.use(handleSiteAuthForgotPassword(() => problem(429, { retryAfter: 3600 })))
  const { screen } = await renderWithRouter(<ForgotPasswordPage />)

  await screen.getByLabelText(/^Email/).fill('user@example.com')
  await screen.getByRole('button', { name: 'Send reset link' }).click()

  await expect.element(screen.getByText(/Try again in 60 minutes/)).toBeInTheDocument()
})
