import { useQuery } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import { PageHeader } from '../components/PageHeader.tsx'
import type { SiteWorkspaceHold, SiteWorkspaceResource } from '../generated/site-orval/models.ts'
import { getSiteAttentionGetMockHandler } from '../generated/site-orval/site-attention/site-attention.msw.ts'
import { getSiteInstanceGetReleaseUrl } from '../generated/site-orval/site-instance/site-instance.ts'
import {
  getSiteTagsListQueryOptions,
  getSiteTagsListUrl,
} from '../generated/site-orval/site-tags/site-tags.ts'
import {
  getSiteWorkspaceDeletionsListMockHandler,
  getSiteWorkspacesListMockHandler,
} from '../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import {
  getSiteWorkspacesListUrl,
  getSiteWorkspacesLiftSecondFactorRequirementUrl,
} from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { Route as securityRoute } from '../routes/account/security.tsx'
import { Route as contactsRoute } from '../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as newWorkspaceRoute } from '../routes/workspaces/new.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { attentionItem, page, testId, workspace as workspacePayload } from '../test/payloads.ts'
import { idle } from '../test/queryClients.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { siteRefusal } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { WorkspaceLayout } from './WorkspaceLayout.tsx'

const MOUNT = routeMount(workspaceRoute, { workspaceId: '1' })
const WIDE_WIDTH = 1280
const WIDE_HEIGHT = 800

// Most users own no Workspace: the release banner is refused to them, and the Workspace menu finds no
// deleted one.
beforeEach(() => {
  worker.use(
    http.get(getSiteInstanceGetReleaseUrl(), () => siteRefusal(403)),
    getSiteWorkspaceDeletionsListMockHandler([]),
  )
})

const workspace = (over: Partial<SiteWorkspaceResource>): SiteWorkspaceResource =>
  workspacePayload({
    id: '1',
    collectKey: 'ck',
    postalAddress: null,
    role: 'member',
    ...over,
  })

const list = (items: SiteWorkspaceResource[]) => getSiteWorkspacesListMockHandler(items)

// The tests' viewport is narrow: the sidebar is behind the burger, and a person on a phone opens the
// navigation first.
async function openSwitcher(screen: Awaited<ReturnType<typeof renderWithRouter>>['screen']) {
  await screen.getByRole('button', { name: 'Toggle navigation' }).click()
  await screen
    .getByRole('navigation')
    .getByRole('button', { name: /^Workspace / })
    .click()
}

