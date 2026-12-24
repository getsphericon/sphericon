import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  Permission,
  TrackingDomainResource,
  SiteWorkspaceResource,
  SetTrackingDomainInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteSendingDomainsListMockHandler } from '../../../generated/site-orval/site-sending-domains/site-sending-domains.msw.ts'
import { getSiteTrackingDomainsListMockHandler } from '../../../generated/site-orval/site-tracking-domains/site-tracking-domains.msw.ts'
import {
  getSiteTrackingDomainsListUrl,
  getSiteTrackingDomainsCreateUrl,
  getSiteTrackingDomainsRemoveUrl,
} from '../../../generated/site-orval/site-tracking-domains/site-tracking-domains.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { settingOf } from '../../../test/settings.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { DomainsPage } from './domains.tsx'

const DOMAINS_ROUTE = routeMount(domainsRoute, { workspaceId: '101' })

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
})

// serveTrackingDomains serves a workspace on an Instance that offers Tracking domains, its member
// holding the given permissions, the Workspace's Tracking domains and no Sending domains.
function serveTrackingDomains(
  domains: TrackingDomainResource[],
  permissions: Permission[] = ['tracking_domains:manage'],
) {
  worker.use(
    getSiteWorkspacesListMockHandler([
      { ...workspace, permissions, trackingTarget: 'edge.sphericon.test' },
    ]),
    getSiteSendingDomainsListMockHandler(page([])),
    getSiteTrackingDomainsListMockHandler(domains),
  )
}

// recordRemovals takes every Tracking domain removal, keeping the removed ids in `removed`.
function recordRemovals(removed: string[]) {
  worker.use(
    http.delete<{ workspaceId: string; trackingDomainId: string }>(
      getSiteTrackingDomainsRemoveUrl(':workspaceId', ':trackingDomainId'),
      ({ params }) => {
        removed.push(params.trackingDomainId)
        return new HttpResponse(null, { status: 204 })
      },
    ),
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

// Domains holds the DNS records of one sitting at the registrar (ADR 0220): the Sending domains and
// the Tracking domain, each a section of its own.
test('shows the Sending domains and the Tracking domain', async () => {
  serveTrackingDomains([trackingDomain({ servingState: 'dns_verified' })])

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

  await expect
    .element(screen.getByRole('heading', { name: 'Domains', level: 1 }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('table', { name: 'Sending domains' })).toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Tracking domain' })).toBeInTheDocument()
  await expect.element(screen.getByText('DNS verified')).toBeInTheDocument()
  await expectAccessible()
})

test('shows only the Sending domains when the Instance offers no Tracking domains', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteSendingDomainsListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

  await expect.element(screen.getByRole('table', { name: 'Sending domains' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Tracking domain' }))
    .not.toBeInTheDocument()
})

test('sets the first Tracking domain in its modal', async () => {
  const bodies: unknown[] = []
  let domains: TrackingDomainResource[] = []
  serveTrackingDomains([])
  worker.use(
    http.get<{ workspaceId: string }>(getSiteTrackingDomainsListUrl(':workspaceId'), () =>
      HttpResponse.json(domains),
    ),
    http.post<{ workspaceId: string }, SetTrackingDomainInput>(
      getSiteTrackingDomainsCreateUrl(':workspaceId'),
      async ({ request }) => {
        bodies.push(await request.json())
        domains = [trackingDomain()]
        return HttpResponse.json(domains[0])
      },
    ),
  )

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

  await expect.element(settingOf(screen, 'Host').getByText('-')).toBeInTheDocument()
  await expect.element(screen.getByRole('textbox', { name: /^Host/ })).not.toBeInTheDocument()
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
    http.post<{ workspaceId: string }, SetTrackingDomainInput>(
      getSiteTrackingDomainsCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { host: 'Use a host below your domain' } }),
    ),
  )

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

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
    http.post<{ workspaceId: string }, SetTrackingDomainInput>(
      getSiteTrackingDomainsCreateUrl(':workspaceId'),
      () => {
        asked = true
        return siteRefusal(400, { fields: { host: 'not a valid host' } })
      },
    ),
  )

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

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

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

  await expect.element(settingOf(screen, 'Host').getByText('-')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Edit host' })).not.toBeInTheDocument()
})

test('shows the CNAME, a pending replacement and the retired hosts', async () => {
  serveTrackingDomains([
    trackingDomain({ servingState: 'serving', servedAt: '2026-01-02T00:00:00Z' }),
    trackingDomain({
      id: testId(2),
      host: 'links.acme.test',
      rotationState: 'replacement',
      reason: 'host_taken',
    }),
    trackingDomain({
      id: testId(3),
      host: 'old.acme.test',
      rotationState: 'retired',
      servingState: 'serving',
    }),
  ])

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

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
  serveTrackingDomains([
    trackingDomain({ servingState: 'serving', servedAt: '2026-01-02T00:00:00Z' }),
  ])
  recordRemovals(removed)

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

  await screen.getByRole('button', { name: 'Remove' }).click()
  await expect.element(screen.getByRole('dialog', { name: 'Remove tracking domain' })).toBeVisible()
  await expect
    .element(screen.getByRole('dialog').getByText('t.acme.test', { exact: true }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('dialog').getByText(/The host is retired/))
    .toBeInTheDocument()
  await expectAccessible()
  expect(removed).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Remove' }).click()

  await expect.poll(() => removed).toEqual([testId(1)])
})

test('forgetting a retired host warns that its links stop working', async () => {
  const removed: string[] = []
  serveTrackingDomains([
    trackingDomain({
      id: testId(3),
      host: 'old.acme.test',
      rotationState: 'retired',
      servingState: 'serving',
    }),
  ])
  recordRemovals(removed)

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

  await screen.getByRole('button', { name: 'Forget' }).click()
  await expect.element(screen.getByRole('dialog', { name: 'Forget tracking domain' })).toBeVisible()
  await expect
    .element(screen.getByRole('dialog').getByText('old.acme.test', { exact: true }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('dialog').getByText(/sent on this host .* will stop working/))
    .toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Forget' }).click()

  await expect.poll(() => removed).toEqual([testId(3)])
})

test('a member without tracking_domains:manage sees the hosts but cannot change them', async () => {
  serveTrackingDomains([trackingDomain({ servingState: 'pending' })], [])

  const { screen } = await renderWithRouter(<DomainsPage />, DOMAINS_ROUTE)

  await expect.element(screen.getByText('Pending', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Verify' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Remove' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Change' })).not.toBeInTheDocument()
})
