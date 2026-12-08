import { useQuery } from '@tanstack/react-query'
import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import { siteTagsListOptions } from '../generated/site/@tanstack/react-query.gen.ts'
import {
  handleSiteInstanceGetRelease,
  handleSiteTagsList,
  handleSiteWorkspacesList,
  handleSiteWorkspacesLiftSecondFactorRequirement,
} from '../generated/site/msw.gen.ts'
import type { SiteWorkspaceHold, SiteWorkspaceResource } from '../generated/site/types.gen.ts'
import { Route as securityRoute } from '../routes/account/security.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as tagsRoute } from '../routes/workspaces/$workspaceId/tags/index.tsx'
import { Route as newWorkspaceRoute } from '../routes/workspaces/new.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { page, workspace as workspacePayload } from '../test/payloads.ts'
import { problem } from '../test/problem.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { DOCS_URL } from '../utils/docs.ts'
import { WorkspaceLayout } from './WorkspaceLayout.tsx'

const MOUNT = routeMount(workspaceRoute, { workspaceId: '1' })
const WIDE_WIDTH = 1280
const WIDE_HEIGHT = 800

// Most users own no Workspace: the release banner is refused to them.
beforeEach(() => {
  worker.use(handleSiteInstanceGetRelease(() => problem(403)))
})

const workspace = (over: Partial<SiteWorkspaceResource>): SiteWorkspaceResource =>
  workspacePayload({
    id: '1',
    collectKey: 'ck',
    postalAddress: null,
    role: 'member',
    ...over,
  })

const list = (items: SiteWorkspaceResource[]) => handleSiteWorkspacesList({ body: items })

// A narrow viewport (the tests') has no room for the switcher in the header: it sits on top of the
// sidebar, behind the burger, and a person on a phone opens the navigation first.
async function openSwitcher(screen: Awaited<ReturnType<typeof renderWithRouter>>['screen']) {
  await screen.getByRole('button', { name: 'Toggle navigation' }).click()
  await screen.getByRole('navigation').getByRole('combobox', { name: 'Workspace' }).click()
}

