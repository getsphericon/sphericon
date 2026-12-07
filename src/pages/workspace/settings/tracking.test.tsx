import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteEventsList,
  handleSiteIdentitySecretGet,
  handleSiteIdentitySecretRegenerate,
  handleSiteTrackingDomainsList,
  handleSiteTrackingDomainsRemove,
  handleSiteTrackingDomainsSet,
  handleSiteWorkspacesGet,
  handleSiteWorkspacesList,
  handleSiteWorkspacesSetLinkIdentity,
} from '../../../generated/site/msw.gen.ts'
import type {
  Permission,
  TrackingDomainResource,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { Route as trackingRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { TrackingPage } from './tracking.tsx'

const TRACKING_ROUTE = routeMount(trackingRoute, { workspaceId: '101' })

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
})

// The page lists the workspaces and polls the events feed for the install status. Without a
// CNAME target the Instance offers no Tracking domains, so the page never asks for them: an
// unexpected request would fail the test.
function serveWorkspace(totalItems = 0, served: SiteWorkspaceResource = workspace) {
  worker.use(
    handleSiteWorkspacesList({ body: [served] }),
    handleSiteWorkspacesGet({ body: served }),
    handleSiteEventsList({ body: { items: [], page: 1, pageSize: 1, totalItems, totalPages: 0 } }),
  )
}

// serveTrackingDomains serves a workspace on an Instance that offers Tracking domains, its member
// holding the given permissions, and the Workspace's Tracking domains.
function serveTrackingDomains(
  domains: TrackingDomainResource[],
  permissions: Permission[] = ['tracking_domains:manage'],
) {
  worker.use(
    handleSiteWorkspacesList({
      body: [{ ...workspace, permissions, trackingTarget: 'edge.sphericon.test' }],
    }),
    handleSiteEventsList({
      body: page([]),
    }),
    handleSiteTrackingDomainsList({ body: domains }),
  )
}

function trackingDomain(over: Partial<TrackingDomainResource> = {}): TrackingDomainResource {
  const host = over.host ?? 't.acme.test'
  return {
    id: testId(1),
    host,
    role: 'current',
    state: 'pending',
    record: { type: 'CNAME', host, target: 'edge.sphericon.test' },
    ownershipRecord: {
      type: 'TXT',
      host: `_sphericon-tracking.${host}`,
      value: 'sphericon-tracking=token',
    },
    servedAt: null,
    lastCheckedAt: null,
    stateChangedAt: null,
    ...TIMESTAMPS,
    ...over,
  }
}

test('shows the tracking snippet and the test command with the collect key', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText(/omck_test_key/).filter({ hasText: '<script>' }))
    .toBeInTheDocument()
  await expectAccessible()
  // The snippet is a queue stub that loads t.js asynchronously, not a bare script tag.
  await expect
    .element(screen.getByText(/_omq\.push\(\['init', \{ collectKey: "omck_test_key"/))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/s\.async = true/)).toBeInTheDocument()
  await expect.element(screen.getByText(/x-collect-key: omck_test_key/)).toBeInTheDocument()
  // No events yet → waiting state.
  await expect.element(screen.getByText('Waiting for the first event…')).toBeInTheDocument()
})

test('the snippet and the test command use the tracker origin, not the app origin', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText(/s\.src = "https:\/\/t\.sphericon\.test\/t\.js"/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText(/baseUrl: "https:\/\/t\.sphericon\.test"/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText(/curl -X POST "https:\/\/t\.sphericon\.test\/collect\/events"/))
    .toBeInTheDocument()
})

test('hides the Tracking domain section when the Instance offers none', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByText(/s\.async = true/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Tracking domain' }))
    .not.toBeInTheDocument()
})

test('builds the snippet and the test command on the current Tracking domain once it serves', async () => {
  serveTrackingDomains([trackingDomain({ state: 'serving', servedAt: '2026-01-02T00:00:00Z' })])

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText(/s\.src = "https:\/\/t\.acme\.test\/t\.js"/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText(/curl -X POST "https:\/\/t\.acme\.test\/collect\/events"/))
    .toBeInTheDocument()
})

test('keeps the snippet on the tracker origin while the current Tracking domain does not serve', async () => {
  serveTrackingDomains([trackingDomain({ state: 'dns_verified' })])

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByText('DNS verified')).toBeInTheDocument()
  await expect
    .element(screen.getByText(/s\.src = "https:\/\/t\.sphericon\.test\/t\.js"/))
    .toBeInTheDocument()
})

