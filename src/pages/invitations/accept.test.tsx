import { HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'

import {
  handleSiteAuthSignInProvidersList,
  handleSiteLegalDocumentsSignUpItemsList,
  handleSitePublicInvitationsAccept,
  handleSitePublicInvitationsLookup,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import { SignupItemKind } from '../../generated/site/types.gen.ts'
import type { SiteInvitationLookupResult } from '../../generated/site/types.gen.ts'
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
    handleSiteWorkspacesList(() => siteRefusal(401)),
    handleSitePublicInvitationsLookup({ body: invite }),
    handleSitePublicInvitationsAccept(recording(bodies, {})),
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
    handleSitePublicInvitationsLookup(async () => {
      reads.push('lookup')
      await held.promise
      return HttpResponse.json(invite)
    }),
    handleSiteWorkspacesList(() => {
      reads.push('session')
      return siteRefusal(401)
    }),
    handleSiteLegalDocumentsSignUpItemsList(() => {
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
    handleSiteWorkspacesList({ body: [] }),
    handleSitePublicInvitationsLookup({ body: invite }),
    handleSitePublicInvitationsAccept(recording(bodies, {})),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await screen.getByRole('button', { name: 'Join workspace' }).click()

  await expect.element(screen.getByText('Invitation accepted')).toBeInTheDocument()
  await expect.poll(() => bodies).toEqual([{}])
})

test('a signed-out invitee with an account is sent to sign in and back to the accept page', async () => {
  worker.use(
    handleSitePublicInvitationsLookup({ body: invite }),
    handleSiteWorkspacesList(() => siteRefusal(401)),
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
    handleSiteWorkspacesList({ body: [] }),
    handleSitePublicInvitationsLookup({ body: invite }),
    handleSitePublicInvitationsAccept(() =>
      siteRefusal(410, { fields: {}, form: 'Invitation revoked' }),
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
    handleSiteWorkspacesList(() => siteRefusal(401)),
    handleSitePublicInvitationsLookup({ body: invite }),
    handleSitePublicInvitationsAccept(() =>
      siteRefusal(400, { fields: { password: 'Use at least 8 characters.' } }),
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
    handleSitePublicInvitationsLookup(async () => new Promise<Response>(vi.fn<() => void>())),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect.element(screen.getByText('Loading invitation…')).toBeInTheDocument()
})

test('an unknown invitation shows the invalid alert', async () => {
  worker.use(handleSitePublicInvitationsLookup(() => siteRefusal(404)))
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect
    .element(screen.getByText('This invitation is invalid or has expired'))
    .toBeInTheDocument()
})

test('an invitation offers each enabled provider and hands the provider flow its token', async () => {
  worker.use(
    handleSiteWorkspacesList(() => siteRefusal(401)),
    handleSitePublicInvitationsLookup({ body: invite }),
    handleSiteAuthSignInProvidersList({
      body: { items: [{ name: 'google', displayName: 'Google' }], signUpOpen: true },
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
    kind: SignupItemKind.REQUIRED_ACCEPTANCE,
    version: '2026-02',
  },
  { key: 'news', title: 'News from us', kind: SignupItemKind.OPTIONAL_CONSENT, version: '2026-01' },
  {
    key: 'data-notice',
    title: 'How we use your data',
    kind: SignupItemKind.NOTICE,
    version: '2026-01',
  },
]

test('an invitee who sets up an account answers the Sign-up items, each unticked at first', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteWorkspacesList(() => siteRefusal(401)),
    handleSitePublicInvitationsLookup({ body: invite }),
    handleSiteLegalDocumentsSignUpItemsList({ body: { items: SIGNUP_ITEMS } }),
    handleSitePublicInvitationsAccept(recording(bodies, {})),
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
    handleSiteWorkspacesList(() => siteRefusal(401)),
    handleSitePublicInvitationsLookup({ body: invite }),
    handleSiteLegalDocumentsSignUpItemsList({ body: { items: SIGNUP_ITEMS } }),
    handleSitePublicInvitationsAccept(() =>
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
    handleSiteWorkspacesList({ body: [] }),
    handleSitePublicInvitationsLookup({ body: invite }),
    handleSiteLegalDocumentsSignUpItemsList({ body: { items: SIGNUP_ITEMS } }),
    handleSitePublicInvitationsAccept(recording(bodies, {})),
  )
  const { screen } = await renderWithRouter(<AcceptInvitationPage />, MOUNT)

  await expect.element(screen.getByRole('checkbox', { name: 'Terms of service' })).toBeVisible()
  await screen.getByRole('button', { name: 'Join workspace' }).click()

  await expect.element(screen.getByText('Invitation accepted')).toBeInTheDocument()
  await expect.poll(() => bodies).toEqual([{}])
})

test('a provider sign-in refused for the invited address says so on the invitation', async () => {
  worker.use(
    handleSiteWorkspacesList(() => siteRefusal(401)),
    handleSitePublicInvitationsLookup({ body: invite }),
  )
  const { screen } = await renderWithRouter(
    <AcceptInvitationPage />,
    withSearch(MOUNT, { error: 'invitation_email_mismatch' }),
  )

  await expect
    .element(screen.getByText(/This invitation is for a different email address/))
    .toBeInTheDocument()
})
