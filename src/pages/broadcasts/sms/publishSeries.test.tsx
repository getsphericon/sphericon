import { expect, test } from 'vitest'

import {
  getSiteBroadcastSeriesResourceMock,
  getSiteBroadcastSeriesReviewMock,
  getSiteSegmentResourceMock,
  getSiteSmsBroadcastSeriesDefinitionMock,
  getSiteSmsBroadcastSeriesResourceMock,
} from '../../../generated/site-orval/factories/index.faker.ts'
import type { RevisionInput } from '../../../generated/site-orval/models.ts'
import {
  getSiteBroadcastSeriesPublishMockHandler,
  getSiteBroadcastSeriesReviewMockHandler,
  getSiteSmsBroadcastSeriesGetMockHandler,
} from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.msw.ts'
import { getSiteConnectionsListMockHandler } from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import {
  getSiteSegmentsGetMockHandler,
  getSiteSegmentsListMockHandler,
} from '../../../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteTopicChoicesListMockHandler } from '../../../generated/site-orval/site-topics/site-topics.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as editRoute } from '../../../routes/workspaces/$workspaceId/sms-broadcast-series/$broadcastSeriesId/edit.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page, workspace } from '../../../test/payloads.ts'
import { idle } from '../../../test/queryClients.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SmsSeriesEditPage } from './editSeries.tsx'

const PARAMS = { workspaceId: '101', broadcastSeriesId: '7' }
const SEGMENT_ID = '12'

test('Publish arms the reviewed draft, and only once it is confirmed', async () => {
  const published: RevisionInput[] = []
  worker.use(
    getSiteSmsBroadcastSeriesGetMockHandler(
      getSiteSmsBroadcastSeriesResourceMock({
        id: PARAMS.broadcastSeriesId,
        channel: 'sms',
        activityState: 'inactive',
        archivedAt: null,
        liveVersion: null,
        liveSegment: null,
        draftVersion: 1,
        publicationDecision: 'publish',
        revision: 3,
        definition: getSiteSmsBroadcastSeriesDefinitionMock({
          feedUrl: 'https://blog.example.com/feed.xml',
          maxItems: 5,
          schedule: {
            recurrence: 'weekly',
            localTime: '09:00',
            weekdays: ['monday'],
            dayOfMonth: null,
          },
          segmentId: SEGMENT_ID,
          topicId: null,
          integrationId: null,
          content: { channel: 'sms', text: 'New: {{ feed.list }}', linkTracking: true },
        }),
      }),
    ),
    // Someone saved the draft after this page read it: the review is of revision 4.
    getSiteBroadcastSeriesReviewMockHandler(
      getSiteBroadcastSeriesReviewMock({
        revision: 4,
        recipients: 250,
        publicationDecision: 'publish',
      }),
    ),
    getSiteBroadcastSeriesPublishMockHandler(async ({ request }) => {
      published.push(await request.json())
      return getSiteBroadcastSeriesResourceMock({ id: PARAMS.broadcastSeriesId })
    }),
    getSiteSegmentsGetMockHandler(getSiteSegmentResourceMock({ id: SEGMENT_ID })),
    getSiteWorkspacesListMockHandler([workspace({ id: PARAMS.workspaceId })]),
    getSiteSegmentsListMockHandler(page([])),
    getSiteTopicChoicesListMockHandler(page([])),
    getSiteIntegrationsListMockHandler([]),
    getSiteConnectionsListMockHandler([]),
  )
  const { screen } = await renderWithRouter(<SmsSeriesEditPage />, routeMount(editRoute, PARAMS))
  const publish = screen.getByRole('button', { name: 'Publish' })
  const dialog = screen.getByRole('dialog', { name: 'Publish this series?' })

  await screen.getByRole('button', { name: /^Feed/ }).click()
  await expect
    .element(screen.getByText(/Whoever controls the feed controls the links of the next issue/))
    .toBeVisible()
  await publish.click()
  await expect.element(dialog.getByText(/250 recipients/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  await idle()
  expect(published).toEqual([])

  await publish.click()
  await dialog.getByRole('button', { name: 'Publish' }).click()
  await expect.poll(() => published).toEqual([{ revision: 4 }])
})
