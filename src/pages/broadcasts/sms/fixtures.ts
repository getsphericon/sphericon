import { testId } from '../../../test/payloads.ts'

// SMS's figures of a Broadcast that sent nothing yet; a test overrides those it reads.
export const SMS_FIGURES = {
  recipientsTotal: 0,
  sentCount: 0,
  skippedCount: 0,
  skippedByReason: [],
  waitingByCause: [],
  failedCount: 0,
  pendingCount: 0,
  cancelledCount: 0,
  clickedCount: 0,
  untrackedCount: 0,
  unsubscribedCount: 0,
  clickRate: 0,
  unsubscribeRate: 0,
  failureRate: 0,
  revenue: { reportingCurrency: null, orders: 0, amount: 0 },
  revenuePerRecipient: {
    reportingCurrency: null,
    amount: 0,
    trackedMessages: 0,
    value: null,
    creditClosesAt: null,
  },
  singleZoneCount: 0,
  deliveredCount: 0,
  undeliveredCount: 0,
}

// An SMS Broadcast as SMS's endpoint reads it: only SMS's fields (ADR 0210).
export function smsBroadcast(fields: Record<string, unknown> = {}) {
  return {
    id: testId(7),
    name: 'Launch',
    status: 'draft',
    holdReason: null,
    scheduledAt: null,
    sentAt: null,
    failedAt: null,
    stats: SMS_FIGURES,
    progress: null,
    archivedAt: null,
    revision: 1,
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
    content: { channel: 'sms', text: 'Hello', linkTracking: true },
    segmentId: testId(8),
    integrationId: null,
    ...fields,
  }
}
