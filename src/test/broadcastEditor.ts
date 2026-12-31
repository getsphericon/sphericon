import type { SiteBroadcastReview, SiteSegmentResource } from '../generated/site-orval/models.ts'
import {
  getSiteSendingWindowForecastsCreateMockHandler,
  getSiteBroadcastsReviewMockHandler,
} from '../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import {
  getSiteSegmentsListMockHandler,
  getSiteSegmentsGetMockHandler,
  getSiteSegmentsPreviewMockHandler,
} from '../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteTopicChoicesListMockHandler } from '../generated/site-orval/site-topics/site-topics.msw.ts'
import { EMPTY_CONDITION, page, testId, TIMESTAMPS } from './payloads.ts'
import { pickBroadcastLocalTime, pickBroadcastTime } from './pickBroadcastTime.ts'
import type { Screen } from './renderWithProviders.tsx'

// The tests of the Broadcast editors (email, SMS, Telegram): the Segment of all contacts, the
// reads every editor makes beside its Broadcast, and the checklist's rows.

// The Segment of all contacts: one with no conditions, the draft's audience.
export const EVERYONE: SiteSegmentResource = {
  archivedAt: null,
  id: testId(8),
  name: 'All contacts',
  condition: EMPTY_CONDITION,
  authors: [],
  revision: 1,
  version: 1,
  ...TIMESTAMPS,
}

// The revision the review is read on: another than the read Broadcast's, so a test sees which one
// Send now and Schedule name (ADR 0119).
export const REVIEWED = 4

// A review with nothing to report but what a test says; it counts no Recipients unless told to.
export function reviewOf(over: Partial<SiteBroadcastReview> = {}): SiteBroadcastReview {
  return {
    revision: REVIEWED,
    segmentId: EVERYONE.id,
    authors: [],
    hosts: [],
    refusals: [],
    warnings: [],
    ...over,
  }
}

// What an editor reads beside its Broadcast: the Segment of all contacts, no Topic, nobody counted and
// nothing held, and a review with no author and no host (Schedule and Send now ask with it,
// ADR 0132, ADR 0149) unless a test says so.
export function broadcastReads() {
  return [
    getSiteSegmentsListMockHandler(page([{ ...EVERYONE, uses: 0 }])),
    getSiteSegmentsGetMockHandler(EVERYONE),
    getSiteSegmentsPreviewMockHandler({
      count: 0,
      contacts: [],
      recipients: 0,
      unknownEngagement: 0,
    }),
    getSiteTopicChoicesListMockHandler(page([])),
    getSiteSendingWindowForecastsCreateMockHandler({ held: 0, schedule: null }),
    getSiteBroadcastsReviewMockHandler(reviewOf({ recipients: 0 })),
  ]
}

// A row of the editor's checklist opens by its control, whose name starts with the row's label; the
// action row's Send test… starts like the Send row's and opens a dropdown too, so it is left out.
export async function openRow(screen: Screen, label: string) {
  await screen
    .getByRole('button', { name: new RegExp(`^${label} (?!test…)`), expanded: false })
    .click()
}

// Schedule: the Send row's time, then the button it turns into, which asks first (ADR 0132).
export async function scheduleAt(screen: Screen, at: string) {
  await openRow(screen, 'Send')
  await pickBroadcastTime(screen, at)
  await screen.getByRole('button', { name: 'Schedule…' }).click()
}

// Schedule for a local time in each Recipient's zone (ADR 0157), then the button it turns into.
export async function scheduleForLocalTime(screen: Screen, date: string, time: string) {
  await openRow(screen, 'Send')
  await pickBroadcastLocalTime(screen, date, time)
  await screen.getByRole('button', { name: 'Schedule…' }).click()
}
