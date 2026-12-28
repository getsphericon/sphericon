import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { StrictMode } from 'react'
import { expect, test } from 'vitest'

import type { SiteVerifyEmailInput } from '../../generated/site-orval/models.ts'
import { getSiteAuthEmailVerificationsCreateUrl } from '../../generated/site-orval/site-auth/site-auth.ts'
import { getSiteSignUpItemsListMockHandler } from '../../generated/site-orval/site-sign-up-items/site-sign-up-items.msw.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as verifyEmailRoute } from '../../routes/verify-email.tsx'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { inTurn } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { SIGNUP_TERMS, SIGNUP_TERMS_NAME } from '../../test/signupItems.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { VerifyEmailPage } from './verify-email.tsx'

const LANDING = 'JoinedWs'
const mount = routeMount(verifyEmailRoute)
const MOUNT = withSearch(mount, { token: 'tok-v' })
const LANDING_PATH = routeMount(overviewRoute, { workspaceId: LANDING }).initialPath

async function fillAndSubmit(screen: Screen, confirm: string) {
  await screen.getByLabelText(/^Password/).fill('s3cret-pass')
  await screen.getByLabelText(/^Confirm password/).fill(confirm)
  await screen.getByRole('button', { name: 'Set password' }).click()
}

test('sends the token alone, once under StrictMode too, and opens the workspace the answer names', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteVerifyEmailInput>(
      getSiteAuthEmailVerificationsCreateUrl(),
      recording(bodies, { landingWorkspaceId: LANDING }),
    ),
  )
  const { screen, router } = await renderWithRouter(
    <StrictMode>
      <VerifyEmailPage />
    </StrictMode>,
    MOUNT,
  )

  await expect.poll(() => router.state.location.pathname).toBe(LANDING_PATH)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  expect(bodies).toEqual([{ token: 'tok-v' }])
  await expect.element(screen.getByRole('button', { name: 'Set password' })).not.toBeInTheDocument()
})

test('a verified person who joined no Workspace goes to the app, which says where', async () => {
  worker.use(
    http.post<PathParams, SiteVerifyEmailInput>(getSiteAuthEmailVerificationsCreateUrl(), () =>
      HttpResponse.json({ landingWorkspaceId: null }),
    ),
  )
  const { router } = await renderWithRouter(<VerifyEmailPage />, MOUNT)

  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
})

test('asks for a password when the link is not in the Sign-up browser and resends with it', async () => {
  const bodies: unknown[] = []
  // The answers in turn: the token alone is asked for a password, the resend with one accepted
  // (the bodies below show which carried a password).
  const answers = inTurn<Response>(
    () => siteRefusal(428, { fields: {}, form: 'set a password' }),
    () => HttpResponse.json({ landingWorkspaceId: LANDING }),
  )
  worker.use(
    http.post<PathParams, SiteVerifyEmailInput>(
      getSiteAuthEmailVerificationsCreateUrl(),
      recording(bodies, answers),
    ),
  )
  const { screen, router } = await renderWithRouter(<VerifyEmailPage />, MOUNT)

  await expect.element(screen.getByText(/make sure only you can access this account/)).toBeVisible()
  await fillAndSubmit(screen, 's3cret-pass')

  await expect.poll(() => router.state.location.pathname).toBe(LANDING_PATH)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  expect(bodies).toEqual([{ token: 'tok-v' }, { token: 'tok-v', password: 's3cret-pass' }])
})

test('does not send a password when the confirmation differs', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteVerifyEmailInput>(
      getSiteAuthEmailVerificationsCreateUrl(),
      recording(bodies, () => siteRefusal(428, { fields: {}, form: 'set a password' })),
    ),
  )
  const { screen } = await renderWithRouter(<VerifyEmailPage />, MOUNT)

  await fillAndSubmit(screen, 'something-else')

  await expect.element(screen.getByText('Passwords do not match')).toBeInTheDocument()
  await expectAccessible()
  expect(bodies).toEqual([{ token: 'tok-v' }])
})

test('shows the invalid-link message with a sign-in link when the link is rejected', async () => {
  worker.use(
    http.post<PathParams, SiteVerifyEmailInput>(getSiteAuthEmailVerificationsCreateUrl(), () =>
      siteRefusal(400, {
        fields: {},
        form: 'invalid or expired verification link',
        code: 'invalid_reference',
      }),
    ),
  )
  const { screen } = await renderWithRouter(<VerifyEmailPage />, MOUNT)

  await expect
    .element(screen.getByText('This verification link is invalid or has expired'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Set password' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Sign in' }))
    .toHaveAttribute('href', loginRoute.to)
})

