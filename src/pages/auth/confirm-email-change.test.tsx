import { http } from 'msw'
import type { PathParams } from 'msw'
import { StrictMode } from 'react'
import { expect, test, vi } from 'vitest'

import type { SiteConfirmEmailChangeInput } from '../../generated/site-orval/models.ts'
import { getSiteAuthEmailChangeConfirmationsCreateUrl } from '../../generated/site-orval/site-auth/site-auth.ts'
import { Route as confirmEmailChangeRoute } from '../../routes/confirm-email-change.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ConfirmEmailChangePage } from './confirm-email-change.tsx'

const mount = routeMount(confirmEmailChangeRoute)
const MOUNT = withSearch(mount, { token: 'tok-c' })

test('confirms the new email once, under StrictMode too, and links to sign in', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteConfirmEmailChangeInput>(
      getSiteAuthEmailChangeConfirmationsCreateUrl(),
      recording(bodies, {}),
    ),
  )
  const { screen } = await renderWithRouter(
    <StrictMode>
      <ConfirmEmailChangePage />
    </StrictMode>,
    MOUNT,
  )

  await expect.element(screen.getByText('Email updated')).toBeInTheDocument()
  await expectAccessible()
  expect(bodies).toEqual([{ token: 'tok-c' }])
  await expect
    .element(screen.getByRole('link', { name: 'Go to sign in' }))
    .toHaveAttribute('href', loginRoute.to)
})

test('shows a loading state while the request is in flight', async () => {
  worker.use(
    http.post<PathParams, SiteConfirmEmailChangeInput>(
      getSiteAuthEmailChangeConfirmationsCreateUrl(),
      async () => new Promise<never>(vi.fn<() => void>()),
    ),
  )
  const { screen } = await renderWithRouter(<ConfirmEmailChangePage />, MOUNT)

  await expect.element(screen.getByText('Confirming your new email…')).toBeInTheDocument()
})

test('shows the failure state when the token is rejected', async () => {
  worker.use(
    http.post<PathParams, SiteConfirmEmailChangeInput>(
      getSiteAuthEmailChangeConfirmationsCreateUrl(),
      () => siteRefusal(400, { fields: {}, code: 'invalid_reference' }),
    ),
  )
  const { screen } = await renderWithRouter(<ConfirmEmailChangePage />, MOUNT)

  await expect.element(screen.getByText('Confirmation failed')).toBeInTheDocument()
  await expect
    .element(screen.getByText('This confirmation link is invalid or has expired'))
    .toBeInTheDocument()
})
