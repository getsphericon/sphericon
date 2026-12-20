import { StrictMode } from 'react'
import { expect, test } from 'vitest'

import { handleSiteAuthLinkedIdentityRevocationsCreate } from '../../generated/site/msw.gen.ts'
import { Route as signinNotMeRoute } from '../../routes/sign-in-not-me.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { SigninNotMePage } from './signin-not-me.tsx'

const mount = routeMount(signinNotMeRoute)
const MOUNT = withSearch(mount, { token: 'tok-n' })

test('unlinks the provider once, under StrictMode too, and links to sign in', async () => {
  const bodies: unknown[] = []
  worker.use(handleSiteAuthLinkedIdentityRevocationsCreate(recording(bodies, {})))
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
    handleSiteAuthLinkedIdentityRevocationsCreate(() =>
      problem(400, { code: 'invalid_reference' }),
    ),
  )
  const { screen } = await renderWithRouter(<SigninNotMePage />, MOUNT)

  await expect.element(screen.getByText('Link not accepted')).toBeInTheDocument()
})