test('sets the first Tracking domain in its modal', async () => {
  const bodies: unknown[] = []
  let domains: TrackingDomainResource[] = []
  serveTrackingDomains(domains)
  worker.use(
    handleSiteTrackingDomainsList(() => HttpResponse.json(domains)),
    handleSiteTrackingDomainsSet(async ({ request }) => {
      bodies.push(await request.json())
      domains = [trackingDomain()]
      return HttpResponse.json(domains[0])
    }),
  )

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByRole('group', { name: 'Host', exact: true }).getByText('—'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('textbox')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Edit host' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Host' })
  await expectAccessible()
  await dialog.getByRole('textbox', { name: /^Host/ }).fill(' t.acme.test ')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(screen.getByText('Tracking domain set')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('region', { name: 'Current host' }).getByText('t.acme.test').first())
    .toBeInTheDocument()
  // The host goes as typed: the server trims it.
  expect(bodies).toEqual([{ host: ' t.acme.test ' }])
})

test('shows a refused host on the field and keeps the modal open', async () => {
  serveTrackingDomains([])
  worker.use(
    handleSiteTrackingDomainsSet(() =>
      problem(422, { title: 'Unprocessable', errors: { host: ['Use a host below your domain'] } }),
    ),
  )

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await screen.getByRole('button', { name: 'Edit host' }).click()
  const dialog = screen.getByRole('dialog')
  const host = dialog.getByRole('textbox', { name: /^Host/ })
  await host.fill('example.com')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog.getByText('Use a host below your domain')).toBeInTheDocument()
  await expect.element(host).toHaveAttribute('aria-invalid', 'true')
  await expect
    .element(screen.getByText('Could not set the tracking domain'))
    .not.toBeInTheDocument()
})

test('a blank host is refused on the field without asking the API', async () => {
  serveTrackingDomains([])
  let asked = false
  worker.use(
    handleSiteTrackingDomainsSet(() => {
      asked = true
      return problem(422, { title: 'Unprocessable', errors: { host: ['not a valid host'] } })
    }),
  )

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await screen.getByRole('button', { name: 'Edit host' }).click()
  const dialog = screen.getByRole('dialog')
  const host = dialog.getByRole('textbox', { name: /^Host/ })
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog.getByText('This field is required')).toBeInTheDocument()
  await expect.element(host).toHaveAttribute('aria-invalid', 'true')
  expect(asked).toBe(false)
})

test('a member without tracking_domains:manage reads that no host is set', async () => {
  serveTrackingDomains([], [])

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByRole('group', { name: 'Host', exact: true }).getByText('—'))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Edit host' })).not.toBeInTheDocument()
})

test('shows the CNAME, a pending replacement and the retired hosts', async () => {
  serveTrackingDomains([
    trackingDomain({ state: 'serving', servedAt: '2026-01-02T00:00:00Z' }),
    trackingDomain({
      id: testId(2),
      host: 'links.acme.test',
      role: 'replacement',
      reason: 'host_taken',
    }),
    trackingDomain({ id: testId(3), host: 'old.acme.test', role: 'retired', state: 'serving' }),
  ])

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByRole('paragraph').filter({ hasText: /^t\.acme\.test$/ }))
    .toBeInTheDocument()
  // The current host's CNAME and its replacement's point at the same edge: the first Value of
  // each section is its CNAME's target, the second its TXT record's.
  const current = screen.getByRole('region', { name: 'Current host' })
  const replacement = screen.getByRole('region', { name: 'Replacement' })
  await expect
    .element(current.getByLabelText('Value', { exact: true }).nth(0))
    .toHaveValue('edge.sphericon.test')
  await expect
    .element(replacement.getByLabelText('Value', { exact: true }).nth(0))
    .toHaveValue('edge.sphericon.test')
  await expect
    .element(current.getByLabelText('Host', { exact: true }).nth(1))
    .toHaveValue('_sphericon-tracking.t.acme.test')
  await expect
    .element(
      screen.getByText(
        't.acme.test keeps serving until links.acme.test serves; then links.acme.test takes over and t.acme.test is retired',
      ),
    )
    .toBeInTheDocument()
  await expect
    .element(screen.getByText(/Another workspace has already verified/))
    .toBeInTheDocument()
  await expect.element(screen.getByText('old.acme.test', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Cancel' })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Forget' })).toBeInTheDocument()
})

