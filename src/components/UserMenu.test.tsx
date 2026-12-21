import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test, vi } from 'vitest'

import { getSiteAuthSessionDeleteUrl } from '../generated/site-orval/site-auth/site-auth.ts'
import {
  getSiteWorkspaceDeletionsListMockHandler,
  getSiteWorkspacesListMockHandler,
  getSiteWorkspacesCreateAccountLinkTokenMockHandler,
} from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesListUrl,
  getSiteWorkspacesCreateAccountLinkTokenUrl,
  getSiteWorkspaceDeletionsRestoreUrl,
} from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { workspace } from '../test/payloads.ts'
import { requestTarget } from '../test/recording.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { worker } from '../test/worker.ts'
import { UserMenu } from './UserMenu.tsx'

// Opening the menu asks for the deleted workspaces, and for the active one whether it offers the
// Account link; most tests have no deleted workspace and an active one without the link.
beforeEach(() => {
  worker.use(
    getSiteWorkspaceDeletionsListMockHandler([]),
    getSiteWorkspacesListMockHandler([workspace({ id: '1' })]),
  )
})

// The active workspace offers the Account link.
function offerAccountLink() {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ id: '1', accountLinkAvailable: true })]))
}

test('logout calls the site logout operation and navigates to login', async () => {
  const requests: string[] = []
  worker.use(
    http.delete(getSiteAuthSessionDeleteUrl(), ({ request }) => {
      requests.push(requestTarget(request))
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen, router } = await renderWithRouter(<UserMenu workspaceId="1" />)

  await screen.getByRole('button').click()
  await screen.getByText('Sign out').click()

  await expect.poll(() => requests).toEqual(['DELETE /site/session'])
  await expect.poll(() => router.state.location.pathname).toBe('/sign-in')
})

test('names its icon-only button, so assistive technology can find the menu', async () => {
  const { screen } = await renderWithRouter(<UserMenu workspaceId="1" />)

  await screen.getByRole('button', { name: 'Account menu' }).click()

  await expect.element(screen.getByRole('menu')).toBeVisible()
})

test('shows workspace settings only when a workspace is active', async () => {
  const { screen } = await renderWithRouter(<UserMenu />)
  await screen.getByRole('button').click()

  await expect.element(screen.getByText('Sign out')).toBeInTheDocument()
  expect(screen.container.textContent).not.toContain('Workspace settings')
})

// Each group of items opens with its own divider, so a group that is absent leaves no
// divider behind.
test('without a workspace one divider stands between the profile and logout', async () => {
  const { screen } = await renderWithRouter(<UserMenu />)
  await screen.getByRole('button').click()

  await expect.element(screen.getByText('Sign out')).toBeInTheDocument()
  const divider = document.querySelector('.mantine-Menu-divider')
  expect(divider?.previousElementSibling?.getAttribute('href')).toBe('/account')
  expect(divider?.nextElementSibling?.textContent).toBe('Sign out')
})

test('a failed logout shows an error and stays put', async () => {
  worker.use(http.delete(getSiteAuthSessionDeleteUrl(), () => HttpResponse.error()))
  const { screen, router } = await renderWithRouter(<UserMenu workspaceId="1" />)
  await screen.getByRole('button').click()
  await screen.getByText('Sign out').click()

  await expect.element(screen.getByText('Sign out failed')).toBeInTheDocument()
  expect(router.state.location.pathname).toBe('/workspaces/101')
})

test('the account link item is absent unless the workspace offers it', async () => {
  const served: string[] = []
  worker.use(
    http.get(getSiteWorkspacesListUrl(), ({ request }) => {
      served.push(requestTarget(request))
      return HttpResponse.json([workspace({ id: '1' })])
    }),
  )
  const { screen } = await renderWithRouter(<UserMenu workspaceId="1" />)
  await screen.getByRole('button', { expanded: false }).click()

  // The menu decides once the Workspace list has answered.
  await expect.poll(() => served).toEqual(['GET /site/workspaces'])
  await expect.element(screen.getByText('Sign out')).toBeInTheDocument()
  expect(screen.container.textContent).not.toContain('Account')
})

test('a failed account link shows an error and opens nothing', async () => {
  offerAccountLink()
  worker.use(
    http.post<{ workspaceId: string }>(
      getSiteWorkspacesCreateAccountLinkTokenUrl(':workspaceId'),
      () => HttpResponse.error(),
    ),
  )
  const open = vi.spyOn(window, 'open').mockReturnValue(null)
  const { screen } = await renderWithRouter(<UserMenu workspaceId="1" />)
  await screen.getByRole('button', { expanded: false }).click()
  await screen.getByText('Account', { exact: true }).click()

  await expect.element(screen.getByText('Could not open the account page')).toBeInTheDocument()
  expect(open).not.toHaveBeenCalled()
})

test('the account link item opens the external page with the token', async () => {
  offerAccountLink()
  worker.use(
    getSiteWorkspacesCreateAccountLinkTokenMockHandler({
      url: 'https://accounts.example.test/open',
      token: 'signed.jwt.token',
      expiresAt: '2026-05-01T12:02:00Z',
    }),
  )
  const open = vi.spyOn(window, 'open').mockReturnValue(null)
  const { screen } = await renderWithRouter(<UserMenu workspaceId="1" />)
  await screen.getByRole('button', { expanded: false }).click()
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
  const { screen, router } = await renderWithRouter(<UserMenu workspaceId="1" />)
  await screen.getByRole('button').click()

  await expect.element(screen.getByText('Deleted workspaces')).toBeInTheDocument()
  await expect.element(screen.getByText(/erased .*2026/)).toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Restore Initech' }).click()

  await expect.poll(() => restored).toEqual(['3'])
  await expect.poll(() => router.state.location.pathname).toBe('/workspaces/3')
})

test('shows no deleted-workspaces section when none is pending', async () => {
  const { screen } = await renderWithRouter(<UserMenu workspaceId="1" />)
  await screen.getByRole('button', { expanded: false }).click()

  await expect.element(screen.getByText('Sign out')).toBeInTheDocument()
  expect(screen.container.textContent).not.toContain('Deleted workspaces')
})
