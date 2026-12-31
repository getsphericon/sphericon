import { http } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import { getSiteDeletedWorkspaceResourceMock } from '../../generated/site-orval/factories/index.faker.ts'
import type { SiteDeletionLinkProofInput } from '../../generated/site-orval/models.ts'
import { getSiteSecondFactorGetStatusMockHandler } from '../../generated/site-orval/site-second-factor/site-second-factor.msw.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import {
  getSiteUserDeletionLinkProofsCreateUrl,
  getSiteUserDeleteMeUrl,
} from '../../generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspaceDeletionsListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspaceDeletionsListUrl } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as deleteRoute } from '../../routes/delete-account.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { secondFactorStatus, siteUser } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ConfirmUserDeletionPage } from './confirm-user-deletion.tsx'

const mount = routeMount(deleteRoute)
const linked = withSearch(mount, { token: 'link-token' })

function serve(bodies: unknown[]) {
  worker.use(
    getSiteSecondFactorGetStatusMockHandler(secondFactorStatus({ passwordSet: false })),
    getSiteWorkspaceDeletionsListMockHandler([]),
    getSiteUserGetMeMockHandler(siteUser()),
    http.post<PathParams, SiteDeletionLinkProofInput>(
      getSiteUserDeletionLinkProofsCreateUrl(),
      recording(bodies),
    ),
    http.delete(getSiteUserDeleteMeUrl(), () => new Response(null, { status: 204 })),
  )
}

test('the link token proves, then the deletion finishes with the typed email checked on the page the deletion', async () => {
  const bodies: unknown[] = []
  serve(bodies)
  const { screen, router } = await renderWithRouter(<ConfirmUserDeletionPage />, linked)

  await screen.getByLabelText(/^Type your email/).fill('info@getsphericon.com')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Delete my user' }).click()

  // The fields the form does not show go blank: the server reads a blank one as not given.
  await expect.poll(() => bodies).toEqual([{ token: 'link-token', code: '' }])
  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
})

// The User would lose these Workspaces for good without having been told.
test('nothing can be deleted until the Workspaces that go with the User are read', async () => {
  serve([])
  worker.use(
    http.get(getSiteWorkspaceDeletionsListUrl(), () => siteRefusal(500, { fields: {} }), {
      once: true,
    }),
    getSiteWorkspaceDeletionsListMockHandler([
      getSiteDeletedWorkspaceResourceMock({ name: 'Bluth', onlyOwner: true }),
    ]),
  )
  const { screen } = await renderWithRouter(<ConfirmUserDeletionPage />, linked)

  await expect.element(screen.getByText('Could not load what the deletion needs')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Delete my user' }))
    .not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Try again' }).click()

  await expect
    .element(screen.getByText(/can no longer be restored once you are gone: Bluth/))
    .toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Delete my user' })).toBeVisible()
})
