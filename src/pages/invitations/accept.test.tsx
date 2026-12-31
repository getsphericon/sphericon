import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteInvitationLookupResult,
  SiteAcceptInvitationInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAuthSignInProvidersListMockHandler } from '../../generated/site-orval/site-auth/site-auth.msw.ts'
import { getSitePublicInvitationsLookupMockHandler } from '../../generated/site-orval/site-invitations/site-invitations.msw.ts'
import {
  getSitePublicInvitationsAcceptUrl,
  getSitePublicInvitationsLookupUrl,
} from '../../generated/site-orval/site-invitations/site-invitations.ts'
import { getSiteSignUpItemsListMockHandler } from '../../generated/site-orval/site-sign-up-items/site-sign-up-items.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesListUrl } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as acceptInvitationRoute } from '../../routes/invitations/$token.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { SIGNUP_ITEMS, SIGNUP_TERMS_NAME } from '../../test/signupItems.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { AcceptInvitationPage } from './accept.tsx'

const MOUNT = routeMount(acceptInvitationRoute, { token: 'inv-1' })

const invite: SiteInvitationLookupResult = {
  workspaces: [{ name: 'Acme', role: 'member' }],
  email: 'ada@example.com',
  billingOrganizationName: null,
}

// The name goes as typed, and the server trims it (ADR 0206).
test('a signed-out invitee supplies a name and password to accept', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    getSitePublicInvitationsLookupMockHandler(invite),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      recording(bodies, () => new HttpResponse(null, { status: 200 })),
    ),
  )
  const { screen, router } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect
    .element(screen.getByText("You've been invited to join Acme on Sphericon"))
    .toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('ada@example.com')).toBeInTheDocument()
  await screen.getByLabelText(/^Your name/).fill('  Ada  ')
  await screen.getByLabelText(/^Password/).fill('s3cret')
  await screen.getByRole('button', { name: 'Accept invitation' }).click()

  await expect.element(screen.getByText('Invitation accepted')).toBeInTheDocument()
  expect(bodies).toEqual([{ name: '  Ada  ', password: 's3cret', signupItems: [] }])
  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
  expect(router.state.location.search).toEqual({})
})

test('a signed-out invitee with an account is sent to sign in and back to the accept page', async () => {
  worker.use(
    getSitePublicInvitationsLookupMockHandler(invite),
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
  )
  const { screen, router } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect.element(screen.getByRole('link', { name: 'Sign in' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Join workspace' }))
    .not.toBeInTheDocument()
  await screen.getByRole('link', { name: 'Sign in' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
  expect(router.state.location.search).toEqual({ redirect: MOUNT.initialPath })
})

test('an unknown invitation shows the invalid alert', async () => {
  worker.use(
    http.get<{ token: string }>(getSitePublicInvitationsLookupUrl(':token'), () =>
      siteRefusal(404),
    ),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect
    .element(screen.getByText('This invitation is invalid or has expired'))
    .toBeInTheDocument()
})

test('an invitation offers each enabled provider and hands the provider flow its token', async () => {
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    getSitePublicInvitationsLookupMockHandler(invite),
    getSiteAuthSignInProvidersListMockHandler({
      items: [{ name: 'google', displayName: 'Google' }],
      signUpOpen: true,
    }),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect
    .element(screen.getByRole('link', { name: 'Continue with Google' }))
    .toHaveAttribute('href', '/ui/sign-in-providers/google/authorization?invitation=inv-1')
})

test('an invitee who sets up an account answers the Sign-up items, each unticked at first', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    getSitePublicInvitationsLookupMockHandler(invite),
    getSiteSignUpItemsListMockHandler({ items: SIGNUP_ITEMS }),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      recording(bodies, () => new HttpResponse(null, { status: 200 })),
    ),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  const terms = screen.getByRole('checkbox', { name: SIGNUP_TERMS_NAME })
  await expect.element(terms).not.toBeChecked()
  await expect
    .element(screen.getByRole('checkbox', { name: 'I want to read News from us' }))
    .not.toBeChecked()
  await terms.click()
  await screen.getByLabelText(/^Your name/).fill('Ada')
  await screen.getByLabelText(/^Password/).fill('s3cret')
  await screen.getByRole('button', { name: 'Accept invitation' }).click()

  await expect.element(screen.getByText('Invitation accepted')).toBeInTheDocument()
  expect(bodies).toEqual([
    {
      name: 'Ada',
      password: 's3cret',
      signupItems: [
        { key: 'terms', version: 2, accepted: true },
        { key: 'news', version: 1, accepted: false },
        { key: 'data-notice', version: 1 },
      ],
    },
  ])
})

test('a signed-in invitee joins without answering the Sign-up items', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([]),
    getSitePublicInvitationsLookupMockHandler(invite),
    getSiteSignUpItemsListMockHandler({ items: SIGNUP_ITEMS }),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      recording(bodies, () => new HttpResponse(null, { status: 200 })),
    ),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect.element(screen.getByRole('checkbox', { name: SIGNUP_TERMS_NAME })).toBeVisible()
  await screen.getByRole('button', { name: 'Join workspace' }).click()

  await expect.element(screen.getByText('Invitation accepted')).toBeInTheDocument()
  await expect.poll(() => bodies).toEqual([{}])
})