test('an active workspace renders its sidebar and neither a suspension nor a hold banner', async () => {
  worker.use(list([workspace({})]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Overview', { exact: true })).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Sending is suspended')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Sending is on hold')).not.toBeInTheDocument()
})

test('on a narrow viewport the switcher and the docs sit in the sidebar, out of the header', async () => {
  worker.use(list([workspace({})]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)
  await screen.getByRole('button', { name: 'Toggle navigation' }).click()
  const navigation = screen.getByRole('navigation')

  await expect.element(navigation.getByRole('combobox', { name: 'Workspace' })).toBeInViewport()
  await expect
    .element(navigation.getByRole('link', { name: 'Docs', exact: true }))
    .toHaveAttribute('href', DOCS_URL)
  await expect.element(screen.getByRole('banner').getByRole('combobox')).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('banner').getByRole('link', { name: 'Docs' }))
    .not.toBeInTheDocument()
})

test('on a wide viewport the switcher sits in the header, beside the brand', async () => {
  await browserPage.viewport(WIDE_WIDTH, WIDE_HEIGHT)
  worker.use(list([workspace({})]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect
    .element(screen.getByRole('banner').getByRole('combobox', { name: 'Workspace' }))
    .toBeVisible()
  await expect.element(screen.getByRole('navigation').getByRole('combobox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('Needs attention and the settings sit at the bottom of the sidebar, apart from the sections', async () => {
  worker.use(list([workspace({})]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  const links = screen.getByRole('navigation').getByRole('link')
  await expect.element(links.nth(-3)).toHaveAccessibleName(/^Needs attention/)
  await expect.element(links.nth(-2)).toHaveAccessibleName('Settings')
  await expect.element(links.nth(-1)).toHaveAccessibleName('Docs')
})

test("the header's search goes to a page of the workspace by its name", async () => {
  worker.use(list([workspace({})]))
  const { screen, router } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await screen.getByRole('banner').getByRole('button', { name: 'Search' }).click()
  await screen.getByRole('combobox', { name: 'Search' }).fill('tags')
  await screen.getByRole('option', { name: 'Tags' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(tagsRoute, { workspaceId: '1' }).initialPath)
})

test('the last switcher option opens the create screen', async () => {
  worker.use(list([workspace({})]))
  const { screen, router } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await openSwitcher(screen)
  await screen.getByRole('option', { name: 'Create workspace' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(newWorkspaceRoute).initialPath)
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
  key: 'k1',
  reasonCode: 'review',
  message: 'Please wait a day.',
  since: '2026-02-01T00:00:00Z',
  actionUrl: null,
}

const ACTION_URL = 'https://account.sphericon.test/acme/resolve'
const HOLD_WITH_ACTION = { ...HOLD, key: 'k-action', actionUrl: ACTION_URL }

test('a held workspace shows a member the hold banner with every setter message as given', async () => {
  const other = { ...HOLD, key: 'k2', message: 'Second message.' }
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

test('the switcher navigates to the chosen workspace overview', async () => {
  worker.use(list([workspace({}), workspace({ name: 'Beta', id: '102' })]))
  const { screen, router } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await openSwitcher(screen)
  await screen.getByRole('option', { name: 'Beta ID: 102' }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(overviewRoute, { workspaceId: '102' }).initialPath)
})

// TagsProbe stands in for a workspace page whose query the server refuses.
function TagsProbe() {
  useQuery({ ...siteTagsListOptions({ path: { workspaceId: '1' } }), retry: false })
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
  problem(403, { title: 'Forbidden', code: 'second_factor_required' })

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
    .element(screen.getByText('Two-factor authentication required'))
    .not.toBeInTheDocument()
})

test('after the grace the workspace is replaced by the screen that leads to enrollment', async () => {
  worker.use(list([workspace(GRACE_OVER)]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Two-factor authentication required')).toBeInTheDocument()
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
    handleSiteWorkspacesList(() => HttpResponse.json([listed])),
    handleSiteTagsList(() => {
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

  await expect.element(screen.getByText('Two-factor authentication required')).toBeInTheDocument()
})

// Story 35: a member holding second_factor:manage, withheld by the requirement, can still lift it.
test('a withheld second_factor:manage holder can turn the requirement off from the blocked screen', async () => {
  const lifted: string[] = []
  let current = workspace({ role: 'owner', permissions: ['second_factor:manage'], ...GRACE_OVER })
  // The Tags list is refused until the requirement is lifted.
  let tags: () => Response = SECOND_FACTOR_REFUSED
  worker.use(
    handleSiteWorkspacesList(() => HttpResponse.json([current])),
    handleSiteWorkspacesLiftSecondFactorRequirement(({ params }) => {
      lifted.push(params.workspaceId)
      current = workspace({ role: 'owner', permissions: ['second_factor:manage'] })
      tags = () => HttpResponse.json(page([]))
      return HttpResponse.json(current)
    }),
    handleSiteTagsList(() => tags()),
  )
  const { screen } = await renderWithRouter(
    <>
      <WorkspaceLayout />
      <TagsProbe />
    </>,
    MOUNT,
  )

  await expect.element(screen.getByText('Two-factor authentication required')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Turn off the requirement' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  expect(lifted).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Turn off the requirement' }).click()

  await expect.poll(() => lifted).toEqual([current.id])
  await expect
    .element(screen.getByText('Two-factor authentication required'))
    .not.toBeInTheDocument()
})

test('a withheld member is not offered to turn the requirement off', async () => {
  worker.use(list([workspace(GRACE_OVER)]))
  const { screen } = await renderWithRouter(<WorkspaceLayout />, MOUNT)

  await expect.element(screen.getByText('Two-factor authentication required')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Turn off the requirement' }))
    .not.toBeInTheDocument()
})
