import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'

import {
  getSiteWorkspaceDeletionsListMockHandler,
  getSiteWorkspacesCreateAccountLinkTokenMockHandler,
} from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesCreateAccountLinkTokenUrl,
  getSiteWorkspaceDeletionsRestoreUrl,
} from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { workspace } from '../test/payloads.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { WorkspaceMenu } from './WorkspaceMenu.tsx'

const ACME = workspace({ id: '1', name: 'Acme' })
const BETA = workspace({ id: '102', name: 'Beta' })
const WITH_ACCOUNT_LINK = workspace({ id: '1', accountLinkAvailable: true })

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

test('the account link item is absent unless the workspace offers it', async () => {
  const { screen } = await renderWithRouter(<WorkspaceMenu workspaceId="1" workspaces={[ACME]} />)
  await screen.getByRole('button').click()

  await expect.element(screen.getByRole('menuitem', { name: 'Team' })).toBeVisible()
  await expect.element(screen.getByRole('menuitem', { name: 'Account' })).not.toBeInTheDocument()
})

test('a failed account link shows an error and opens nothing', async () => {
  worker.use(
    http.post<{ workspaceId: string }>(
      getSiteWorkspacesCreateAccountLinkTokenUrl(':workspaceId'),
      () => HttpResponse.error(),
    ),
  )
  const open = vi.spyOn(window, 'open').mockReturnValue(null)
  const { screen } = await renderWithRouter(
    <WorkspaceMenu workspaceId="1" workspaces={[WITH_ACCOUNT_LINK]} />,
  )
  await screen.getByRole('button').click()
  await screen.getByText('Account', { exact: true }).click()

  await expect.element(screen.getByText('Could not open the account page')).toBeInTheDocument()
  expect(open).not.toHaveBeenCalled()
})

test('the account link item opens the external page with the token', async () => {
  worker.use(
    getSiteWorkspacesCreateAccountLinkTokenMockHandler({
      url: 'https://accounts.example.test/open',
      token: 'signed.jwt.token',
      expiresAt: '2026-05-01T12:02:00Z',
    }),
  )
  const open = vi.spyOn(window, 'open').mockReturnValue(null)
  const { screen } = await renderWithRouter(
    <WorkspaceMenu workspaceId="1" workspaces={[WITH_ACCOUNT_LINK]} />,
  )
  await screen.getByRole('button').click()
  await screen.getByText('Account', { exact: true }).click()

  await expect
    .poll(() => open.mock.calls)
    .toContainEqual([
      'https://accounts.example.test/open?token=signed.jwt.token',
      '_blank',
      'noopener',
    ])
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
        return HttpResponse.json({
          id: '3',
          name: 'Initech',
          collectKey: 'omck_test_key',
          postalAddress: null,
          timezone: 'UTC',
          accountLinkAvailable: false,
          permissions: [],
          mcpUrl: 'https://sphericon.test',
          trackerUrl: 'https://t.sphericon.test',
          formUrl: 'https://forms.sphericon.test',
          shortLinkLength: 35,
          smsMaxLength: { gsm7: 1600, ucs2: 700 },
          holds: [],
          role: 'owner',
          createdAt: '2026-01-01T00:00:00Z',
        })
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
