import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { StrictMode } from 'react'
import { expect, test } from 'vitest'

import type { SiteSigninNotMeInput } from '../../generated/site-orval/models.ts'
import { getSiteAuthLinkedIdentityRevocationsCreateUrl } from '../../generated/site-orval/site-auth/site-auth.ts'
import { Route as signinNotMeRoute } from '../../routes/sign-in-not-me.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SigninNotMePage } from './signin-not-me.tsx'

const mount = routeMount(signinNotMeRoute)
const MOUNT = withSearch(mount, { token: 'tok-n' })

test('unlinks the provider once, under StrictMode too, and links to sign in', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSigninNotMeInput>(
      getSiteAuthLinkedIdentityRevocationsCreateUrl(),
      recording(bodies, () => new HttpResponse(null)),
    ),
  )
  const { screen } = await renderWithRouter(
    <StrictMode>
      <SigninNotMePage />
    </StrictMode>,
    MOUNT,
  )

  await expect.element(screen.getByText('Provider unlinked')).toBeInTheDocument()
  await expectAccessible()
  expect(bodies).toEqual([{ token: 'tok-n' }])
  await expect
    .element(screen.getByRole('link', { name: 'Go to sign in' }))
    .toHaveAttribute('href', loginRoute.to)
})

test('shows the failure state when the link is rejected', async () => {
  worker.use(
    http.post<PathParams, SiteSigninNotMeInput>(
      getSiteAuthLinkedIdentityRevocationsCreateUrl(),
      () => siteRefusal(400, { fields: {}, code: 'invalid_reference' }),
    ),
  )
  const { screen } = await renderWithRouter(<SigninNotMePage />, MOUNT)

  await expect.element(screen.getByText('Link not accepted')).toBeInTheDocument()
})
