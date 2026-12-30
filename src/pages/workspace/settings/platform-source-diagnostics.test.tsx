import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteLiveEventsListUrl } from '../../../generated/site-orval/live-events/live-events.ts'
import type {
  SiteEventSourceResource,
  SiteTrackingAttempt,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as liveRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as overviewRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as inputRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId/inputs/$inputId.tsx'
import { answerOf } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { LiveEventsPage } from '../../activity/liveEvents.tsx'
import { PlatformInputModal, PlatformSourcePage } from './platform-source.tsx'

test('follows the selected input to Live Events and keeps it on refresh', async () => {
  const workspaceId = '101'
  const website: SiteEventSourceResource = {
    id: testId(1),
    inputId: testId(2),
    inputName: 'Website',
    platform: 'segment',
    state: 'active',
    keyPrefix: 'abcdefghij12',
    keyLastUsedAt: TIMESTAMPS.createdAt,
    keyExpiresAt: null,
    keyIssuedAt: TIMESTAMPS.createdAt,
    serverOnly: false,
    lastDeliveredAt: TIMESTAMPS.createdAt,
    createdAt: TIMESTAMPS.createdAt,
  }
  const backend = {
    ...website,
    inputId: testId(3),
    inputName: 'Backend',
    keyLastUsedAt: null,
    lastDeliveredAt: null,
  }
  const attempt: SiteTrackingAttempt = {
    id: testId(4),
    requestId: 'mixed',
    inputId: website.inputId,
    receivedAt: TIMESTAMPS.createdAt,
    source: 'segment',
    call: 'event',
    action: 'Viewed pricing',
    outcome: 'accepted',
    reason: '',
    payload: null,
    identityTokenPresent: false,
    identityVerification: '',
  }
  const attempts = new Map<string | null, SiteTrackingAttempt[]>([
    [
      website.inputId,
      [
        attempt,
        { ...attempt, id: testId(5), outcome: 'rejected', reason: 'messageId is required' },
        { ...attempt, id: testId(6), outcome: 'testParsed' },
        { ...attempt, id: testId(7), outcome: 'testIgnored' },
        {
          ...attempt,
          id: testId(8),
          outcome: 'testRejected',
          reason: 'the body is not valid JSON',
        },
      ],
    ],
    [backend.inputId, []],
  ])
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteConnectionsCatalogMockHandler([]),
    getSiteConnectionsListMockHandler([]),
    getSiteEventSourcesListMockHandler([website, backend]),
    getSiteIntegrationsListMockHandler([]),
    http.get<{ workspaceId: string }>(getSiteLiveEventsListUrl(':workspaceId'), ({ request }) =>
      HttpResponse.json(page(answerOf(attempts, new URL(request.url).searchParams.get('inputId')))),
    ),
  )
  const destinations = [
    { route: liveRoute, ui: <LiveEventsPage /> },
    { route: inputRoute, ui: <PlatformInputModal /> },
  ]
  const { screen, router } = await renderWithRouter(<PlatformSourcePage />, {
    route: overviewRoute,
    initialPath: `/workspaces/${workspaceId}/settings/integrations/segment/inputs/${website.inputId}`,
    destinations,
  })

  await expect
    .element(screen.getByRole('dialog', { name: 'Website' }).getByText(/^Last delivered .* ago$/))
    .toBeVisible()
  await expectAccessible()
  await screen.getByRole('link', { name: 'Live Events' }).click()
  await expect.element(screen.getByText('messageId is required')).toBeVisible()
  await expect.element(screen.getByRole('cell', { name: 'Test parsed' })).toBeVisible()
  await expect.element(screen.getByRole('cell', { name: 'Test ignored' })).toBeVisible()
  await expect.element(screen.getByRole('cell', { name: 'Test rejected' })).toBeVisible()
  await expectAccessible()
  expect(router.state.location.search).toMatchObject({ inputId: website.inputId })
  router.history.back()
  const websiteSettings = screen.getByRole('dialog', { name: 'Website' })
  await expect.element(websiteSettings).toBeVisible()
  await websiteSettings.getByRole('button', { name: 'Close' }).click()
  await screen.getByRole('link', { name: 'Backend' }).click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Backend' }).getByText('Waiting for events'))
    .toBeVisible()
  await expect.element(screen.getByText('Key has not been used')).toBeVisible()
  const inputPath = router.state.location.href
  await screen.unmount()
  const refreshedInput = await renderWithRouter(<PlatformSourcePage />, {
    route: overviewRoute,
    initialPath: inputPath,
    destinations,
  })
  await expect.element(refreshedInput.screen.getByRole('dialog', { name: 'Backend' })).toBeVisible()
  await refreshedInput.screen.getByRole('link', { name: 'Live Events' }).click()
  await expect.element(refreshedInput.screen.getByText('No matching records')).toBeVisible()
  expect(refreshedInput.router.state.location.search).toMatchObject({ inputId: backend.inputId })

  const initialPath = refreshedInput.router.state.location.href
  await refreshedInput.screen.unmount()
  const refreshed = await renderWithRouter(<LiveEventsPage />, {
    ...routeMount(liveRoute, { workspaceId }),
    initialPath,
  })
  await expect.element(refreshed.screen.getByText('No matching records')).toBeVisible()
})