test('an active workspace renders its sidebar and neither a suspension nor a hold banner', async () => {
  worker.use(list([workspace({})]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Overview', { exact: true })).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Sending is suspended')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Sending is on hold')).not.toBeInTheDocument()
})

test('opening navigation on a narrow screen gives access to the workspace menu and the account menu', async () => {
  worker.use(list([workspace({})]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)
  await screen.getByRole('button', { name: 'Toggle navigation' }).click()
  const navigation = screen.getByRole('navigation')

  await expect.element(navigation.getByRole('button', { name: /^Workspace / })).toBeInViewport()
  await expect.element(navigation.getByRole('button', { name: /^Account menu/ })).toBeInViewport()
})

test('the workspace menu, its settings and the account menu are in sight on a wide screen', async () => {
  await browserPage.viewport(WIDE_WIDTH, WIDE_HEIGHT)
  worker.use(list([workspace({})]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByRole('button', { name: /^Workspace / })).toBeInViewport()
  await expect.element(screen.getByRole('link', { name: 'Settings', exact: true })).toBeInViewport()
  await expect.element(screen.getByRole('button', { name: /^Account menu/ })).toBeInViewport()
  await expectAccessible()
})

test('the workspace menu opens the create screen', async () => {
  worker.use(list([workspace({})]))
  // Mount the literal /new route so the test router never reads "new" as a Workspace ID.
  const { screen, router } = await renderWithRouter(<WorkspaceLayout />, {
    ...MOUNT,
    destinations: [{ route: newWorkspaceRoute, ui: <div /> }],
  })

  await openSwitcher(screen)
  await screen.getByRole('menuitem', { name: 'Create workspace' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(newWorkspaceRoute).initialPath)
})

test('the path starts at the overview, which is alone in it on its own page', async () => {
  await browserPage.viewport(WIDE_WIDTH, WIDE_HEIGHT)
  worker.use(list([workspace({})]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, {
    route: workspaceRoute,
    initialPath: routeMount(contactsRoute, { workspaceId: '1' }).initialPath,
    destinations: [
      { route: contactsRoute, ui: <PageHeader title="Contacts" /> },
      { route: overviewRoute, ui: <PageHeader title="Overview" /> },
    ],
  })
  const path = screen.getByRole('navigation', { name: 'Breadcrumbs' })
  await expect.element(path).toHaveTextContent('Overview/Contacts')

  await path.getByRole('link', { name: 'Overview' }).click()

  await expect.element(screen.getByRole('heading', { name: 'Overview' })).toBeVisible()
  await expect.element(path).toHaveTextContent('Overview')
  await expect.element(path.getByRole('link')).not.toBeInTheDocument()
})

test('the settings pages replace the workspace sidebar with the settings one', async () => {
  worker.use(list([workspace({})]))
  const { screen } = await renderWithRouter(
    <WorkspaceLayout />,
    routeMount(teamRoute, { workspaceId: '1' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Back to workspace', exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Contacts', exact: true }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Settings', exact: true }))
    .not.toBeInTheDocument()
})

test('a suspended workspace shows the banner with the reason and where to appeal', async () => {
  worker.use(
    list([
      workspace({
        suspendedAt: '2026-02-01T00:00:00Z',
        suspensionReason: 'spam',
        supportEmail: 'support@sphericon.test',
      }),
    ]),
  )
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Sending is suspended')).toBeInTheDocument()
  await expect.element(screen.getByText(/Reason: spam/)).toBeInTheDocument()
  await expect
    .element(screen.getByText(/To appeal, email support@sphericon.test/))
    .toBeInTheDocument()
})

test('a suspension with no reason and no support contact omits the reason, sends the owner to the administrator and shows no hold banner', async () => {
  worker.use(list([workspace({ suspendedAt: '2026-02-01T00:00:00Z' })]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Sending is suspended')).toBeInTheDocument()
  await expect.element(screen.getByText(/Reason:/)).not.toBeInTheDocument()
  await expect
    .element(screen.getByText(/To appeal, contact your Sphericon administrator/))
    .toBeInTheDocument()
  await expect.element(screen.getByText('Sending is on hold')).not.toBeInTheDocument()
})

const HOLD: SiteWorkspaceHold = {
  id: testId(1),
  key: 'k1',
  reasonCode: 'review',
  message: 'Please wait a day.',
  since: '2026-02-01T00:00:00Z',
  actionUrl: null,
}

const ACTION_URL = 'https://account.sphericon.test/acme/resolve'
const HOLD_WITH_ACTION = { ...HOLD, key: 'k-action', actionUrl: ACTION_URL }

test('a held workspace shows a member the hold banner with every setter message as given', async () => {
  const other = { ...HOLD, id: testId(2), key: 'k2', message: 'Second message.' }
  worker.use(list([workspace({ holds: [HOLD, other] })]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
  await expect.element(screen.getByText('Please wait a day.')).toBeInTheDocument()
  await expect.element(screen.getByText('Second message.')).toBeInTheDocument()
  await expect.element(screen.getByText('Sending is suspended')).not.toBeInTheDocument()
})

test('a workspace held and suspended shows both banners', async () => {
  worker.use(list([workspace({ suspendedAt: '2026-02-01T00:00:00Z', holds: [HOLD] })]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Sending is suspended')).toBeInTheDocument()
  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
})

// Who may resolve a hold is the holds:resolve Permission, whatever the role carrying it.
test('a hold with an action URL links a holder of holds:resolve to it', async () => {
  worker.use(
    list([workspace({ role: 'admin', permissions: ['holds:resolve'], holds: [HOLD_WITH_ACTION] })]),
  )
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect
    .element(screen.getByRole('link', { name: 'Resolve' }))
    .toHaveAttribute('href', ACTION_URL)
  await expect.element(screen.getByText(/contact an Owner or Admin/)).not.toBeInTheDocument()
})

test('a hold with an action URL tells a plain member to contact an Owner or Admin, without a link', async () => {
  worker.use(list([workspace({ holds: [HOLD_WITH_ACTION] })]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText(/contact an Owner or Admin/)).toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Resolve' })).not.toBeInTheDocument()
})

test('a hold without an action URL shows no link and no contact line, even to a resolver', async () => {
  worker.use(list([workspace({ permissions: ['holds:resolve'], holds: [HOLD] })]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Resolve' })).not.toBeInTheDocument()
  await expect.element(screen.getByText(/contact an Owner or Admin/)).not.toBeInTheDocument()
})

const ORGANIZATION_HOLD = { ...HOLD, message: 'The organization is paused.' }

test("an organization's hold shows an Owner of the workspace whom to turn to, and no link", async () => {
  worker.use(
    list([
      workspace({
        permissions: ['holds:resolve'],
        organizationHolds: [ORGANIZATION_HOLD],
        organizationHoldContacts: ['Olga', 'Oscar'],
      }),
    ]),
  )
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Sending is on hold')).toBeInTheDocument()
  await expect.element(screen.getByText('The organization is paused.')).toBeInTheDocument()
  await expect
    .element(screen.getByText('Turn to the Organization Owners: Olga and Oscar.'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Resolve' })).not.toBeInTheDocument()
  await expectAccessible()
})

test("an organization's hold links a person with a role in it", async () => {
  worker.use(
    list([workspace({ organizationHolds: [{ ...ORGANIZATION_HOLD, actionUrl: ACTION_URL }] })]),
  )
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect
    .element(screen.getByRole('link', { name: 'Resolve' }))
    .toHaveAttribute('href', ACTION_URL)
})

test("an organization's hold tells a plain member to contact an Owner or Admin", async () => {
  worker.use(list([workspace({ organizationHolds: [ORGANIZATION_HOLD] })]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText(/contact an Owner or Admin/)).toBeInTheDocument()
  await expect.element(screen.getByText(/Organization Owners/)).not.toBeInTheDocument()
})

const FAILED_RUNS = attentionItem(
  { kind: 'enrollmentsFailed', severity: 'notice' },
  testId(9),
  'Welcome series',
)

test('a hidden sidebar leaves its count of what needs attention to the burger', async () => {
  worker.use(list([workspace({})]), getSiteAttentionGetMockHandler({ items: [FAILED_RUNS] }))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  const burger = screen.getByRole('button', {
    name: 'Toggle navigation, 1 thing needs your attention',
  })
  await expect.element(burger).toBeVisible()
  await expectAccessible()

  await burger.click()

  await expect
    .element(screen.getByRole('button', { name: 'Toggle navigation', exact: true }))
    .toBeVisible()
})

test('the burger says nothing of what needs attention in the settings, whose sidebar has no entry of it', async () => {
  worker.use(list([workspace({})]), getSiteAttentionGetMockHandler({ items: [FAILED_RUNS] }))
  const { screen } = await renderWithRouter(
    <WorkspaceLayout />,
    routeMount(teamRoute, { workspaceId: '1' }),
  )
  await idle()

  await expect
    .element(screen.getByRole('button', { name: 'Toggle navigation', exact: true }))
    .toBeVisible()
})

test('the switcher navigates to the chosen workspace overview', async () => {
  worker.use(list([workspace({}), workspace({ name: 'Beta', id: '102' })]))
  const { screen, router } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await openSwitcher(screen)
  await screen.getByRole('menuitemradio', { name: 'Beta ID: 102' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(overviewRoute, { workspaceId: '102' }).initialPath)
})

// TagsProbe stands in for a workspace page whose query the server refuses.
function TagsProbe() {
  useQuery({ ...getSiteTagsListQueryOptions('1'), retry: false })
  return null
}

const DAY = 24 * 60 * 60 * 1000

// A Workspace whose Two-factor requirement's grace is over: the server says it is withheld.
const GRACE_OVER = {
  secondFactorRequiredAt: '2026-03-01T00:00:00Z',
  secondFactorGraceEndsAt: new Date(Date.now() - DAY).toISOString(),
  secondFactorWithheld: true,
}

const SECOND_FACTOR_REFUSED = () =>
  siteRefusal(403, { fields: {}, form: 'Forbidden', code: 'second_factor_required' })

test('during the grace of a Two-factor requirement a banner leads to enrollment', async () => {
  const endsAt = new Date(Date.now() + 3 * DAY).toISOString()
  worker.use(list([workspace({ secondFactorGraceEndsAt: endsAt })]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect
    .element(screen.getByText('This workspace requires two-factor authentication'))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Set up two-factor authentication or a Passkey' }))
    .toHaveAttribute('href', securityRoute.to)
  await expect
    .element(screen.getByRole('heading', { name: 'Two-factor authentication required' }))
    .not.toBeInTheDocument()
})

test('after the grace the workspace is replaced by the screen that leads to enrollment', async () => {
  worker.use(list([workspace(GRACE_OVER)]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect
    .element(screen.getByRole('heading', { name: 'Two-factor authentication required' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText(/Sign in with a Passkey, or set up two-factor authentication/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Set up two-factor authentication or a Passkey' }))
    .toHaveAttribute('href', securityRoute.to)
})

test('a 403 second_factor_required reads the workspace list again, whose word shows the blocked screen', async () => {
  let listed = workspace({})
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => HttpResponse.json([listed])),
    http.get<{ workspaceId: string }>(getSiteTagsListUrl(':workspaceId'), () => {
      listed = workspace(GRACE_OVER)
      return SECOND_FACTOR_REFUSED()
    }),
  )
  const { screen } = await renderWithRouter(
    <>
      <WorkspaceLayout />
      <TagsProbe />
    </>,
    MOUNT,
  )

  await expect
    .element(screen.getByRole('heading', { name: 'Two-factor authentication required' }))
    .toBeInTheDocument()
})

// Story 35: a member holding second_factor:manage, withheld by the requirement, can still lift it.
test('a withheld second_factor:manage holder can turn the requirement off from the blocked screen', async () => {
  const lifted: string[] = []
  let current = workspace({ role: 'owner', permissions: ['second_factor:manage'], ...GRACE_OVER })
  // The Tags list is refused until the requirement is lifted.
  let tags: () => Response = SECOND_FACTOR_REFUSED
  worker.use(
    http.get(getSiteWorkspacesListUrl(), () => HttpResponse.json([current])),
    http.delete<{ workspaceId: string }>(
      getSiteWorkspacesLiftSecondFactorRequirementUrl(':workspaceId'),
      ({ params }) => {
        lifted.push(params.workspaceId)
        current = workspace({ role: 'owner', permissions: ['second_factor:manage'] })
        tags = () => HttpResponse.json(page([]))
        return HttpResponse.json(current)
      },
    ),
    http.get<{ workspaceId: string }>(getSiteTagsListUrl(':workspaceId'), () => tags()),
  )
  const { screen } = await renderWithRouter(
    <>
      <WorkspaceLayout />
      <TagsProbe />
    </>,
    MOUNT,
  )

  await expect
    .element(screen.getByRole('heading', { name: 'Two-factor authentication required' }))
    .toBeInTheDocument()
  await screen.getByRole('button', { name: 'Turn off the requirement' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  expect(lifted).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Turn off the requirement' }).click()

  await expect.poll(() => lifted).toEqual([current.id])
  await expect
    .element(screen.getByRole('heading', { name: 'Two-factor authentication required' }))
    .not.toBeInTheDocument()
})

test('a withheld member is not offered to turn the requirement off', async () => {
  worker.use(list([workspace(GRACE_OVER)]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect
    .element(screen.getByRole('heading', { name: 'Two-factor authentication required' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Turn off the requirement' }))
    .not.toBeInTheDocument()
})
