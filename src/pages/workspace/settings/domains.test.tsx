import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  Permission,
  TrackingDomainResource,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteSendingDomainsListMockHandler } from '../../../generated/site-orval/site-sending-domains/site-sending-domains.msw.ts'
import { getSiteTrackingDomainsListMockHandler } from '../../../generated/site-orval/site-tracking-domains/site-tracking-domains.msw.ts'
import { getSiteTrackingDomainsRemoveUrl } from '../../../generated/site-orval/site-tracking-domains/site-tracking-domains.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS, workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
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
