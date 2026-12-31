import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteLinkedIdentities,
  SiteIdentityLinkInput,
  SiteIdentityUnlinkInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAuthSignInProvidersListMockHandler } from '../../generated/site-orval/site-auth/site-auth.msw.ts'
import { getSiteIdentitiesListMockHandler } from '../../generated/site-orval/site-linked-identities/site-linked-identities.msw.ts'
import {
  getSiteIdentitiesLinksCreateUrl,
  getSiteIdentitiesUnlinkUrl,
} from '../../generated/site-orval/site-linked-identities/site-linked-identities.ts'
import { getSiteSecondFactorGetStatusMockHandler } from '../../generated/site-orval/site-second-factor/site-second-factor.msw.ts'
import { Route as securityRoute } from '../../routes/account/security.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { secondFactorStatus, testId } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { SecurityPage } from './security.tsx'

const SECURITY = routeMount(securityRoute)

const GOOGLE = { items: [{ name: 'google', displayName: 'Google' }], signUpOpen: true }
// The proof a User with a password gives for a link.
const WITH_PASSWORD = { passwordSet: true, identityProofFresh: false }

const LINKED: SiteLinkedIdentities = {
  items: [
    { id: testId(7), provider: 'google', displayName: 'Google', createdAt: '2026-01-01T00:00:00Z' },
  ],
  ...WITH_PASSWORD,
}

const NONE_LINKED: SiteLinkedIdentities = { items: [], ...WITH_PASSWORD }

function serve(identities: SiteLinkedIdentities) {
  worker.use(
    getSiteSecondFactorGetStatusMockHandler(secondFactorStatus()),
    getSiteAuthSignInProvidersListMockHandler(GOOGLE),
    getSiteIdentitiesListMockHandler(identities),
  )
}

test('connecting a provider asks for the password and starts the link with it', async () => {
  serve(NONE_LINKED)
  const sent: unknown[] = []
  worker.use(
    http.post<PathParams, SiteIdentityLinkInput>(
      getSiteIdentitiesLinksCreateUrl(),
      // Stay on the page: the test only inspects the link that was started.
      recording(sent, { redirectUrl: '#done' }),
    ),
  )
  const { screen } = await renderWithRouter(<SecurityPage />, SECURITY)

  await screen.getByRole('button', { name: 'Connect' }).click()
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect
    .poll(() => sent)
    .toEqual([{ provider: 'google', currentPassword: 'secret-password' }])
})

test('an identity of a provider the Instance no longer offers can still be disconnected', async () => {
  serve({
    items: [
      {
        id: testId(8),
        provider: 'github',
        displayName: 'github',
        createdAt: '2026-01-01T00:00:00Z',
      },
    ],
    ...WITH_PASSWORD,
  })
  const { screen } = await renderWithRouter(<SecurityPage />, SECURITY)

  await expect.element(screen.getByText('github')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Disconnect' })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Connect' })).toBeVisible()
})

test('unlinking a provider asks for the password, then unlinks that identity with it', async () => {
  serve(LINKED)
  const called: unknown[] = []
  worker.use(
    http.delete<{ identityId: string }, SiteIdentityUnlinkInput>(
      getSiteIdentitiesUnlinkUrl(':identityId'),
      async ({ params, request }) => {
        called.push({ id: params['identityId'], body: await request.json() })
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<SecurityPage />, SECURITY)

  await screen.getByRole('button', { name: 'Disconnect' }).click()
  await screen.getByLabelText(/^Current password/).fill('secret-password')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Disconnect' }).click()

  await expect
    .poll(() => called)
    .toEqual([{ id: testId(7), body: { currentPassword: 'secret-password' } }])
})
