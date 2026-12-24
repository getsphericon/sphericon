import { http } from 'msw'
import type { PathParams } from 'msw'
import { StrictMode } from 'react'
import { expect, test } from 'vitest'

import type { SiteSigninConfirmationInput } from '../../generated/site-orval/models.ts'
import { getSiteAuthSignInConfirmationsCreateUrl } from '../../generated/site-orval/site-auth/site-auth.ts'
import { Route as signinConfirmRoute } from '../../routes/sign-in_/confirm.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SigninConfirmPage } from './signin-confirm.tsx'

const mount = routeMount(signinConfirmRoute)
const MOUNT = withSearch(mount, { token: 'tok-c' })

test('says to open the mailed link in this browser, with no token to send', async () => {
  const { screen } = await renderWithRouter(<SigninConfirmPage />, mount)

  await expect.element(screen.getByText('Check your email')).toBeInTheDocument()
  await expect.element(screen.getByText(/Open it in this browser/)).toBeInTheDocument()
  await expectAccessible()
})

test.each([
  [409, { fields: {}, form: 'Another browser' }, 'Open the link where you began'],
  [400, { fields: {}, code: 'invalid_reference' }, 'Link not accepted'],
] as const)('sends the token once and shows a %s refusal', async (status, refusal, title) => {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSigninConfirmationInput>(
      getSiteAuthSignInConfirmationsCreateUrl(),
      async ({ request }) => {
        bodies.push(await request.json())
        return siteRefusal(status, refusal)
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <StrictMode>
      <SigninConfirmPage />
    </StrictMode>,
    MOUNT,
  )

  await expect.element(screen.getByText(title)).toBeInTheDocument()
  expect(bodies).toEqual([{ token: 'tok-c' }])
})
