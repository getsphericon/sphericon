import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'

import { SignupItemKind } from '../../generated/site-orval/models.ts'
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
import { getSiteLegalDocumentsSignUpItemsListMockHandler } from '../../generated/site-orval/site-legal-documents/site-legal-documents.msw.ts'
import { getSiteLegalDocumentsSignUpItemsListUrl } from '../../generated/site-orval/site-legal-documents/site-legal-documents.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesListUrl } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as acceptInvitationRoute } from '../../routes/invitations/$token.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { AcceptInvitationPage } from './accept.tsx'

const MOUNT = routeMount(acceptInvitationRoute, { token: 'inv-1' })

const invite: SiteInvitationLookupResult = { workspaceName: 'Acme', email: 'ada@example.com' }

// The name goes as typed, and the server trims it (ADR 0206).
test('a signed-out invitee supplies a name and password to accept', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    getSitePublicInvitationsLookupMockHandler(invite),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      recording(bodies, {}),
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

test('the session and the Sign-up items are read while the invitation is looked up', async () => {
  const reads: string[] = []
  const held = Promise.withResolvers<undefined>()
  worker.use(
    http.get<{ token: string }>(getSitePublicInvitationsLookupUrl(':token'), async () => {
      reads.push('lookup')
      await held.promise
      return HttpResponse.json(invite)
    }),
    http.get(getSiteWorkspacesListUrl(), () => {
      reads.push('session')
      return siteRefusal(401)
    }),
    http.get(getSiteLegalDocumentsSignUpItemsListUrl(), () => {
      reads.push('items')
      return HttpResponse.json({ items: [] })
    }),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect.poll(() => reads).toEqual(expect.arrayContaining(['lookup', 'session', 'items']))
  held.resolve(undefined)
  await expect
    .element(screen.getByText("You've been invited to join Acme on Sphericon"))
    .toBeInTheDocument()
})

test('a signed-in invitee can join with an empty body', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([]),
    getSitePublicInvitationsLookupMockHandler(invite),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      recording(bodies, {}),
    ),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await screen.getByRole('button', { name: 'Join workspace' }).click()

  await expect.element(screen.getByText('Invitation accepted')).toBeInTheDocument()
  await expect.poll(() => bodies).toEqual([{}])
})

test('a signed-out invitee with an account is sent to sign in and back to the accept page', async () => {
  worker.use(
    getSitePublicInvitationsLookupMockHandler(invite),
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
  )
  const { screen, router } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect
    .element(screen.getByRole('button', { name: 'Join workspace' }))
    .not.toBeInTheDocument()
  await screen.getByRole('link', { name: 'Sign in' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(loginRoute.to)
  expect(router.state.location.search).toEqual({ redirect: MOUNT.initialPath })
})

test('an accept failure shows the API error and stays on the page', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([]),
    getSitePublicInvitationsLookupMockHandler(invite),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      () => siteRefusal(410, { fields: {}, form: 'Invitation revoked' }),
    ),
  )
  const { screen, router } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await screen.getByRole('button', { name: 'Join workspace' }).click()

  await expect.element(screen.getByText('Invitation revoked')).toBeInTheDocument()
  expect(router.state.location.pathname).toBe(MOUNT.initialPath)
  const canReturnToPreviousPage = router.history.canGoBack()
  expect(canReturnToPreviousPage).toBe(false)
})

test('shows a refused password under it, with no toast', async () => {
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    getSitePublicInvitationsLookupMockHandler(invite),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      () => siteRefusal(400, { fields: { password: 'Use at least 8 characters.' } }),
    ),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await screen.getByLabelText(/^Your name/).fill('Ada')
  const password = screen.getByLabelText(/^Password/)
  await password.fill('short')
  await screen.getByRole('button', { name: 'Accept invitation' }).click()

  await expect.element(screen.getByText('Use at least 8 characters.')).toBeInTheDocument()
  await expect.element(password).toHaveAttribute('aria-invalid', 'true')
  await expect.element(screen.getByText('Could not accept invitation')).not.toBeInTheDocument()
})

