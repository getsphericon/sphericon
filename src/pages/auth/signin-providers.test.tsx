import { http } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type { SiteLoginSecondFactorInput } from '../../generated/site-orval/models.ts'
import {
  getSiteAuthSessionSecondFactorCreateMockHandler,
  getSiteAuthSignInProvidersListMockHandler,
} from '../../generated/site-orval/site-auth/site-auth.msw.ts'
import { getSiteAuthSessionSecondFactorCreateUrl } from '../../generated/site-orval/site-auth/site-auth.ts'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as secondFactorRoute } from '../../routes/sign-in_/second-factor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { LoginPage } from './login.tsx'
import { SecondFactorPage } from './second-factor.tsx'
import { SignUpPage } from './sign-up.tsx'

const LOGIN = routeMount(loginRoute)

const GOOGLE = { items: [{ name: 'google', displayName: 'Google' }], signUpOpen: true }

test('every enabled provider gets its own button, in the order the server lists them', async () => {
  worker.use(
    getSiteAuthSignInProvidersListMockHandler({
      items: [
        { name: 'google', displayName: 'Google' },
        { name: 'github', displayName: 'GitHub' },
      ],
      signUpOpen: true,
    }),
  )
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)

  await expect
    .element(screen.getByRole('link', { name: 'Continue with GitHub' }))
    .toHaveAttribute('href', '/site/sign-in-providers/github/authorization')
  await expectAccessible()
  await expect.element(screen.getByRole('link', { name: 'Continue with Google' })).toBeVisible()
})

test('the login page hands its return address to the provider flow', async () => {
  worker.use(getSiteAuthSignInProvidersListMockHandler(GOOGLE))
  const { screen } = await renderWithRouter(
    <LoginPage />,
    withSearch(LOGIN, { redirect: '/w/abc' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Continue with Google' }))
    .toHaveAttribute('href', '/site/sign-in-providers/google/authorization?return_to=%2Fw%2Fabc')
})

test('the sign-up page offers the same buttons', async () => {
  worker.use(getSiteAuthSignInProvidersListMockHandler(GOOGLE))
  const { screen } = await renderWithRouter(<SignUpPage />)

  await expect.element(screen.getByRole('link', { name: 'Continue with Google' })).toBeVisible()
})

test('with no provider enabled the login page has no provider button', async () => {
  const { screen } = await renderWithRouter(<LoginPage />, LOGIN)

  await expect.element(screen.getByRole('button', { name: 'Sign in' })).toBeVisible()
  await expect.element(screen.getByText('Continue with')).not.toBeInTheDocument()
})

test('a provider sign-in that needs a second factor opens the code step', async () => {
  const secondStepBodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteLoginSecondFactorInput>(
      getSiteAuthSessionSecondFactorCreateUrl(),
      recording(secondStepBodies, { outcome: 'session' }),
    ),
  )
  const { screen, router } = await renderWithRouter(
    <SecondFactorPage />,
    withSearch(routeMount(secondFactorRoute), { challenge: 'signed-challenge' }),
  )

  await screen.getByLabelText(/^Authentication code/).fill('123456')
  await screen.getByRole('button', { name: 'Verify' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/')
  expect(router.state.location.search).toEqual({})
  expect(secondStepBodies).toEqual([{ challenge: 'signed-challenge', code: '123456' }])
})

test('the code step goes on to the page a provider sign-in began from', async () => {
  worker.use(getSiteAuthSessionSecondFactorCreateMockHandler({ outcome: 'session' }))
  const { screen, router } = await renderWithRouter(
    <SecondFactorPage />,
    withSearch(routeMount(secondFactorRoute), {
      challenge: 'signed-challenge',
      redirect: '/invitations/signed-token',
    }),
  )

  await screen.getByLabelText(/^Authentication code/).fill('123456')
  await screen.getByRole('button', { name: 'Verify' }).click()

  await expect.poll(() => router.history.location.pathname).toBe('/invitations/signed-token')
})

test('a refused provider sign-in is explained on the login page', async () => {
  const { screen } = await renderWithRouter(
    <LoginPage />,
    withSearch(LOGIN, { error: 'email_not_trusted' }),
  )

  await expect
    .element(screen.getByText(/does not vouch for that email address/))
    .toBeInTheDocument()
})
