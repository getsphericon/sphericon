import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test, vi } from 'vitest'

import type { SiteResendVerificationInput } from '../generated/site-orval/models.ts'
import { getSiteAuthSignInProvidersListMockHandler } from '../generated/site-orval/site-auth/site-auth.msw.ts'
import { getSiteAuthVerificationEmailsCreateUrl } from '../generated/site-orval/site-auth/site-auth.ts'
import { inTurn } from '../test/answers.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { siteRefusal } from '../test/siteRefusal.ts'
import { widget } from '../test/turnstileState.ts'
import { worker } from '../test/worker.ts'
import { ResendVerificationButton } from './ResendVerificationButton.tsx'

vi.mock('@marsidev/react-turnstile', async () => import('../test/turnstile.tsx'))

test('with a site key the button waits for a token, sends it, and checks again after a refusal', async () => {
  widget.renders.length = 0
  widget.resets = 0
  const bodies: { email: string; turnstileToken?: string }[] = []
  const answers = inTurn<Response>(
    () => siteRefusal(400, { fields: {}, form: 'the bot check failed' }),
    () => new HttpResponse(null, { status: 202 }),
  )
  worker.use(
    getSiteAuthSignInProvidersListMockHandler({
      items: [],
      signUpOpen: true,
      turnstileSiteKey: 'site-key',
    }),
    http.post<PathParams, SiteResendVerificationInput>(
      getSiteAuthVerificationEmailsCreateUrl(),
      async ({ request }) => {
        bodies.push(await request.json())
        return answers()
      },
    ),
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
    http.post<PathParams, SiteResendVerificationInput>(
      getSiteAuthVerificationEmailsCreateUrl(),
      async ({ request }) => {
        bodies.push(await request.json())
        return new HttpResponse(null, { status: 202 })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <ResendVerificationButton email="user@example.com" variant="default" />,
  )

  await screen.getByRole('button', { name: 'Resend verification email' }).click()

  await expect.poll(() => bodies).toEqual([{ email: 'user@example.com' }])
  expect(widget.renders).toEqual([])
})
