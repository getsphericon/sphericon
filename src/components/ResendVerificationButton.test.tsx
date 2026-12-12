import { HttpResponse } from 'msw'
import { useImperativeHandle } from 'react'
import type { Ref } from 'react'
import { expect, test, vi } from 'vitest'

import {
  handleSiteAuthResendVerification,
  handleSiteAuthSigninProviders,
} from '../generated/site/msw.gen.ts'
import { inTurn } from '../test/answers.ts'
import { problem } from '../test/problem.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { worker } from '../test/worker.ts'
import { ResendVerificationButton } from './ResendVerificationButton.tsx'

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

test('with a site key the button waits for a token, sends it, and checks again after a refusal', async () => {
  widget.renders.length = 0
  widget.resets = 0
  const bodies: { email: string; turnstileToken?: string }[] = []
  const answers = inTurn<Response>(
    () => problem(400, { code: 'bot_check_failed', detail: 'the bot check failed' }),
    () => new HttpResponse(null, { status: 202 }),
  )
  worker.use(
    handleSiteAuthSigninProviders({
      body: { items: [], signUpOpen: true, turnstileSiteKey: 'site-key' },
    }),
    handleSiteAuthResendVerification(async ({ request }) => {
      bodies.push(await request.json())
      return answers()
    }),
  )
  const { screen } = await renderWithRouter(
    <ResendVerificationButton email="user@example.com" variant="default" />,
  )
  await expect.element(screen.getByRole('button', { name: 'Solve check' })).toBeVisible()
  expect(widget.renders[0]).toEqual({ siteKey: 'site-key', action: 'verification_resend' })

  await expect
    .element(screen.getByRole('button', { name: 'Resend verification email' }))
    .toBeDisabled()
  await screen.getByRole('button', { name: 'Solve check' }).click()
  await screen.getByRole('button', { name: 'Resend verification email' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ email: 'user@example.com', turnstileToken: 'token-0' }])
  await expect.poll(() => widget.resets).toBe(1)
  await expect
    .element(screen.getByRole('button', { name: 'Resend verification email' }))
    .toBeDisabled()

  // The refusal's notification covers the page: the person has read it and sent it away.
  await screen.getByRole('alert').getByRole('button', { name: 'Close' }).click()
  await screen.getByRole('button', { name: 'Solve check' }).click()
  await screen.getByRole('button', { name: 'Resend verification email' }).click()
  await expect.poll(() => bodies.map((b) => b.turnstileToken)).toEqual(['token-0', 'token-1'])
})

test('without a site key no widget is rendered and the request carries no token', async () => {
  widget.renders.length = 0
  const bodies: unknown[] = []
  worker.use(
    handleSiteAuthResendVerification(async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 202 })
    }),
  )
  const { screen } = await renderWithRouter(
    <ResendVerificationButton email="user@example.com" variant="default" />,
  )

  await screen.getByRole('button', { name: 'Resend verification email' }).click()

  await expect.poll(() => bodies).toEqual([{ email: 'user@example.com' }])
  expect(widget.renders).toEqual([])
})
