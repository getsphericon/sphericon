import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteDeletedWorkspaceResource,
  SiteDeletionLinkProofInput,
} from '../../generated/site-orval/models.ts'
import { getSiteSecondFactorGetStatusUrl } from '../../generated/site-orval/site-second-factor/site-second-factor.ts'
import {
  getSiteUserGetMeUrl,
  getSiteUserDeletionLinkProofsCreateUrl,
  getSiteUserDeleteMeUrl,
} from '../../generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspaceDeletionsListUrl } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as deleteRoute } from '../../routes/delete-account.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ConfirmUserDeletionPage } from './confirm-user-deletion.tsx'

const mount = routeMount(deleteRoute)
const linked = withSearch(mount, { token: 'link-token' })

const waiting: SiteDeletedWorkspaceResource = {
  id: '12',
  name: 'Bluth',
  discardedAt: '2026-01-01T00:00:00Z',
  eraseAt: '2026-01-31T00:00:00Z',
  onlyOwner: true,
}

function serve(bodies: unknown[], enabled: boolean, deleted: SiteDeletedWorkspaceResource[] = []) {
  worker.use(
    http.get(getSiteSecondFactorGetStatusUrl(), () =>
      HttpResponse.json({
        enabled,
        pending: false,
        recoveryCodesRemaining: 0,
        passwordSet: false,
        identityProofFresh: false,
      }),
    ),
    http.get(getSiteWorkspaceDeletionsListUrl(), () => HttpResponse.json(deleted)),
    http.get(getSiteUserGetMeUrl(), () =>
      HttpResponse.json({
        id: '1',
        name: 'John',
        email: 'info@getsphericon.com',
        emailVerified: true,
        timezone: null,
        regionalFormat: null,
        signupSurveyDue: false,
        createdAt: '2026-01-01T00:00:00Z',
      }),
    ),
    http.post<PathParams, SiteDeletionLinkProofInput>(
      getSiteUserDeletionLinkProofsCreateUrl(),
      async ({ request }) => {
        bodies.push(await request.clone().json())
        return new Response(null, { status: 204 })
      },
    ),
    http.delete(getSiteUserDeleteMeUrl(), () => new Response(null, { status: 204 })),
  )
}

test('the link token proves, then the deletion finishes with the typed email checked on the page the deletion', async () => {
  const bodies: unknown[] = []
  serve(bodies, false)
  const { screen, router } = await renderWithRouter(<ConfirmUserDeletionPage />, linked)

  await screen.getByLabelText(/^Type your email/).fill('info@getsphericon.com')
  await screen.getByRole('button', { name: 'Delete my user' }).click()

  // The fields the form does not show go blank: the server reads a blank one as not given.
  await expect.poll(() => bodies).toEqual([{ token: 'link-token', code: '' }])
  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
})

test('a user with a second factor also sends a code', async () => {
  const bodies: unknown[] = []
  serve(bodies, true)
  const { screen, router } = await renderWithRouter(<ConfirmUserDeletionPage />, linked)

  await screen.getByLabelText(/^Type your email/).fill('info@getsphericon.com')
  await screen.getByLabelText(/^Second factor code/).fill('123456')
  await screen.getByRole('button', { name: 'Delete my user' }).click()

  await expect.poll(() => bodies).toEqual([{ token: 'link-token', code: '123456' }])
  // The deletion's success refetches the page's reads and leaves for the login screen; the test
  // ends only after, so no read reaches the worker once its handlers are reset.
  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
})

test('only a workspace the user solely owns is named in the no-restore warning', async () => {
  serve([], false, [waiting, { ...waiting, id: '13', name: 'Dunder', onlyOwner: false }])
  const { screen } = await renderWithRouter(<ConfirmUserDeletionPage />, linked)

  await expect.element(screen.getByText(/once you are gone: Bluth$/)).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText(/Dunder/)).not.toBeInTheDocument()
})
