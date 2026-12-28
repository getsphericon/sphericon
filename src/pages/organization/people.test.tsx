import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  SiteCreateOrganizationBillingMemberResponse,
  SiteOrganizationPerson,
} from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationBillingMembersCreateMockHandler,
  getSiteOrganizationBillingMembersDeleteMockHandler,
} from '../../generated/site-orval/site-organization-billing-members/site-organization-billing-members.msw.ts'
import {
  getSiteOrganizationInvitationsDeleteMockHandler,
  getSiteOrganizationInvitationsResendMockHandler,
} from '../../generated/site-orval/site-organization-invitations/site-organization-invitations.msw.ts'
import {
  getSiteOrganizationPeopleDeactivateEverywhereMockHandler,
  getSiteOrganizationPeopleListMockHandler,
  getSiteOrganizationPeoplePreviewDeactivationMockHandler,
  getSiteOrganizationPeopleReactivateMockHandler,
} from '../../generated/site-orval/site-organization-people/site-organization-people.msw.ts'
import { getSiteOrganizationWorkspacesListUrl } from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteUser } from '../../test/payloads.ts'
import { appShell, renderApp } from '../../test/renderWithRouter.tsx'
import { worker } from '../../test/worker.ts'

const PEOPLE = '/organizations/10/people'

const bakery = { id: '1', name: 'Bakery', deletedAt: null }
const florist = { id: '2', name: 'Florist', deletedAt: '2026-07-01T00:00:00Z' }

const devon = (deactivatedAt: string | null): SiteOrganizationPerson => ({
  email: 'devon@example.com',
  name: 'Devon',
  userId: '5',
  organizationRole: null,
  memberships: [
    { id: '21', workspace: bakery, role: 'admin', deactivatedAt },
    { id: '23', workspace: florist, role: 'member', deactivatedAt: '2026-06-01T00:00:00Z' },
  ],
  invitations: [],
  billingInvitationId: null,
})

const newhire: SiteOrganizationPerson = {
  email: 'newhire@example.com',
  name: null,
  userId: null,
  organizationRole: null,
  memberships: [],
  invitations: [{ id: '31', workspace: bakery, role: 'member' }],
  billingInvitationId: null,
}

const page = (items: SiteOrganizationPerson[]) => ({
  items,
  page: 1,
  pageSize: 20,
  totalItems: items.length,
  totalPages: 1,
})

// The server's Membership of Devon in Bakery, which a Reactivation gives its access back.
let deactivatedAt: string | null

beforeEach(() => {
  deactivatedAt = '2026-06-01T00:00:00Z'
  worker.use(
    ...appShell(),
    getSiteUserGetMeMockHandler(
      siteUser({
        organizations: [
          {
            id: '10',
            name: 'Acme Group',
            role: 'owner',
            accountLinkAvailable: false,
            deletionAvailable: false,
          },
        ],
      }),
    ),
    getSiteOrganizationPeopleListMockHandler(() => page([devon(deactivatedAt), newhire])),
  )
})

test('an organization owner reactivates a person in one live workspace from their row', async () => {
  const reactivated: unknown[] = []
  worker.use(
    getSiteOrganizationPeopleReactivateMockHandler(({ params }) => {
      reactivated.push(params)
      deactivatedAt = null
    }),
  )
  const { screen } = await renderApp(PEOPLE)
  const row = screen.getByRole('row').filter({ hasText: 'devon@example.com' })
  await expect.element(row.getByText('Bakery')).toBeVisible()
  await expect.element(row.getByText('Workspace deleted')).toBeVisible()
  const invited = screen.getByRole('row').filter({ hasText: 'newhire@example.com' })
  await expect.element(invited.getByText('Invitation pending')).toBeVisible()
  await expectAccessible()

  await row.getByRole('button', { name: 'More actions' }).click()
  // A deleted Workspace offers no Reactivation: its team is closed.
  await expect
    .element(screen.getByRole('menuitem', { name: 'Reactivate in Florist' }))
    .not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Reactivate in Bakery' }).click()

  await expect.element(screen.getByText('Member reactivated')).toBeVisible()
  await row.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Deactivate everywhere' }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Reactivate in Bakery' }))
    .not.toBeInTheDocument()
  expect(reactivated).toMatchObject([
    { organizationId: '10', workspaceId: '1', membershipId: '21' },
  ])
})

