import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type { SiteOrganizationPerson } from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationOwnersAppointMockHandler,
  getSiteOrganizationOwnersHandOverMockHandler,
  getSiteOrganizationOwnersRemoveMockHandler,
} from '../../generated/site-orval/site-organization-owners/site-organization-owners.msw.ts'
import { getSiteOrganizationPeopleListMockHandler } from '../../generated/site-orval/site-organization-people/site-organization-people.msw.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { Route as peopleRoute } from '../../routes/organizations/$organizationId/people.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteUser } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { OrganizationPeoplePage } from './people.tsx'

const bakery = { id: '1', name: 'Bakery', deletedAt: null }

const person = ({
  userId,
  name,
  role = 'member',
  organizationRole = null,
}: {
  userId: string
  name: string
  role?: 'owner' | 'member'
  organizationRole?: SiteOrganizationPerson['organizationRole']
}): SiteOrganizationPerson => ({
  email: `${name.toLowerCase()}@example.com`,
  name,
  userId,
  organizationRole,
  memberships: [{ id: userId, workspace: bakery, role, deactivatedAt: null }],
  invitations: [],
  billingInvitationId: null,
})

const me = siteUser()
const self = person({ userId: me.id, name: 'Nadia', role: 'owner', organizationRole: 'owner' })
const tess = person({ userId: '12', name: 'Tess', role: 'owner' })
const devon = person({ userId: '13', name: 'Devon' })
const olga = person({ userId: '14', name: 'Olga', organizationRole: 'owner' })

// The requests the page made, by operation.
let asked: string[]

beforeEach(() => {
  asked = []
  const people = [self, tess, devon, olga]
  worker.use(
    getSiteUserGetMeMockHandler({
      ...me,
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
    getSiteOrganizationPeopleListMockHandler({
      items: people,
      page: 1,
      pageSize: 20,
      totalItems: people.length,
      totalPages: 1,
    }),
    getSiteOrganizationOwnersAppointMockHandler(({ params }) => {
      asked.push(`appoint ${params['userId']}`)
    }),
    getSiteOrganizationOwnersRemoveMockHandler(({ params }) => {
      asked.push(`remove ${params['userId']}`)
    }),
    getSiteOrganizationOwnersHandOverMockHandler(({ params }) => {
      asked.push(`hand over ${params['userId']}`)
    }),
  )
})

async function openRow(email: string) {
  const app = await renderWithRouter(
    <OrganizationPeoplePage />,
    routeMount(peopleRoute, { organizationId: '10' }),
  )
  const row = app.screen.getByRole('row').filter({ hasText: email })
  await row.getByRole('button', { name: 'More actions' }).click()
  return app
}

test('an organization owner appoints a member at once', async () => {
  const { screen } = await openRow('devon@example.com')
  await expect
    .element(screen.getByRole('menuitem', { name: 'Hand the Organization over' }))
    .not.toBeInTheDocument()

  await expectAccessible()
  await screen.getByRole('menuitem', { name: 'Make Organization Owner' }).click()

  await expect.element(screen.getByText('Organization Owner appointed')).toBeVisible()
  expect(asked).toEqual(['appoint 13'])
})

test('handing the organization over to a workspace owner is confirmed and leaves its pages', async () => {
  const { screen, router } = await openRow('tess@example.com')
  await screen.getByRole('menuitem', { name: 'Hand the Organization over' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/You stop being one/)).toBeVisible()
  await expectAccessible()

  await dialog.getByRole('button', { name: 'Hand over' }).click()

  await expect.poll(() => router.state.location.pathname).toBe('/')
  expect(asked).toEqual(['hand over 12'])
})

test('giving up the role is confirmed, and the last owner is told what to do', async () => {
  worker.use(
    http.delete('*/ui/organizations/:organizationId/owners/:userId', () =>
      siteRefusal(409, { fields: {}, form: 'appoint another owner first' }),
    ),
  )
  const { screen } = await openRow(self.email)
  await screen.getByRole('menuitem', { name: 'Give up my Organization Owner role' }).click()
  await expect.element(screen.getByRole('dialog').getByText(/Your Workspaces stay/)).toBeVisible()
  await expectAccessible()

  await screen.getByRole('dialog').getByRole('button', { name: 'Give up the role' }).click()

  await expect.element(screen.getByText('appoint another owner first')).toBeVisible()
})

test('the role of another organization owner is taken after a confirmation', async () => {
  const { screen } = await openRow('olga@example.com')
  await screen.getByRole('menuitem', { name: 'Remove Organization Owner role' }).click()
  await expect.element(screen.getByRole('dialog').getByText(/Their Workspaces stay/)).toBeVisible()
  await expectAccessible()

  await screen.getByRole('dialog').getByRole('button', { name: 'Remove role' }).click()

  await expect.element(screen.getByText('Organization Owner role removed')).toBeVisible()
  expect(asked).toEqual(['remove 14'])
})
