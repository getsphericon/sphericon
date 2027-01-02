import { expect, test } from 'vitest'

import {
  getSiteBroadcastSeriesOccurrenceMock,
  getSiteBroadcastSeriesResourceMock,
  getSiteBroadcastSummaryMock,
} from '../../../generated/site-orval/factories/index.faker.ts'
import {
  getSiteBroadcastSeriesGetMockHandler,
  getSiteBroadcastSeriesListOccurrencesMockHandler,
} from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as seriesRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series_/$broadcastSeriesId/index.tsx'
import { Route as reportRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { linkTarget, routeMount, routePath } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { formatZonedDateTime } from '../../../utils/datetime.ts'
import { BroadcastSeriesDetailPage } from './detail.tsx'

const NEXT = '2027-01-18T14:00:00Z'
const PARAMS = { workspaceId: '101', broadcastSeriesId: '7' }

test("a series' page lists each issue with its figures and each skip with its reason", async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ id: PARAMS.workspaceId, timezone: 'UTC' })]),
    getSiteBroadcastSeriesGetMockHandler(
      getSiteBroadcastSeriesResourceMock({
        id: PARAMS.broadcastSeriesId,
        channel: 'email',
        activityState: 'active',
        archivedAt: null,
        draftVersion: null,
        nextOccurrenceAt: NEXT,
        feedUnreadableSince: '2027-01-11T14:00:00Z',
        schedule: {
          recurrence: 'weekly',
          localTime: '09:00',
          weekdays: ['monday'],
          dayOfMonth: null,
        },
      }),
    ),
    getSiteBroadcastSeriesListOccurrencesMockHandler(
      page([
        getSiteBroadcastSeriesOccurrenceMock({
          id: '2',
          occursAt: '2027-01-11T14:00:00Z',
          issue: null,
          skipReason: 'feed_unreadable',
        }),
        getSiteBroadcastSeriesOccurrenceMock({
          id: '1',
          occursAt: '2027-01-04T14:00:00Z',
          skipReason: null,
          issue: getSiteBroadcastSummaryMock({ id: '31', channel: 'email', sendState: 'sent' }),
        }),
      ]),
    ),
  )
  const { screen } = await renderWithRouter(
    <BroadcastSeriesDetailPage />,
    routeMount(seriesRoute, PARAMS),
  )

  await expect.element(screen.getByText('Skipped: the feed could not be read')).toBeVisible()
  // The moment still to come names its zone.
  await expect
    .element(screen.getByText(formatZonedDateTime(NEXT, 'en'), { exact: true }))
    .toBeVisible()
  const issue = screen.getByRole('row').filter({ hasText: 'Sent' }).getByRole('link')
  const target = linkTarget(issue.element())
  expect(target.path).toBe(
    routePath(reportRoute, { workspaceId: PARAMS.workspaceId, broadcastId: '31' }),
  )
  await expectAccessible()
})
