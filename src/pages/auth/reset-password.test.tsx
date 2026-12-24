import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type { SiteResetPasswordInput } from '../../generated/site-orval/models.ts'
import { getSiteAuthPasswordUpdateUrl } from '../../generated/site-orval/site-auth/site-auth.ts'
import { getSiteLegalDocumentsSignUpItemsListMockHandler } from '../../generated/site-orval/site-legal-documents/site-legal-documents.msw.ts'
import { Route as resetPasswordRoute } from '../../routes/reset-password.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { inTurn } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ResetPasswordPage } from './reset-password.tsx'

const mount = routeMount(resetPasswordRoute)
const MOUNT = withSearch(mount, { token: 'tok-9' })
const TERMS = {
  key: 'terms',
  title: 'Terms of service',
  kind: 'required_acceptance',
  version: '2026-01',
} as const

async function fill(screen: Screen, password: string, confirm: string) {
  await screen.getByLabelText(/^New password/).fill(password)
  await screen.getByLabelText(/^Confirm new password/).fill(confirm)
  await screen.getByRole('button', { name: 'Set password' }).click()
}

test('sends the token and new password, then navigates to login', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.put<PathParams, SiteResetPasswordInput>(
      getSiteAuthPasswordUpdateUrl(),
      recording(bodies, {}),
    ),
  )
  const { screen, router } = await renderWithRouter(<ResetPasswordPage />, MOUNT)

  await fill(screen, 'new-secret', 'new-secret')

  await expect
    .element(screen.getByText('Your password has been reset. Please sign in.'))
    .toBeInTheDocument()
  await expectAccessible()
  expect(bodies).toEqual([{ token: 'tok-9', password: 'new-secret' }])
  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
})

test('rejects mismatching passwords without calling the API', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.put<PathParams, SiteResetPasswordInput>(
      getSiteAuthPasswordUpdateUrl(),
      recording(bodies, {}),
    ),
  )
  const { screen, router } = await renderWithRouter(<ResetPasswordPage />, MOUNT)

  await fill(screen, 'one', 'two')

  await expect.element(screen.getByText('Passwords do not match')).toBeInTheDocument()
  expect(bodies).toEqual([])
  expect(router.state.location.pathname).toBe(mount.initialPath)
})

test('shows the API error and clears both fields on failure', async () => {
  worker.use(
    http.put<PathParams, SiteResetPasswordInput>(getSiteAuthPasswordUpdateUrl(), () =>
      siteRefusal(400, { fields: {}, form: 'Token expired', code: 'invalid_reference' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<ResetPasswordPage />, MOUNT)

  await fill(screen, 'new-secret', 'new-secret')

  await expect.element(screen.getByText('Token expired')).toBeInTheDocument()
  await expect.element(screen.getByLabelText(/^New password/)).toHaveValue('')
  await expect.element(screen.getByLabelText(/^Confirm new password/)).toHaveValue('')
  expect(router.state.location.pathname).toBe(mount.initialPath)
})

test('keeps the password and shows blank and refused password errors under it', async () => {
  worker.use(
    http.put<PathParams, SiteResetPasswordInput>(getSiteAuthPasswordUpdateUrl(), () =>
      siteRefusal(400, { fields: { password: 'Password refused' } }),
    ),
  )
  const { screen } = await renderWithRouter(<ResetPasswordPage />, MOUNT)
  const password = screen.getByLabelText(/^New password/)
  await screen.getByRole('button', { name: 'Set password' }).click()
  await expect.element(password).toHaveAccessibleDescription('This field is required')
  await fill(screen, 's3cret-pass', 's3cret-pass')
  await expect.element(password).toHaveAccessibleDescription('Password refused')
  await expect.element(password).toHaveValue('s3cret-pass')
  await expect.element(screen.getByLabelText(/^Confirm/)).toHaveValue('s3cret-pass')
})

test('asks the Sign-up items when the reset needs them and keeps the typed password', async () => {
  const bodies: unknown[] = []
  const answers = inTurn<Response>(
    () => siteRefusal(428, { fields: {}, form: 'accept the sign-up items' }),
    () => HttpResponse.json({}),
  )
  worker.use(
    getSiteLegalDocumentsSignUpItemsListMockHandler({ items: [TERMS] }),
    http.put<PathParams, SiteResetPasswordInput>(
      getSiteAuthPasswordUpdateUrl(),
      recording(bodies, answers),
    ),
  )
  const { screen, router } = await renderWithRouter(<ResetPasswordPage />, MOUNT)

  await fill(screen, 'new-secret', 'new-secret')
  await screen.getByRole('checkbox', { name: 'Terms of service' }).click()
  await expect.element(screen.getByLabelText(/^New password/)).toHaveValue('new-secret')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Set password' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
  expect(bodies).toEqual([
    { token: 'tok-9', password: 'new-secret' },
    {
      token: 'tok-9',
      password: 'new-secret',
      signupItems: [{ key: TERMS.key, version: TERMS.version, accepted: true }],
    },
  ])
})