test('removing a host that served retires it after saying sent links keep working', async () => {
  const removed: string[] = []
  serveTrackingDomains([trackingDomain({ state: 'serving', servedAt: '2026-01-02T00:00:00Z' })])
  worker.use(
    handleSiteTrackingDomainsRemove(({ params }) => {
      removed.push(params.id)
      return new HttpResponse(null, { status: 204 })
    }),
  )

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await screen.getByRole('button', { name: 'Remove' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText(/t\.acme\.test is retired/))
    .toBeInTheDocument()
  await expectAccessible()
  expect(removed).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Remove' }).click()

  await expect.poll(() => removed).toEqual([testId(1)])
})

test('forgetting a retired host warns that its links stop working', async () => {
  const removed: string[] = []
  serveTrackingDomains([
    trackingDomain({ id: testId(3), host: 'old.acme.test', role: 'retired', state: 'serving' }),
  ])
  worker.use(
    handleSiteTrackingDomainsRemove(({ params }) => {
      removed.push(params.id)
      return new HttpResponse(null, { status: 204 })
    }),
  )

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await screen.getByRole('button', { name: 'Forget' }).click()
  await expect
    .element(screen.getByRole('dialog').getByText(/sent on old\.acme\.test .* will stop working/))
    .toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Forget' }).click()

  await expect.poll(() => removed).toEqual([testId(3)])
})

test('a member without tracking_domains:manage sees the hosts but cannot change them', async () => {
  serveTrackingDomains([trackingDomain({ state: 'pending' })], [])

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByText('Pending', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Verify' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Remove' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Change' })).not.toBeInTheDocument()
})

test('shows the connected install status once events arrive', async () => {
  serveWorkspace(7)

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByText(/Events are arriving/)).toBeInTheDocument()
})

// The Identity secret (ADR 0171) is for those who hold tokens:manage: generating the first needs no
// confirmation, and the secret is then shown to copy.
test('generates the identity secret for an owner and shows it', async () => {
  let stored: { secret?: string } = {}
  worker.use(
    handleSiteWorkspacesList({ body: [{ ...workspace, permissions: ['tokens:manage'] }] }),
    handleSiteEventsList({
      body: page([]),
    }),
    handleSiteIdentitySecretGet(() => HttpResponse.json(stored)),
    handleSiteIdentitySecretRegenerate(() => {
      stored = { secret: 'idsec_generated' }
      return HttpResponse.json(stored)
    }),
  )

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByText(/No identity secret yet/)).toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: 'Generate secret' }))

  await expect.element(screen.getByText('idsec_generated')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Regenerate secret' }))
    .toBeInTheDocument()
})

test('shows no identity secret to a member without tokens:manage', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByText(/s\.async = true/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Identity verification' }))
    .not.toBeInTheDocument()
})

test('an owner turns link identity tokens on for their sites', async () => {
  const owner = { ...workspace, permissions: ['workspace:update'] satisfies Permission[] }
  let stored: SiteWorkspaceResource = owner
  const bodies: unknown[] = []
  serveWorkspace(0, owner)
  worker.use(
    handleSiteWorkspacesList(() => HttpResponse.json([stored])),
    handleSiteWorkspacesGet(() => HttpResponse.json(stored)),
    handleSiteWorkspacesSetLinkIdentity(async ({ request }) => {
      const body = await request.json()
      bodies.push(body)
      stored = {
        ...stored,
        linkIdentityEnabled: body.linkIdentityEnabled,
        linkIdentityHosts: body.linkIdentityHosts,
        revision: stored.revision + 1,
      }
      return HttpResponse.json(stored)
    }),
  )

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)
  const setting = screen.getByRole('group', { name: 'Tokens on tracked links', exact: true })
  await expect
    .element(setting.getByText('Off: tracked links carry no link identity token'))
    .toBeInTheDocument()
  const pencil = screen.getByRole('button', { name: 'Edit link identity tokens' })
  await pencil.click()
  const dialog = screen.getByRole('dialog', { name: 'Tokens on tracked links' })
  await expectAccessible()
  await dialog.getByRole('switch', { name: 'Add link identity tokens to tracked links' }).click()
  await dialog.getByRole('combobox', { name: 'Your sites' }).fill('shop.acme.test')
  await userEvent.keyboard('{Enter}')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(pencil).toHaveFocus()
  await expect.element(setting.getByText('On for shop.acme.test')).toBeInTheDocument()
  expect(bodies).toEqual([
    expect.objectContaining({
      revision: owner.revision,
      linkIdentityEnabled: true,
      linkIdentityHosts: ['shop.acme.test'],
    }),
  ])
})

test('a member sees the link identity tokens and cannot change them', async () => {
  serveWorkspace(0, { ...workspace, linkIdentityEnabled: true, linkIdentityHosts: ['acme.test'] })

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByText('On for acme.test')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Edit link identity tokens' }))
    .not.toBeInTheDocument()
})
