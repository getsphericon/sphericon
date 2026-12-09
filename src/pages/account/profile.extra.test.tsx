import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteSecondFactorGetStatus,
  handleSiteUserEmailChange,
  handleSiteUserGetMe,
  handleSiteUserSignOutEverywhere,
  handleSiteUserUpdateMe,
  handleSiteWorkspacesListDeleted,
} from '../../generated/site/msw.gen.ts'
import type { SiteUserResource } from '../../generated/site/types.gen.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'
import { ProfilePage } from './profile.tsx'

const user: SiteUserResource = {
  id: testId(1),
  name: 'John',
  email: 'info@getsphericon.com',
  emailVerified: false,
  timezone: null,
  regionalFormat: null,
  signupSurveyDue: false,
  createdAt: '2026-01-01T00:00:00Z',
}

const noContent = () => new Response(null, { status: 204 })

type Op = 'get' | 'update' | 'emailChange' | 'signOutEverywhere'
interface Call {
  op: Op
  body: unknown
}
type Handler = (req: Request) => Response | Promise<Response>

// Serves the profile endpoints and records every mutating call.
function serveProfile(
  calls: Call[],
  overrides: Partial<Record<Op, Handler>> = {},
  me: SiteUserResource = user,
) {
  const serve =
    (op: Op, fallback: Handler): Handler =>
    async (req) => {
      if (req.method !== 'GET') {
        const text = await req.clone().text()
        calls.push({ op, body: text ? JSON.parse(text) : null })
      }
      return (overrides[op] ?? fallback)(req)
    }
  const json = () => HttpResponse.json(me)
  worker.use(
    handleSiteUserGetMe(async ({ request }) => serve('get', json)(request)),
    handleSiteSecondFactorGetStatus({
      body: {
        enabled: false,
        pending: false,
        recoveryCodesRemaining: 0,
        passwordSet: true,
        identityProofFresh: false,
      },
    }),
    handleSiteWorkspacesListDeleted({ body: [] }),
    handleSiteUserUpdateMe(async ({ request }) => serve('update', json)(request)),
    handleSiteUserEmailChange(async ({ request }) => serve('emailChange', noContent)(request)),
    handleSiteUserSignOutEverywhere(async ({ request }) =>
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

// The update reads a blank new password as no change: sent, it would answer as a change made.
test('a blank new password shows as required and changes nothing', async () => {
  const calls: Call[] = []
  serveProfile(calls)
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Change password' }).click()
  await screen.getByLabelText(/^Current password/).fill('old-pass')
  await screen.getByRole('dialog').getByRole('button', { name: 'Change password' }).click()

  await expect
    .element(screen.getByLabelText(/^New password/))
    .toHaveAccessibleDescription('This field is required')
  expect(calls.filter((c) => c.op === 'update')).toEqual([])
  await expect.element(screen.getByText('Password changed')).not.toBeInTheDocument()
})

test('a refused password change is reported and the modal stays open', async () => {
  serveProfile([], {
    update: () => problem(400, { detail: 'wrong password' }),
  })
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Change password' }).click()
  await screen.getByLabelText(/^Current password/).fill('wrong-pass')
  await screen.getByLabelText(/^New password/).fill('new-pass-123')
  await screen.getByRole('dialog').getByRole('button', { name: 'Change password' }).click()

  await expect.element(screen.getByText('Could not change the password')).toBeInTheDocument()
  await expect.element(screen.getByRole('dialog')).toBeInTheDocument()
})

test('reports a failed profile update', async () => {
  serveProfile([], {
    update: () => problem(400, { detail: 'wrong password' }),
  })
  const { screen } = await renderWithRouter(<ProfilePage />)

  await expect.element(screen.getByLabelText(/^Name/)).toHaveValue('John')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('Failed to update profile')).toBeInTheDocument()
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

test('reports a failed email change', async () => {
  serveProfile([], {
    emailChange: () => problem(409, { detail: 'taken' }),
  })
  const { screen } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Change email' }).click()
  await screen.getByLabelText(/^New email/).fill('next@getsphericon.com')
  await screen.getByLabelText(/^Current password/).fill('pw-123456')
  await screen.getByRole('button', { name: 'Send confirmation link' }).click()

  await expect.element(screen.getByText('Could not change email')).toBeInTheDocument()
  await expect.element(screen.getByRole('dialog')).toBeInTheDocument()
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

test('reports a failed sign out everywhere and stays put', async () => {
  serveProfile([], {
    signOutEverywhere: () => problem(500, { detail: 'boom' }),
  })
  const { screen, router } = await renderWithRouter(<ProfilePage />)

  await screen.getByRole('button', { name: 'Sign out everywhere' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Sign out everywhere' }).click()

  await expect.element(screen.getByText('Could not sign out everywhere')).toBeInTheDocument()
  expect(router.state.location.pathname).toBe('/workspaces/101')
})
