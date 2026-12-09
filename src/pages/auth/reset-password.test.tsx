import { expect, test } from 'vitest'

import { handleSiteAuthResetPassword } from '../../generated/site/msw.gen.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { Route as resetPasswordRoute } from '../../routes/reset-password.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ResetPasswordPage } from './reset-password.tsx'

const mount = routeMount(resetPasswordRoute)
const MOUNT = withSearch(mount, { token: 'tok-9' })

async function fill(screen: Screen, password: string, confirm: string) {
  await screen.getByLabelText(/^New password/).fill(password)
  await screen.getByLabelText(/^Confirm new password/).fill(confirm)
  await screen.getByRole('button', { name: 'Set password' }).click()
}

test('sends the token and new password, then navigates to login', async () => {
  const bodies: unknown[] = []
  worker.use(handleSiteAuthResetPassword(recording(bodies, {})))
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
  worker.use(handleSiteAuthResetPassword(recording(bodies, {})))
  const { screen, router } = await renderWithRouter(<ResetPasswordPage />, MOUNT)

  await fill(screen, 'one', 'two')

  await expect.element(screen.getByText('Passwords do not match')).toBeInTheDocument()
  expect(bodies).toEqual([])
  expect(router.state.location.pathname).toBe(mount.initialPath)
})

test('shows the API error and clears both fields on failure', async () => {
  worker.use(handleSiteAuthResetPassword(() => problem(400, { detail: 'Token expired' })))
  const { screen, router } = await renderWithRouter(<ResetPasswordPage />, MOUNT)

  await fill(screen, 'new-secret', 'new-secret')

  await expect.element(screen.getByText('Token expired')).toBeInTheDocument()
  await expect.element(screen.getByLabelText(/^New password/)).toHaveValue('')
  await expect.element(screen.getByLabelText(/^Confirm new password/)).toHaveValue('')
  expect(router.state.location.pathname).toBe(mount.initialPath)
})

// The server checks the new password before the link: its refusal shows under the field, and what
// was typed stays.
test("the server's refusal of the new password shows under it", async () => {
  worker.use(
    handleSiteAuthResetPassword(() =>
      problem(422, { errors: { password: ['Use at least 8 characters.'] } }),
    ),
  )
  const { screen } = await renderWithRouter(<ResetPasswordPage />, MOUNT)

  await fill(screen, '1', '1')

  await expect
    .element(screen.getByLabelText(/^New password/))
    .toHaveAccessibleDescription('Use at least 8 characters.')
  await expect.element(screen.getByLabelText(/^New password/)).toHaveValue('1')
  await expect.element(screen.getByLabelText(/^Confirm new password/)).toHaveValue('1')
})
