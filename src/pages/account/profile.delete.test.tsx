import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteDeletedWorkspaceResource,
  SiteSecondFactorStatus,
  SiteUserResource,
  SitePasswordProofInput,
} from '../../generated/site-orval/models.ts'
import { getSiteSecondFactorGetStatusUrl } from '../../generated/site-orval/site-second-factor/site-second-factor.ts'
import {
  getSiteUserGetMeUrl,
  getSiteUserPasswordProofsCreateUrl,
  getSiteUserDeleteMeUrl,
  getSiteUserDeletionLinksCreateUrl,
} from '../../generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspaceDeletionsListUrl } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ProfilePage } from './profile.tsx'

const user: SiteUserResource = {
  id: testId(1),
  name: 'John',
  email: 'info@getsphericon.com',
  emailVerified: true,
  timezone: null,
  regionalFormat: null,
  signupSurveyDue: false,
  createdAt: '2026-01-01T00:00:00Z',
}

const status = (over: Partial<SiteSecondFactorStatus> = {}): SiteSecondFactorStatus => ({
  enabled: false,
  pending: false,
  recoveryCodesRemaining: 0,
  passwordSet: true,
  identityProofFresh: false,
  ...over,
})

const waiting: SiteDeletedWorkspaceResource = {
  id: '12',
  name: 'Bluth',
  discardedAt: '2026-01-01T00:00:00Z',
  eraseAt: '2026-01-31T00:00:00Z',
  onlyOwner: true,
}

const shared: SiteDeletedWorkspaceResource = {
  ...waiting,
  id: '13',
  name: 'Dunder',
  onlyOwner: false,
}

// Serves the profile page's reads and records every body the password proof receives; the deletion
// that follows takes none.
function serve(
  bodies: unknown[],
  over: Partial<SiteSecondFactorStatus> = {},
  deleted: SiteDeletedWorkspaceResource[] = [],
) {
  worker.use(
    http.get(getSiteUserGetMeUrl(), () => HttpResponse.json(user)),
    http.get(getSiteSecondFactorGetStatusUrl(), () => HttpResponse.json(status(over))),
    http.get(getSiteWorkspaceDeletionsListUrl(), () => HttpResponse.json(deleted)),
    http.post<PathParams, SitePasswordProofInput>(
      getSiteUserPasswordProofsCreateUrl(),
      async ({ request }) => {
        bodies.push(await request.clone().json())
        return new Response(null, { status: 204 })
      },
    ),
  )
  return (response: () => Response) =>
    worker.use(http.delete(getSiteUserDeleteMeUrl(), () => response()))
}

const noContent = () => new Response(null, { status: 204 })

test('deleting the user sends the typed email and password, then lands on the login screen', async () => {
  const bodies: unknown[] = []
  serve(bodies)(noContent)
  const { screen, router } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Delete my user' }).click()
  await screen.getByLabelText(/^Type your email/).fill('info@getsphericon.com')
  await screen.getByLabelText(/^Password to confirm/).fill('secret-pass')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete my user' }).click()

  await expect.poll(() => bodies).toEqual([{ currentPassword: 'secret-pass', code: '' }])
  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
})

test('a user with a second factor also sends a code', async () => {
  const bodies: unknown[] = []
  serve(bodies, { enabled: true })(noContent)
  const { screen, router } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Delete my user' }).click()
  await screen.getByLabelText(/^Type your email/).fill('info@getsphericon.com')
  await screen.getByLabelText(/^Password to confirm/).fill('secret-pass')
  await screen.getByLabelText(/^Second factor code/).fill('123456')
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete my user' }).click()

  await expect.poll(() => bodies).toEqual([{ currentPassword: 'secret-pass', code: '123456' }])
  // The deletion's success refetches the page's reads and leaves for the login screen; the test
  // ends only after, so no read reaches the worker once its handlers are reset.
  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
})

test('a workspace waiting for erasure is named with the no-restore warning', async () => {
  serve([], {}, [waiting])(noContent)
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Delete my user' }).click()
  await expect
    .element(screen.getByText(/can no longer be restored once you are gone: Bluth/))
    .toBeInTheDocument()
  await expectAccessible()
})

test('a waiting workspace with another owner is not named in the warning', async () => {
  serve([], {}, [waiting, shared])(noContent)
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Delete my user' }).click()
  await expect.element(screen.getByText(/once you are gone: Bluth$/)).toBeInTheDocument()
  await expect.element(screen.getByText(/Dunder/)).not.toBeInTheDocument()
})

test('a user with no password sees the no-restore warning before asking for the link', async () => {
  serve([], { passwordSet: false }, [waiting])(noContent)
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Delete my user' }).click()
  await expect
    .element(screen.getByText(/can no longer be restored once you are gone: Bluth/))
    .toBeInTheDocument()
})

test('a refusal for a sole owned workspace names the workspaces and stays put', async () => {
  serve([])(() =>
    siteRefusal(400, {
      fields: {},
      form: 'only owner',
      workspaces: [{ id: '10', name: 'Pied Piper' }],
    }),
  )
  const { screen, router } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Delete my user' }).click()
  await screen.getByLabelText(/^Type your email/).fill('info@getsphericon.com')
  await screen.getByLabelText(/^Password to confirm/).fill('secret-pass')
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete my user' }).click()

  await expect.element(screen.getByText(/only owner of: Pied Piper/)).toBeInTheDocument()
  expect(router.state.location.pathname).toBe('/workspaces/101')
})

test('a user with no password asks for the mailed link once the typed email is theirs', async () => {
  const asked: string[] = []
  serve([], { passwordSet: false })(noContent)
  worker.use(
    http.post(getSiteUserDeletionLinksCreateUrl(), ({ request }) => {
      asked.push(request.method)
      return new Response(null, { status: 202 })
    }),
  )
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Delete my user' }).click()
  await expect.element(screen.getByLabelText(/^Password to confirm/)).not.toBeInTheDocument()
  await screen.getByLabelText(/^Type your email/).fill('info@getsphericon.com')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Email me a link' }).click()

  await expect.poll(() => asked).toEqual(['POST'])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test("an email that is not the user's own stops the deletion before any request", async () => {
  const bodies: unknown[] = []
  serve(bodies)(noContent)
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Delete my user' }).click()
  await screen.getByLabelText(/^Type your email/).fill('someone@example.com')
  await screen.getByLabelText(/^Password to confirm/).fill('secret-pass')
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete my user' }).click()

  await expect
    .element(screen.getByText('Type your own email address to confirm'))
    .toBeInTheDocument()
  expect(bodies).toEqual([])
})
