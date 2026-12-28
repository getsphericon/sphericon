import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type { SiteUserOrganization } from '../generated/site-orval/models.ts'
import { getSiteUserGetMeMockHandler } from '../generated/site-orval/site-user/site-user.msw.ts'
import { getSiteWorkspaceDeletionsListMockHandler } from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspaceDeletionsRestoreUrl } from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as organizationBillingRoute } from '../routes/organizations/$organizationId/billing.tsx'
import { Route as organizationGeneralRoute } from '../routes/organizations/$organizationId/general.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { siteUser, workspace } from '../test/payloads.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { WorkspaceMenu } from './WorkspaceMenu.tsx'

const ACME = workspace({ id: '1', name: 'Acme' })
const BETA = workspace({ id: '102', name: 'Beta' })

// Opening the menu asks for the deleted workspaces; most tests have none.
beforeEach(() => {
  worker.use(getSiteWorkspaceDeletionsListMockHandler([]))
})

test('names the current workspace, marks it in the list and leads to its team', async () => {
  const { screen } = await renderWithRouter(
    <WorkspaceMenu workspaceId="1" workspaces={[ACME, BETA]} />,
  )
  await screen.getByRole('button', { name: /^Workspace Acme/ }).click()

  await expect
    .element(screen.getByRole('menuitemradio', { name: 'Acme ID: 1' }))
    .toHaveAttribute('aria-checked', 'true')
  await expect
    .element(screen.getByRole('menuitemradio', { name: 'Beta ID: 102' }))
    .toHaveAttribute('aria-checked', 'false')
  await expect
    .element(screen.getByRole('menuitem', { name: 'Team' }))
    .toHaveAttribute('href', routeMount(teamRoute, { workspaceId: '1' }).initialPath)
  await expectAccessible()
})

test('groups the workspaces under the names of their organizations', async () => {
  const acme = { id: '10', name: 'Acme' }
  const { screen } = await renderWithRouter(
    <WorkspaceMenu
      workspaceId="1"
      workspaces={[
        workspace({ id: '1', name: 'acme.com', organization: acme }),
        workspace({ id: '2', name: 'Client', organization: { id: '20', name: 'Agency' } }),
        workspace({ id: '3', name: 'Acme Labs', organization: acme }),
      ]}
    />,
  )
  await screen.getByRole('button', { name: /^Workspace acme.com/ }).click()

  const ofAcme = screen.getByRole('group', { name: 'Acme' })
  await expect
    .element(ofAcme.getByRole('menuitemradio', { name: 'acme.com ID: 1' }))
    .toHaveAttribute('aria-checked', 'true')
  await expect.element(ofAcme.getByRole('menuitemradio', { name: 'Acme Labs ID: 3' })).toBeVisible()
  await expect
    .element(ofAcme.getByRole('menuitemradio', { name: 'Client ID: 2' }))
    .not.toBeInTheDocument()
  await expect
    .element(
      screen.getByRole('group', { name: 'Agency' }).getByRole('menuitemradio', {
        name: 'Client ID: 2',
      }),
    )
    .toBeVisible()
  await expectAccessible()
})

const organization = (over: Partial<SiteUserOrganization>): SiteUserOrganization => ({
  id: '10',
  name: 'Acme Group',
  role: 'owner',
  accountLinkAvailable: true,
  deletionAvailable: false,
  ...over,
})

test('leads each role of an Organization to the one page of it that is theirs', async () => {
  worker.use(
    getSiteUserGetMeMockHandler(
      siteUser({
        organizations: [
          organization({}),
          organization({ id: '20', name: 'Agency', role: 'billing_member' }),
        ],
      }),
    ),
  )
  const { screen } = await renderWithRouter(<WorkspaceMenu workspaceId="1" workspaces={[ACME]} />)
  await screen.getByRole('button').click()

  await expect
    .element(screen.getByRole('menuitem', { name: 'Manage Acme Group' }))
    .toHaveAttribute(
      'href',
      routeMount(organizationGeneralRoute, { organizationId: '10' }).initialPath,
    )
  await expect
    .element(screen.getByRole('menuitem', { name: 'Billing for Agency' }))
    .toHaveAttribute(
      'href',
      routeMount(organizationBillingRoute, { organizationId: '20' }).initialPath,
    )
  await expect
    .element(screen.getByRole('menuitem', { name: 'Manage Agency' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Billing for Acme Group' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('offers a Billing member nothing where no Billing page is configured', async () => {
  worker.use(
    getSiteUserGetMeMockHandler(
      siteUser({
        organizations: [
          organization({
            role: 'billing_member',
            accountLinkAvailable: false,
            deletionAvailable: false,
          }),
          organization({ id: '20', name: 'Agency' }),
        ],
      }),
    ),
  )
  const { screen } = await renderWithRouter(<WorkspaceMenu workspaceId="1" workspaces={[ACME]} />)
  await screen.getByRole('button').click()

  // The owned Organization's entry says the answer has arrived.
  await expect.element(screen.getByRole('menuitem', { name: 'Manage Agency' })).toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Billing for Acme Group' }))
    .not.toBeInTheDocument()
})

const deletedInitech = {
  id: '3',
  name: 'Initech',
  discardedAt: '2026-02-01T00:00:00Z',
  eraseAt: '2026-03-03T00:00:00Z',
  onlyOwner: false,
}

test('lists the deleted workspaces with their erase date and restores one', async () => {
  const restored: string[] = []
  worker.use(
    getSiteWorkspaceDeletionsListMockHandler([deletedInitech]),
    http.delete<{ workspaceId: string }>(
      getSiteWorkspaceDeletionsRestoreUrl(':workspaceId'),
      ({ params }) => {
        restored.push(params.workspaceId)
        return HttpResponse.json(workspace({ id: '3', name: 'Initech' }))
      },
    ),
  )
  const { screen, router } = await renderWithRouter(
    <WorkspaceMenu workspaceId="1" workspaces={[ACME]} />,
  )
  await screen.getByRole('button').click()

  await expect.element(screen.getByText('Deleted workspaces')).toBeInTheDocument()
  await expect.element(screen.getByText(/erased .*2026/)).toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Restore Initech' }).click()

  await expect.poll(() => restored).toEqual(['3'])
  await expect.poll(() => router.state.location.pathname).toBe('/workspaces/3')
})

test('shows no deleted-workspaces section when none is pending', async () => {
  const { screen } = await renderWithRouter(<WorkspaceMenu workspaceId="1" workspaces={[ACME]} />)
  await screen.getByRole('button').click()

  await expect.element(screen.getByRole('menuitem', { name: 'Team' })).toBeInTheDocument()
  expect(screen.container.textContent).not.toContain('Deleted workspaces')
})
