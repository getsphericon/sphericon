import { HttpResponse } from 'msw'
import { useImperativeHandle } from 'react'
import type { Ref } from 'react'
import { expect, test, vi } from 'vitest'

import {
  handleSiteAuthForgotPassword,
  handleSiteAuthSigninProviders,
} from '../../generated/site/msw.gen.ts'
import { Route as forgotRoute } from '../../routes/forgot-password.tsx'
import { inTurn } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import { renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ForgotPasswordPage } from './forgot-password.tsx'

const SOLVE = 'Solve check'
// Cloudflare's widget is stubbed at its module boundary: a button stands for the person (or the
// invisible check) getting a token, and a reset is recorded.
const widget = vi.hoisted(() => ({
  renders: [] as { siteKey: string; action: string }[],
  resets: 0,
}))
vi.mock('@marsidev/react-turnstile', () => ({
  Turnstile: (props: {
    siteKey: string
    options?: { action?: string }
    onSuccess?: (token: string) => void
    ref?: Ref<{ reset: () => void }>
  }) => {
    useImperativeHandle(props.ref, () => ({
      reset: () => {
        widget.resets += 1
      },
    }))
    widget.renders.push({ siteKey: props.siteKey, action: props.options?.action ?? '' })
    return (
      <button
        type="button"
        onClick={() => {
          props.onSuccess?.(`token-${widget.resets}`)
        }}
      >
        {SOLVE}
      </button>
    )
  },
}))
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

test('shows a refusal of the reset address under Email', async () => {
  worker.use(
    handleSiteAuthForgotPassword(() => problem(400, { errors: { email: 'Address refused' } })),
  )
  const { screen } = await renderWithRouter(<ForgotPasswordPage />, routeMount(forgotRoute))
  const email = screen.getByLabelText(/^Email/)
  await email.fill('user@example.com')
  await screen.getByRole('button', { name: 'Send reset link' }).click()
  await expect.element(email).toHaveAccessibleDescription('Address refused')
  await expect.element(screen.getByRole('alert')).not.toBeInTheDocument()
})

test('tells how many minutes to wait when the 429 carries a retry time', async () => {
  worker.use(handleSiteAuthForgotPassword(() => problem(429, { retryAfter: 3600 })))
  const { screen } = await renderWithRouter(<ForgotPasswordPage />)

  await screen.getByLabelText(/^Email/).fill('user@example.com')
  await screen.getByRole('button', { name: 'Send reset link' }).click()

  await expect.element(screen.getByText(/Try again in 60 minutes/)).toBeInTheDocument()
})

test('with a site key the form waits for a token, sends it, and checks again after a refusal', async () => {
  widget.renders.length = 0
  widget.resets = 0
  const bodies: { turnstileToken?: string }[] = []
  const answers = inTurn<Response>(
    () => problem(400, { code: 'bot_check_failed', detail: 'the bot check failed' }),
    () => new HttpResponse(null, { status: 202 }),
  )
  worker.use(
    handleSiteAuthSigninProviders({
      body: { items: [], signUpOpen: true, turnstileSiteKey: 'site-key' },
    }),
    handleSiteAuthForgotPassword(async ({ request }) => {
      bodies.push(await request.json())
      return answers()
    }),
  )
  const { screen } = await renderWithRouter(<ForgotPasswordPage />)
  await expect.element(screen.getByRole('button', { name: 'Solve check' })).toBeVisible()
  expect(widget.renders[0]).toEqual({ siteKey: 'site-key', action: 'password_recovery' })
  await screen.getByLabelText(/^Email/).fill('user@example.com')

  await expect.element(screen.getByRole('button', { name: 'Send reset link' })).toBeDisabled()
  await screen.getByRole('button', { name: 'Solve check' }).click()
  await screen.getByRole('button', { name: 'Send reset link' }).click()

  await expect.element(screen.getByText('the bot check failed')).toBeInTheDocument()
  expect(bodies.map((b) => b.turnstileToken)).toEqual(['token-0'])
  expect(widget.resets).toBe(1)
  await expect.element(screen.getByRole('button', { name: 'Send reset link' })).toBeDisabled()

  await screen.getByRole('button', { name: 'Solve check' }).click()
  await screen.getByRole('button', { name: 'Send reset link' }).click()
  await expect.poll(() => bodies.map((b) => b.turnstileToken)).toEqual(['token-0', 'token-1'])
})

test('without a site key no widget is rendered and the request carries no token', async () => {
  widget.renders.length = 0
  const bodies: unknown[] = []
  worker.use(
    handleSiteAuthForgotPassword(async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 202 })
    }),
  )
  const { screen } = await renderWithRouter(<ForgotPasswordPage />)

  await screen.getByLabelText(/^Email/).fill('user@example.com')
  await screen.getByRole('button', { name: 'Send reset link' }).click()

  await expect.poll(() => bodies).toEqual([{ email: 'user@example.com' }])
  expect(widget.renders).toEqual([])
})