test('shows a loading state while the invitation is looked up', async () => {
  worker.use(
    http.get<{ token: string }>(
      getSitePublicInvitationsLookupUrl(':token'),
      async () => new Promise<Response>(vi.fn<() => void>()),
    ),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect.element(screen.getByText('Loading invitation…')).toBeInTheDocument()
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
    .toHaveAttribute('href', '/site/sign-in-providers/google/authorization?invitation=inv-1')
})

// The Sign-up items of an Instance that has them (ADR 0062): one of each kind.
const SIGNUP_ITEMS = [
  {
    key: 'terms',
    title: 'Terms of service',
    kind: SignupItemKind.required_acceptance,
    version: '2026-02',
  },
  { key: 'news', title: 'News from us', kind: SignupItemKind.optional_consent, version: '2026-01' },
  {
    key: 'data-notice',
    title: 'How we use your data',
    kind: SignupItemKind.notice,
    version: '2026-01',
  },
]

test('an invitee who sets up an account answers the Sign-up items, each unticked at first', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    getSitePublicInvitationsLookupMockHandler(invite),
    getSiteLegalDocumentsSignUpItemsListMockHandler({ items: SIGNUP_ITEMS }),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      recording(bodies, {}),
    ),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  const terms = screen.getByRole('checkbox', { name: 'Terms of service' })
  await expect.element(terms).not.toBeChecked()
  await expect.element(screen.getByRole('checkbox', { name: 'News from us' })).not.toBeChecked()
  await expect
    .element(screen.getByRole('link', { name: 'How we use your data' }))
    .toHaveAttribute('href', '/legal/data-notice')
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
        { key: 'terms', version: '2026-02', accepted: true },
        { key: 'news', version: '2026-01', accepted: false },
        { key: 'data-notice', version: '2026-01' },
      ],
    },
  ])
})

test('shows the refusal of a required acceptance under its box, and clears it once ticked', async () => {
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    getSitePublicInvitationsLookupMockHandler(invite),
    getSiteLegalDocumentsSignUpItemsListMockHandler({ items: SIGNUP_ITEMS }),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      () =>
        siteRefusal(400, {
          fields: { 'signupItems[0].accepted': 'accept the Terms of service to sign up' },
        }),
    ),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await screen.getByLabelText(/^Your name/).fill('Ada')
  await screen.getByLabelText(/^Password/).fill('s3cret')
  await screen.getByRole('button', { name: 'Accept invitation' }).click()

  const terms = screen.getByRole('checkbox', { name: 'Terms of service' })
  await expect.element(terms).toHaveAccessibleDescription(/accept the Terms of service to sign up/)
  await expect.element(screen.getByText('Could not accept invitation')).not.toBeInTheDocument()

  await terms.click()
  await expect.element(terms).not.toHaveAccessibleDescription(/accept the Terms of service/)
})

test('a signed-in invitee joins without answering the Sign-up items', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([]),
    getSitePublicInvitationsLookupMockHandler(invite),
    getSiteLegalDocumentsSignUpItemsListMockHandler({ items: SIGNUP_ITEMS }),
    http.post<{ token: string }, SiteAcceptInvitationInput>(
      getSitePublicInvitationsAcceptUrl(':token'),
      recording(bodies, {}),
    ),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect.element(screen.getByRole('checkbox', { name: 'Terms of service' })).toBeVisible()
  await screen.getByRole('button', { name: 'Join workspace' }).click()

  await expect.element(screen.getByText('Invitation accepted')).toBeInTheDocument()
  await expect.poll(() => bodies).toEqual([{}])
})

test('a provider sign-in refused for the invited address says so on the invitation', async () => {
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => siteRefusal(401)),
    getSitePublicInvitationsLookupMockHandler(invite),
  )
  const { screen } = await renderWithRouter(
    <AcceptInvitationPage />,
    withSearch(MOUNT, { error: 'invitation_email_mismatch' }),
  )

  await expect
    .element(screen.getByText(/This invitation is for a different email address/))
    .toBeInTheDocument()
})