test('says the link expired, and offers a way to ask for a new one, when the link is gone', async () => {
  worker.use(
    http.post<PathParams, SiteVerifyEmailInput>(getSiteAuthEmailVerificationsCreateUrl(), () =>
      siteRefusal(410, { fields: {}, form: 'this verification link has expired' }),
    ),
  )
  const { screen } = await renderWithRouter(<VerifyEmailPage />, MOUNT)

  await expect.element(screen.getByText('This verification link has expired')).toBeInTheDocument()
  await expect
    .element(screen.getByText(/Sign in to request a new verification link/))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Set password' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Sign in' }))
    .toHaveAttribute('href', loginRoute.to)
})

test('offers no form when the address carries no token', async () => {
  const { screen } = await renderWithRouter(<VerifyEmailPage />, withSearch(mount, { token: '' }))

  await expect
    .element(screen.getByText('This verification link is invalid or has expired'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Set password' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Sign in' }))
    .toHaveAttribute('href', loginRoute.to)
})

test('offers a retry that sends the token again after a server failure', async () => {
  const bodies: unknown[] = []
  // The answers to the requests in turn: the first fails, the retry is accepted.
  const answers = inTurn<Response>(
    () => siteRefusal(500, { fields: {}, form: 'boom' }),
    () => HttpResponse.json({ landingWorkspaceId: LANDING }),
  )
  worker.use(
    http.post<PathParams, SiteVerifyEmailInput>(
      getSiteAuthEmailVerificationsCreateUrl(),
      recording(bodies, answers),
    ),
  )
  const { screen, router } = await renderWithRouter(<VerifyEmailPage />, MOUNT)

  await screen.getByRole('button', { name: 'Try again' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(LANDING_PATH)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
  expect(bodies).toEqual([{ token: 'tok-v' }, { token: 'tok-v' }])
})

test('keeps the password and shows blank and refused password errors under it', async () => {
  worker.use(
    http.post<PathParams, SiteVerifyEmailInput>(
      getSiteAuthEmailVerificationsCreateUrl(),
      inTurn<Response>(
        () => siteRefusal(428, { fields: {}, form: 'set a password' }),
        () => siteRefusal(400, { fields: { password: 'Password refused' } }),
      ),
    ),
  )
  const { screen } = await renderWithRouter(<VerifyEmailPage />, MOUNT)
  const password = screen.getByLabelText(/^Password/)
  await screen.getByRole('button', { name: 'Set password' }).click()
  await expect.element(password).toHaveAccessibleDescription('This field is required')
  await fillAndSubmit(screen, 's3cret-pass')
  await expect.element(password).toHaveAccessibleDescription('Password refused')
  await expect.element(password).toHaveValue('s3cret-pass')
  await expect.element(screen.getByLabelText(/^Confirm/)).toHaveValue('s3cret-pass')
})

// What the page sends once the password is typed and the required box is ticked or not.
function answered(accepted: boolean) {
  return {
    token: 'tok-v',
    password: 's3cret-pass',
    signupItems: [{ key: SIGNUP_TERMS.key, version: SIGNUP_TERMS.version, accepted }],
  }
}

test('asks the Sign-up items with the password and shows a refused one under its box', async () => {
  const bodies: unknown[] = []
  const answers = inTurn<Response>(
    () => siteRefusal(428, { fields: {}, form: 'set a password' }),
    () =>
      siteRefusal(400, {
        fields: { 'signupItems[0].accepted': 'tick this box to sign up' },
      }),
    () => HttpResponse.json({ landingWorkspaceId: LANDING }),
  )
  worker.use(
    getSiteSignUpItemsListMockHandler({ items: [SIGNUP_TERMS] }),
    http.post<PathParams, SiteVerifyEmailInput>(
      getSiteAuthEmailVerificationsCreateUrl(),
      recording(bodies, answers),
    ),
  )
  const { screen, router } = await renderWithRouter(<VerifyEmailPage />, MOUNT)

  await fillAndSubmit(screen, 's3cret-pass')
  const terms = screen.getByRole('checkbox', { name: SIGNUP_TERMS_NAME })
  await expect.element(terms).toHaveAccessibleDescription(/tick this box to sign up/)
  await expectAccessible()
  await terms.click()
  await screen.getByRole('button', { name: 'Set password' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(LANDING_PATH)
  expect(bodies).toEqual([{ token: 'tok-v' }, answered(false), answered(true)])
})
