import { useQuery } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type { SiteWorkspaceHold, SiteWorkspaceResource } from '../generated/site-orval/models.ts'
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
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { page, testId, workspace as workspacePayload } from '../test/payloads.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { siteRefusal } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { WorkspaceLayout } from './WorkspaceLayout.tsx'

const MOUNT = routeMount(workspaceRoute, { workspaceId: '1' })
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
