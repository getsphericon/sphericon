import { beforeEach, expect, test } from 'vitest'

import {
  getSiteBroadcastReviewMock,
  getSiteBroadcastSummaryMock,
  getSiteEmailBroadcastResourceMock,
  getSiteEmailBroadcastVariantMock,
  getSiteSegmentResourceMock,
  getSiteWorkspaceResourceMock,
} from '../../../generated/site-orval/factories/index.faker.ts'
import type { RevisionInput } from '../../../generated/site-orval/models.ts'
import {
  getSiteBroadcastsReviewMockHandler,
  getSiteBroadcastsSendMockHandler,
  getSiteEmailBroadcastsGetMockHandler,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import { getSiteConnectionsListMockHandler } from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import {
  getSiteSegmentsGetMockHandler,
  getSiteSegmentsListMockHandler,
} from '../../../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteSendingDomainsListMockHandler } from '../../../generated/site-orval/site-sending-domains/site-sending-domains.msw.ts'
import { getSiteTemplatesListMockHandler } from '../../../generated/site-orval/site-templates/site-templates.msw.ts'
import { getSiteTopicChoicesListMockHandler } from '../../../generated/site-orval/site-topics/site-topics.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as editRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/edit.tsx'
import { Route as reportRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { page } from '../../../test/payloads.ts'
import { idle } from '../../../test/queryClients.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { EmailBroadcastEditPage } from './edit.tsx'

const PARAMS = { workspaceId: '101', broadcastId: '7' }
const SEGMENT_ID = '12'
const REPORT = routeMount(reportRoute, PARAMS).initialPath

// A draft ready to go out, and what its editor reads beside it.
beforeEach(() => {
  const audience = getSiteSegmentResourceMock({ id: SEGMENT_ID })
  worker.use(
    getSiteEmailBroadcastsGetMockHandler(
      getSiteEmailBroadcastResourceMock({
        id: PARAMS.broadcastId,
        sendState: 'draft',
        segmentId: SEGMENT_ID,
        // A draft follows its Segment: only a scheduled Broadcast pins a version.
        segmentVersion: null,
        topicId: null,
        revision: 3,
        variants: [getSiteEmailBroadcastVariantMock()],
      }),
    ),
    getSiteSegmentsGetMockHandler(audience),
    getSiteWorkspacesListMockHandler([getSiteWorkspaceResourceMock({ id: PARAMS.workspaceId })]),
    getSiteSegmentsListMockHandler(page([])),
    getSiteTopicChoicesListMockHandler(page([])),
    getSiteTemplatesListMockHandler(page([])),
    getSiteSendingDomainsListMockHandler(page([])),
    getSiteIntegrationsListMockHandler([]),
    getSiteConnectionsListMockHandler([]),
  )
})

test('Send now sends the reviewed draft, and only once it is confirmed', async () => {
  const sent: RevisionInput[] = []
  worker.use(
    // Someone saved the draft after this page read it: the review is of revision 4.
    getSiteBroadcastsReviewMockHandler(
      getSiteBroadcastReviewMock({
        revision: 4,
        segmentId: SEGMENT_ID,
        recipients: 250,
        refusals: [],
      }),
    ),
    getSiteBroadcastsSendMockHandler(async ({ request }) => {
      sent.push(await request.json())
      return getSiteBroadcastSummaryMock({ id: PARAMS.broadcastId, sendState: 'sending' })
    }),
  )
  const { screen, router } = await renderWithRouter(
    <EmailBroadcastEditPage />,
    routeMount(editRoute, PARAMS),
  )
  const sendNow = screen.getByRole('button', { name: 'Send now…' })
  const dialog = screen.getByRole('dialog', { name: 'Send this broadcast now?' })

  await sendNow.click()
  await expect.element(dialog.getByText(/250 recipients/)).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  await idle()
  expect(sent).toEqual([])

  await sendNow.click()
  await dialog.getByRole('button', { name: 'Send broadcast' }).click()
  await expect.poll(() => router.state.location.pathname).toBe(REPORT)
  expect(sent).toEqual([{ revision: 4 }])
})