test('an invitation is resent and revoked as a whole from the row of the person', async () => {
  const done: unknown[] = []
  worker.use(
    // The revocation reads the Workspaces again, as the list's filter does.
    http.get(getSiteOrganizationWorkspacesListUrl(':organizationId'), () => HttpResponse.json([])),
    getSiteOrganizationPeopleListMockHandler(() =>
      page([
        {
          ...newhire,
          invitations: [
            { id: '31', workspace: bakery, role: 'member' },
            { id: '31', workspace: { id: '3', name: 'Cycles', deletedAt: null }, role: 'admin' },
          ],
        },
      ]),
    ),
    getSiteOrganizationInvitationsResendMockHandler(({ params }) => {
      done.push(params)
      return { id: '31', email: newhire.email, inviteUrl: 'https://example.com/invitations/t' }
    }),
    getSiteOrganizationInvitationsDeleteMockHandler(({ params }) => {
      done.push(params)
    }),
  )
  const { screen } = await renderApp(PEOPLE)
  const row = screen.getByRole('row').filter({ hasText: newhire.email })

  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Resend invitation (Bakery, Cycles)' }).click()
  await expect
    .element(screen.getByText('A new invitation was sent to newhire@example.com.'))
    .toBeVisible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Close' }).click()

  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke invitation (Bakery, Cycles)' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Revoke', exact: true }).click()

  await expect.element(screen.getByText('Invitation revoked')).toBeVisible()
  expect(done).toMatchObject([{ invitationId: '31' }, { invitationId: '31' }])
})

test('deactivating a person everywhere names what they lose and what the owner takes over', async () => {
  const deactivated: unknown[] = []
  worker.use(
    getSiteOrganizationPeoplePreviewDeactivationMockHandler({
      loses: [bakery, florist],
      becomesOwnerOf: [florist],
      endsBillingRole: true,
    }),
    getSiteOrganizationPeopleDeactivateEverywhereMockHandler(({ params }) => {
      deactivated.push(params)
      deactivatedAt = '2026-07-02T00:00:00Z'
    }),
  )
  deactivatedAt = null
  const { screen } = await renderApp(PEOPLE)
  const row = screen.getByRole('row').filter({ hasText: 'devon@example.com' })

  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Deactivate everywhere' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Deactivate everywhere' })
  await expect.element(dialog.getByText('They lose access to: Bakery, Florist.')).toBeVisible()
  await expect
    .element(dialog.getByText('You become the Owner in their place: Florist.'))
    .toBeVisible()
  await expect.element(dialog.getByText('They stop being a Billing member.')).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Deactivate everywhere' }).click()

  await expect.element(screen.getByText('Deactivated everywhere')).toBeVisible()
  expect(deactivated).toMatchObject([{ organizationId: '10', userId: '5' }])
})

test('nobody is offered to deactivate an organization owner or a person with no access', async () => {
  worker.use(
    getSiteOrganizationPeopleListMockHandler(() =>
      page([{ ...devon(null), email: 'owner@example.com', organizationRole: 'owner' }, newhire]),
    ),
  )
  const { screen } = await renderApp(PEOPLE)
  const owner = screen.getByRole('row').filter({ hasText: 'owner@example.com' })
  await owner.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Deactivate everywhere' }))
    .not.toBeInTheDocument()
  await userEvent.keyboard('{Escape}')

  const invited = screen.getByRole('row').filter({ hasText: newhire.email })
  await invited.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Deactivate everywhere' }))
    .not.toBeInTheDocument()
})

