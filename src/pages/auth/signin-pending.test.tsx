import { delay, http } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteSigninPendingSubmitInput,
  SiteSigninPendingDeclineInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAuthPendingSignUpGetMockHandler } from '../../generated/site-orval/site-auth/site-auth.msw.ts'
import {
  getSiteAuthPendingSignUpAcceptUrl,
  getSiteAuthPendingSignUpDeclineUrl,
} from '../../generated/site-orval/site-auth/site-auth.ts'
import { getSiteSignUpItemsListMockHandler } from '../../generated/site-orval/site-sign-up-items/site-sign-up-items.msw.ts'
import { getSiteSignUpItemsListUrl } from '../../generated/site-orval/site-sign-up-items/site-sign-up-items.ts'
import { Route as signUpRoute } from '../../routes/sign-up.tsx'
import { Route as signinPendingRoute } from '../../routes/sign-up/pending.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { SIGNUP_ITEMS, SIGNUP_TERMS_NAME } from '../../test/signupItems.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SigninPendingPage } from './signin-pending.tsx'

const mount = routeMount(signinPendingRoute)
const MOUNT = withSearch(mount, { token: 'tok-p', redirect: '/w/next' })

function pendingSignup() {
  worker.use(
    getSiteAuthPendingSignUpGetMockHandler({
      provider: 'Google',
      email: 'nina@gmail.com',
      name: 'Nina',
    }),
    getSiteSignUpItemsListMockHandler({ items: SIGNUP_ITEMS }),
  )
}

test('shows who signs up, asks the items unticked and completes the sign-up with the answers', async () => {
  pendingSignup()
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSigninPendingSubmitInput>(
      getSiteAuthPendingSignUpAcceptUrl(),
      recording(bodies),
    ),
  )
  const { screen, router } = await renderWithRouter(<SigninPendingPage />, MOUNT)

  await expect.element(screen.getByText(/nina@gmail\.com with Google/)).toBeInTheDocument()
  await expectAccessible()
  const terms = screen.getByRole('checkbox', { name: SIGNUP_TERMS_NAME })
  await expect.element(terms).not.toBeChecked()
  await expect
    .element(screen.getByRole('checkbox', { name: 'I want to read News from us' }))
    .not.toBeChecked()
  await terms.click()
  await screen.getByRole('button', { name: 'Create account' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/w/next')
  router.history.back()
  await expect.poll(() => router.history.location.href).toBe(MOUNT.initialPath)
  expect(bodies).toEqual([
    {
      token: 'tok-p',
      signupItems: [
        { key: 'terms', version: 2, accepted: true },
        { key: 'news', version: 1, accepted: false },
        { key: 'data-notice', version: 1 },
      ],
    },
  ])
})

test('declining sends the reference and goes back to sign up', async () => {
  pendingSignup()
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSigninPendingDeclineInput>(
      getSiteAuthPendingSignUpDeclineUrl(),
      recording(bodies),
    ),
  )
  const { screen, router } = await renderWithRouter(<SigninPendingPage />, MOUNT)

  await screen.getByRole('button', { name: 'Cancel' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(signUpRoute.to)
  router.history.back()
  await expect.poll(() => router.history.location.href).toBe(MOUNT.initialPath)
  expect(bodies).toEqual([{ token: 'tok-p' }])
})

test('an expired sign-up says so and offers to start again', async () => {
  worker.use(
    http.get('/ui/pending-sign-up', () =>
      siteRefusal(400, { fields: {}, form: 'this sign-up has expired', code: 'invalid_reference' }),
    ),
    // Its answer does not wait for the items.
    http.get(getSiteSignUpItemsListUrl(), async () => delay('infinite')),
  )
  const { screen } = await renderWithRouter(<SigninPendingPage />, MOUNT)

  await expect.element(screen.getByText('This sign-up has expired')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Sign up again' }))
    .toHaveAttribute('href', signUpRoute.to)
  await expect
    .element(screen.getByRole('button', { name: 'Create account' }))
    .not.toBeInTheDocument()
})

test('a sign-up that expired before the answers came says so in place of the page', async () => {
  pendingSignup()
  worker.use(
    http.post<PathParams, SiteSigninPendingSubmitInput>(getSiteAuthPendingSignUpAcceptUrl(), () =>
      siteRefusal(400, { fields: {}, form: 'this sign-up has expired', code: 'invalid_reference' }),
    ),
  )
  const { screen } = await renderWithRouter(<SigninPendingPage />, MOUNT)

  await screen.getByRole('checkbox', { name: SIGNUP_TERMS_NAME }).click()
  await screen.getByRole('button', { name: 'Create account' }).click()

  await expect.element(screen.getByText('This sign-up has expired')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Create account' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText(/nina@gmail\.com with Google/)).not.toBeInTheDocument()
})

test('a sign-up that could not be read says so, and a retry shows it', async () => {
  pendingSignup()
  worker.use(
    http.get('/ui/pending-sign-up', () => siteRefusal(500, { fields: {} }), { once: true }),
  )
  const { screen } = await renderWithRouter(<SigninPendingPage />, MOUNT)

  await expect.element(screen.getByText('Could not load your sign-up')).toBeVisible()
  await screen.getByRole('button', { name: 'Try again' }).click()

  await expect.element(screen.getByText(/nina@gmail\.com with Google/)).toBeVisible()
})

test('a sign-up found expired by a later read says so in place of the page', async () => {
  pendingSignup()
  const { screen } = await renderWithRouter(<SigninPendingPage />, MOUNT)
  const decline = screen.getByRole('button', { name: 'Cancel' })
  await expect.element(decline).toBeVisible()
  // A refused write reads again what is shown.
  worker.use(
    http.post(getSiteAuthPendingSignUpDeclineUrl(), () => siteRefusal(500, { fields: {} })),
    http.get('/ui/pending-sign-up', () =>
      siteRefusal(400, { fields: {}, form: 'this sign-up has expired', code: 'invalid_reference' }),
    ),
  )

  await decline.click()

  await expect.element(screen.getByText('This sign-up has expired')).toBeVisible()
})
