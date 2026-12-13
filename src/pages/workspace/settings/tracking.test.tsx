import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteEventSourcesList,
  handleSiteEventsList,
  handleSiteIdentitySecretGet,
  handleSiteIdentitySecretRegenerate,
  handleSiteTrackingDomainsList,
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
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { settingOf } from '../../../test/settings.ts'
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
    rotationState: 'current',
    servingState: 'pending',
    record: { type: 'CNAME', host, target: 'edge.sphericon.test' },
    ownershipRecord: {
      type: 'TXT',
      host: `_sphericon-tracking.${host}`,
      value: 'sphericon-tracking=token',
    },
    servedAt: null,
    lastCheckedAt: null,
    servingStateChangedAt: null,
    ...TIMESTAMPS,
    ...over,
  }
}

test('shows the tracking snippet and the test command with the collect key', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  // Shiki splits a highlighted block into lines once it has loaded, so each check reads one line.
  await expect.element(screen.getByText(/<script>/)).toBeInTheDocument()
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

test('links to Domains for the Tracking domain only when the Instance offers one', async () => {
  serveWorkspace()

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByText(/s\.async = true/)).toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Domains' })).not.toBeInTheDocument()
})

test('the Tracking domain is set up on Domains, which the page links to', async () => {
  serveTrackingDomains([trackingDomain()])

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText('The tracking domain is set up on', { exact: false }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Domains' }))
    .toHaveAttribute('href', '/workspaces/101/settings/domains')
  await expect
    .element(screen.getByRole('heading', { name: 'Tracking domain' }))
    .not.toBeInTheDocument()
})

test('builds the snippet and the test command on the current Tracking domain once it serves', async () => {
  serveTrackingDomains([
    trackingDomain({ servingState: 'serving', servedAt: '2026-01-02T00:00:00Z' }),
  ])

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText(/s\.src = "https:\/\/t\.acme\.test\/t\.js"/))
    .toBeInTheDocument()
  await expect
    .element(screen.getByText(/curl -X POST "https:\/\/t\.acme\.test\/collect\/events"/))
    .toBeInTheDocument()
})

test('keeps the snippet on the tracker origin while the current Tracking domain does not serve', async () => {
  serveTrackingDomains([trackingDomain({ servingState: 'dns_verified' })])

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect
    .element(screen.getByText(/s\.src = "https:\/\/t\.sphericon\.test\/t\.js"/))
    .toBeInTheDocument()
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
  const setting = settingOf(screen, 'Tokens on tracked links')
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

test('the Event sources section is offered with event_sources:manage', async () => {
  serveWorkspace(0, { ...workspace, permissions: ['event_sources:manage'] })
  worker.use(handleSiteEventSourcesList({ body: [] }))

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Event sources' })).toBeInTheDocument()
})

test('the Event sources section is hidden from a member', async () => {
  serveWorkspace(0, { ...workspace, permissions: [] })

  const { screen } = await renderWithRouter(<TrackingPage />, TRACKING_ROUTE)

  await expect.element(screen.getByText(/s\.async = true/)).toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Event sources' }))
    .not.toBeInTheDocument()
})