test('the search of the list asks the server', async () => {
  const searched: (string | null)[] = []
  const found = new Map([
    [null, [devon(null), newhire]],
    ['newh', [newhire]],
  ])
  worker.use(
    http.get('*/organizations/10/people', ({ request }) => {
      const search = new URL(request.url).searchParams.get('search')
      searched.push(search)
      return HttpResponse.json(page(answerOf(found, search)))
    }),
  )
  const { screen } = await renderApp(PEOPLE)
  await expect.element(screen.getByText('devon@example.com')).toBeVisible()

  await screen.getByRole('textbox', { name: 'Search by name or email' }).fill('newh')

  await expect.poll(() => searched.at(-1)).toBe('newh')
  await expect.element(screen.getByText('devon@example.com')).not.toBeInTheDocument()
})

const withBillingPage = getSiteUserGetMeMockHandler(
  siteUser({
    organizations: [
      {
        id: '10',
        name: 'Acme Group',
        role: 'owner',
        accountLinkAvailable: true,
        deletionAvailable: false,
      },
    ],
  }),
)

// Invites books@example.com from the list, the server answering with invitation.
async function inviteBooks(invitation: SiteCreateOrganizationBillingMemberResponse['invitation']) {
  const sent: unknown[] = []
  worker.use(
    withBillingPage,
    getSiteOrganizationBillingMembersCreateMockHandler(async ({ request }) => {
      sent.push(await request.json())
      return { invitation }
    }),
  )
  const { screen } = await renderApp(PEOPLE)

  await screen.getByRole('button', { name: 'More ways to invite' }).click()
  await screen.getByRole('menuitem', { name: 'Invite a Billing member' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Invite a Billing member' })
  await dialog.getByRole('textbox', { name: /^Email address/ }).fill('books@example.com')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Invite' }).click()
  return { dialog, sent }
}

test('a Billing member invited by address gets a link to copy', async () => {
  const { dialog, sent } = await inviteBooks({
    id: '41',
    email: 'books@example.com',
    inviteUrl: 'https://example.com/i/t',
  })

  await expect.element(dialog.getByRole('textbox', { name: 'books@example.com' })).toBeVisible()
  expect(sent).toEqual([{ email: 'books@example.com' }])
})

test('a person of the Organization is a Billing member at once', async () => {
  const { dialog } = await inviteBooks(null)

  await expect.element(dialog.getByText('books@example.com is now a Billing member.')).toBeVisible()
})

test('no Billing member is invited where the Organization has no Billing page', async () => {
  const { screen } = await renderApp(PEOPLE)

  await expect.element(screen.getByRole('link', { name: 'Invite people' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'More ways to invite' }))
    .not.toBeInTheDocument()
})

test('a Billing member is removed from their row, and a pending one is revoked there', async () => {
  const removed: unknown[] = []
  worker.use(
    getSiteOrganizationPeopleListMockHandler(() =>
      page([
        {
          ...devon(null),
          email: 'bo@example.com',
          organizationRole: 'billing_member',
          memberships: [],
        },
        { ...newhire, invitations: [], billingInvitationId: '51' },
      ]),
    ),
    getSiteOrganizationBillingMembersDeleteMockHandler(({ params }) => {
      removed.push(params)
    }),
  )
  const { screen } = await renderApp(PEOPLE)
  const invited = screen.getByRole('row').filter({ hasText: newhire.email })
  await expect.element(invited.getByText('Invitation pending')).toBeVisible()
  await invited.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Revoke invitation (Billing member)' }))
    .toBeVisible()
  await invited.getByRole('button', { name: 'More actions' }).click()

  const row = screen.getByRole('row').filter({ hasText: 'bo@example.com' })
  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Remove Billing member' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Remove Billing member' }).click()

  await expect.element(screen.getByText('Billing member removed')).toBeVisible()
  expect(removed).toMatchObject([{ organizationId: '10', userId: '5' }])
})
