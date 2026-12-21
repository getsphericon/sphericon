import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuthPendingSignUpGet,
  handleSiteAuthPendingSignUpDecline,
  handleSiteAuthPendingSignUpAccept,
  handleSiteLegalDocumentsSignUpItemsList,
} from '../../generated/site/msw.gen.ts'
import { SignupItemKind } from '../../generated/site/types.gen.ts'
import { Route as signUpRoute } from '../../routes/sign-up.tsx'
import { Route as signinPendingRoute } from '../../routes/sign-up/pending.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { SigninPendingPage } from './signin-pending.tsx'

const mount = routeMount(signinPendingRoute)
const MOUNT = withSearch(mount, { token: 'tok-p', redirect: '/w/next' })

// The Sign-up items of an Instance that has them (ADR 0062): one of each kind.
const SIGNUP_ITEMS = [
  {
    key: 'terms',
    title: 'Terms of service',
    kind: SignupItemKind.REQUIRED_ACCEPTANCE,
    version: '2026-02',
  },
  { key: 'news', title: 'News from us', kind: SignupItemKind.OPTIONAL_CONSENT, version: '2026-01' },
  {
    key: 'data-notice',
    title: 'How we use your data',
    kind: SignupItemKind.NOTICE,
    version: '2026-01',
  },
]

function pendingSignup() {
  worker.use(
    handleSiteAuthPendingSignUpGet({
      body: { provider: 'Google', email: 'nina@gmail.com', name: 'Nina' },
    }),
    handleSiteLegalDocumentsSignUpItemsList({ body: { items: SIGNUP_ITEMS } }),
  )
}

test('shows who signs up, asks the items unticked and completes the sign-up with the answers', async () => {
  pendingSignup()
  const bodies: unknown[] = []
  worker.use(
    handleSiteAuthPendingSignUpAccept(async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen, router } = await renderWithRouter(<SigninPendingPage />, MOUNT)

  await expect.element(screen.getByText(/nina@gmail\.com with Google/)).toBeInTheDocument()
  await expectAccessible()
  const terms = screen.getByRole('checkbox', { name: 'Terms of service' })
  await expect.element(terms).not.toBeChecked()
  await expect.element(screen.getByRole('checkbox', { name: 'News from us' })).not.toBeChecked()
  await expect
    .element(screen.getByRole('link', { name: 'How we use your data' }))
    .toHaveAttribute('href', '/legal/data-notice')
  await terms.click()
  await screen.getByRole('button', { name: 'Create account' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/w/next')
  router.history.back()
  await expect.poll(() => router.history.location.href).toBe(MOUNT.initialPath)
  expect(bodies).toEqual([
    {
      token: 'tok-p',
      signupItems: [
        { key: 'terms', version: '2026-02', accepted: true },
        { key: 'news', version: '2026-01', accepted: false },
        { key: 'data-notice', version: '2026-01' },
      ],
    },
  ])
})

test('the Sign-up items are read while the pending sign-up is', async () => {
  const reads: string[] = []
  const held = Promise.withResolvers<undefined>()
  worker.use(
    handleSiteAuthPendingSignUpGet(async () => {
      reads.push('pending')
      await held.promise
      return HttpResponse.json({ provider: 'Google', email: 'nina@gmail.com', name: 'Nina' })
    }),
    handleSiteLegalDocumentsSignUpItemsList(() => {
      reads.push('items')
      return HttpResponse.json({ items: SIGNUP_ITEMS })
    }),
  )
  const { screen } = await renderWithRouter(<SigninPendingPage />, MOUNT)

  await expect.poll(() => reads).toEqual(expect.arrayContaining(['pending', 'items']))
  held.resolve(undefined)
  await expect.element(screen.getByText(/nina@gmail\.com with Google/)).toBeInTheDocument()
})

test('shows the refusal of a required acceptance under its box, and clears it once ticked', async () => {
  pendingSignup()
  worker.use(
    handleSiteAuthPendingSignUpAccept(() =>
      problem(400, {
        detail: 'accept the Terms of service to sign up',
        errors: { 'signupItems[0].accepted': ['accept the Terms of service to sign up'] },
      }),
    ),
  )
  const { screen, router } = await renderWithRouter(<SigninPendingPage />, MOUNT)

  await screen.getByRole('button', { name: 'Create account' }).click()

  const terms = screen.getByRole('checkbox', { name: 'Terms of service' })
  await expect.element(terms).toHaveAccessibleDescription(/accept the Terms of service to sign up/)
  await expect.element(screen.getByText('Sign-up failed')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(mount.initialPath)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)

  await terms.click()
  await expect.element(terms).not.toHaveAccessibleDescription(/accept the Terms of service/)
})

test('declining sends the reference and goes back to sign up', async () => {
  pendingSignup()
  const bodies: unknown[] = []
  worker.use(
    handleSiteAuthPendingSignUpDecline(async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 204 })
    }),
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
    handleSiteAuthPendingSignUpGet(() =>
      problem(400, { code: 'invalid_reference', detail: 'this sign-up has expired' }),
    ),
    handleSiteLegalDocumentsSignUpItemsList({ body: { items: SIGNUP_ITEMS } }),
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
    handleSiteAuthPendingSignUpAccept(() =>
      problem(400, { code: 'invalid_reference', detail: 'this sign-up has expired' }),
    ),
  )
  const { screen } = await renderWithRouter(<SigninPendingPage />, MOUNT)

  await screen.getByRole('checkbox', { name: 'Terms of service' }).click()
  await screen.getByRole('button', { name: 'Create account' }).click()

  await expect.element(screen.getByText('This sign-up has expired')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Create account' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText(/nina@gmail\.com with Google/)).not.toBeInTheDocument()
})
