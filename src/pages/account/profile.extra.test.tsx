import { http, HttpResponse } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'

import type { SiteUpdateMeInput, SiteEmailChangeInput } from '../../generated/site-orval/models.ts'
import { getSiteSecondFactorGetStatusMockHandler } from '../../generated/site-orval/site-second-factor/site-second-factor.msw.ts'
import {
  getSiteUserGetMeUrl,
  getSiteUserUpdateMeUrl,
  getSiteUserEmailChangesCreateUrl,
  getSiteUserSessionsDeleteUrl,
} from '../../generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspaceDeletionsListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { secondFactorStatus, siteUser } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { ProfilePage } from './profile.tsx'

const user = siteUser({ emailVerified: false })

const noContent = () => new Response(null, { status: 204 })

const json = () => HttpResponse.json(user)

type Op = 'update' | 'emailChange' | 'signOutEverywhere'
interface Call {
  op: Op
  body: unknown
}

// Serves the profile endpoints and records every mutating call.
function serveProfile(calls: Call[]) {
  const serve = (op: Op, answer: () => Response) => async (req: Request) => {
    const text = await req.clone().text()
    calls.push({ op, body: text ? JSON.parse(text) : null })
    return answer()
  }
  worker.use(
    http.get(getSiteUserGetMeUrl(), json),
    getSiteSecondFactorGetStatusMockHandler(secondFactorStatus()),
    getSiteWorkspaceDeletionsListMockHandler([]),
    http.put<PathParams, SiteUpdateMeInput>(getSiteUserUpdateMeUrl(), async ({ request }) =>
      serve('update', json)(request),
    ),
    http.post<PathParams, SiteEmailChangeInput>(
      getSiteUserEmailChangesCreateUrl(),
      async ({ request }) =>
        serve('emailChange', () => new Response(null, { status: 202 }))(request),
    ),
    http.delete(getSiteUserSessionsDeleteUrl(), async ({ request }) =>
      serve('signOutEverywhere', noContent)(request),
    ),
  )
}

test('changing the password sends the current and new password', async () => {
  const calls: Call[] = []
  serveProfile(calls)
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Change password' }).click()
  await screen.getByLabelText(/^Current password/).fill('old-pass')
  await screen.getByLabelText(/^New password/).fill('new-pass-123')
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Change password' }).click()

  await expect.element(screen.getByText('Password changed')).toBeInTheDocument()
  expect(calls.find((c) => c.op === 'update')?.body).toEqual({
    currentPassword: 'old-pass',
    newPassword: 'new-pass-123',
  })
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('requests an email change and closes the modal', async () => {
  const calls: Call[] = []
  serveProfile(calls)
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Change email' }).click()
  await screen.getByLabelText(/^New email/).fill(' next@getsphericon.com ')
  await screen.getByLabelText(/^Current password/).fill('pw-123456')
  await screen.getByRole('button', { name: 'Send confirmation link' }).click()

  await expect
    .element(screen.getByText('Check your new inbox for a confirmation link'))
    .toBeInTheDocument()
  expect(calls.find((c) => c.op === 'emailChange')?.body).toEqual({
    newEmail: 'next@getsphericon.com',
    currentPassword: 'pw-123456',
  })
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('signing out everywhere asks first, then ends the sessions and goes to login', async () => {
  const calls: Call[] = []
  serveProfile(calls)
  const { screen, router } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Sign out everywhere' }).click()
  expect(calls).toEqual([])
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Sign out everywhere' }).click()

  await expect.poll(() => calls.map((c) => c.op)).toEqual(['signOutEverywhere'])
  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
})
