import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { HostUse } from '../../generated/site-orval/models.ts'
import type {
  SiteAutomationDraftReview,
  AutomationVersion,
  SiteAutomationResource,
  AutomationResults,
  RevisionInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationsGetMockHandler,
  getSiteAutomationReportsGetMockHandler,
  getSiteEnrollmentsListMockHandler,
  getSiteAutomationsReviewMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationsGetUrl,
  getSiteAutomationsPublishUrl,
  getSiteEnrollmentsListUrl,
  getSiteAutomationsDeactivateUrl,
  getSiteAutomationsArchiveUrl,
  getSiteAutomationsUnarchiveUrl,
  getSiteAutomationsRevertUrl,
  getSiteAutomationReportsGetUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteIntegrationsGetMockHandler } from '../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { answerOf, revisionChanged } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  openFigure,
  agentConnectionAuthor,
  emailIntegration,
  inAppAuthor,
  NO_AUTOMATION_REPORT,
  EMPTY_PUBLICATION_REVIEW,
  NO_AUTOMATION_RESULTS,
  NO_REVENUE_PER_RECIPIENT,
  page,
  stepId,
  testId,
  TIMESTAMPS,
  workspace,
  DEFAULT_STYLE,
} from '../../test/payloads.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { formatDateTime } from '../../utils/datetime.ts'
import { AutomationReportPage } from './report.tsx'

const MOUNT = routeMount(automationsReportRoute, {
  workspaceId: '101',
  automationId: testId(1),
})

// When the wait an Enrollment stands on is due.
const WAIT_DUE = '2026-03-20T09:30:00Z'

test('shows the automation and the contacts enrolled in it', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler({
      archivedAt: null,
      id: testId(1),
      name: 'Welcome series',
      publicName: 'Welcome messages',
      counts: null,
      holdReason: null,
      activityState: 'active',
      topicId: null,
      live: {
        number: 1,
        trigger: {
          kind: 'event' as const,
          selection: { kind: 'system', action: 'contact.created' },
          entryPolicy: 'once' as const,
          cooldownHours: 1,
          enrollmentKey: '',
        },
        exitEvents: [],
        goalEvent: null,
        steps: { id: stepId(1), steps: [] },
      },
      publicationDecision: 'nothingToPublish',
      draft: null,
      revision: 1,
      ...TIMESTAMPS,
    }),
    getSiteAutomationReportsGetMockHandler({
      ...NO_AUTOMATION_REPORT,
      revenue: { reportingCurrency: 'USD', orders: 0, amount: 0 },
    }),
    getSiteEnrollmentsListMockHandler(
      page([
        {
          id: testId(5),
          automationId: testId(1),
          contactId: testId(42),
          progressState: 'completed',
          ordinal: 1,
          timeline: [],
          awaited: [],
          http: [],
          ...TIMESTAMPS,
        },
        {
          id: testId(6),
          automationId: testId(1),
          contactId: testId(43),
          progressState: 'active',
          ordinal: 1,
          timeline: [],
          awaited: [],
          http: [],
          currentStepId: stepId(2),
          resumeAt: WAIT_DUE,
          ...TIMESTAMPS,
        },
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await expect.element(screen.getByText('Welcome series')).toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('tab', { name: 'Engagement · all time' }).click()
  await expect
    .element(
      screen
        .getByRole('tabpanel', { name: 'Engagement · all time' })
        .getByText('No step has sent a message yet'),
    )
    .toBeVisible()
  await screen.getByRole('tab', { name: 'Enrollments' }).click()
  await expect.element(screen.getByText(testId(42))).toBeVisible()
  await expect.element(screen.getByRole('cell', { name: 'Completed' })).toBeInTheDocument()
  // An Enrollment on a wait shows when the wait is due.
  await expect.element(screen.getByRole('cell', { name: 'Waiting until' })).toBeInTheDocument()
  await expect.element(screen.getByText(formatDateTime(WAIT_DUE, 'en'))).toBeInTheDocument()
})

test('shows the opens, the clicks and the clicked links of the automation', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler({
      archivedAt: null,
      id: testId(1),
      name: 'Welcome series',
      publicName: 'Welcome messages',
      counts: null,
      holdReason: null,
      activityState: 'active',
      topicId: null,
      live: {
        number: 1,
        trigger: {
          kind: 'event' as const,
          selection: { kind: 'system', action: 'contact.created' },
          entryPolicy: 'once' as const,
          cooldownHours: 1,
          enrollmentKey: '',
        },
        exitEvents: [],
        goalEvent: null,
        steps: { id: stepId(1), steps: [] },
      },
      publicationDecision: 'nothingToPublish',
      draft: null,
      revision: 1,
      ...TIMESTAMPS,
    }),
    getSiteAutomationReportsGetMockHandler({
      channels: [
        {
          channel: 'email',
          opens: openFigure(12),
          machineOpens: openFigure(17),
          clicks: 7,
          delivered: 31,
          bounced: 4,
          complained: 5,
          captured: 8,
          unsubscribed: 2,
        },
        { channel: 'telegram', clicks: 2, unsubscribed: 1 },
        { channel: 'sms', delivered: 0, undelivered: 6, clicks: 0, unsubscribed: 0 },
      ],
      revenue: { reportingCurrency: 'USD', orders: 0, amount: 0 },
      revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
      links: [
        { url: 'https://dest.test/a', clicks: 7 },
        { url: 'https://dest.test/b', clicks: 2 },
      ],
      steps: [],
      versionSteps: [],
      paths: [],
      waitUntilSteps: [],
      enrollSteps: [],
      setFieldSteps: [],
      notifySteps: [],
      optOutSteps: [],
      splits: [],
      results: NO_AUTOMATION_RESULTS,
    }),
    getSiteEnrollmentsListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await screen.getByRole('tab', { name: 'Engagement · all time' }).click()
  await expect.element(screen.getByRole('heading', { name: 'Email', exact: true })).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Telegram', exact: true })).toBeVisible()
  // The opens and the machine opens (a line of the same card) are both low-confidence figures:
  // the first badge is the opens'.
  const opens = screen.getByRole('article', { name: /^Opens$/ })
  await expect.element(opens.getByText('Low confidence', { exact: true }).first()).toBeVisible()
  await expect.element(screen.getByText('Opens', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('12', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Machine opens')).toBeVisible()
  await expect.element(screen.getByText('17', { exact: true })).toBeVisible()
  // Every Event is kept (ADR 0215): the figures cover the whole history, with no retention window.
  await expect
    .element(
      screen.getByText(
        'Every open and click counts here, so a person who opens twice shows twice. Delivered, bounced and complained count each message once.',
        { exact: true },
      ),
    )
    .toBeVisible()
  const emailBlock = screen.getByRole('region', { name: 'Email', exact: true })
  const smsBlock = screen.getByRole('region', { name: 'SMS', exact: true })
  await expect.element(emailBlock.getByText('Delivered', { exact: true })).toBeVisible()
  await expect
    .element(smsBlock.getByRole('article', { name: 'Undelivered' }).getByText('6', { exact: true }))
    .toBeVisible()
  await expect.element(screen.getByText('31', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Bounced', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('4', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Complained', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('5', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Captured, not delivered')).toBeInTheDocument()
  await expect.element(screen.getByText('8', { exact: true })).toBeInTheDocument()
  // The unsubscribes on each Channel lead to the people who unsubscribed (ADR 0213); a Channel
  // none unsubscribed on has no link.
  const email = emailBlock.getByRole('link', { name: 'Email: 2' })
  const telegram = screen
    .getByRole('region', { name: 'Telegram', exact: true })
    .getByRole('link', { name: 'Telegram: 1' })
  await expect.element(email).toBeVisible()
  await expect.element(telegram).toBeVisible()
  expect(linkTarget(email.element())).toEqual({
    path: '/workspaces/101/activity',
    search: { action: 'email.unsubscribed', automationId: testId(1) },
  })
  expect(linkTarget(telegram.element())).toEqual({
    path: '/workspaces/101/activity',
    search: { action: 'telegram.unsubscribed', automationId: testId(1) },
  })
  await screen.getByRole('tab', { name: 'Clicked links' }).click()
  await expect.element(screen.getByText('https://dest.test/a')).toBeVisible()
  await expect.element(screen.getByText('https://dest.test/b')).toBeVisible()
})

test('shows the orders, the net revenue and the revenue per recipient credited to the automation', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler({
      archivedAt: null,
      id: testId(1),
      name: 'Welcome series',
      publicName: 'Welcome messages',
      counts: null,
      holdReason: null,
      activityState: 'active',
      topicId: null,
      live: {
        number: 1,
        trigger: {
          kind: 'event' as const,
          selection: { kind: 'system', action: 'contact.created' },
          entryPolicy: 'once' as const,
          cooldownHours: 1,
          enrollmentKey: '',
        },
        exitEvents: [],
        goalEvent: null,
        steps: { id: stepId(1), steps: [] },
      },
      publicationDecision: 'nothingToPublish',
      draft: null,
      revision: 1,
      ...TIMESTAMPS,
    }),
    getSiteAutomationReportsGetMockHandler({
      ...NO_AUTOMATION_REPORT,
      revenue: { reportingCurrency: 'USD', orders: 4, amount: 12000 },
      revenuePerRecipient: {
        reportingCurrency: 'USD',
        amount: 12000,
        trackedMessages: 32,
        value: 375,
        creditClosesAt: '2026-01-06T00:00:00Z',
      },
    }),
    getSiteEnrollmentsListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await expect.element(screen.getByText('Orders', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('4', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('$120.00')).toBeInTheDocument()
  await expect
    .element(screen.getByText('Revenue per recipient', { exact: true }))
    .toBeInTheDocument()
  await expect.element(screen.getByText('$3.75')).toBeInTheDocument()
})

// Before the first Order sets the Reporting currency, the report hides its revenue figures, the
// Revenue per recipient among them: neither the whole history's nor the period's (ADR 0191).
const NO_CURRENCY = { reportingCurrency: null, orders: 0, amount: 0 }

test('hides the revenue per recipient with the revenue until the reporting currency is set', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler({
      archivedAt: null,
      id: testId(1),
      name: 'Welcome series',
      publicName: 'Welcome messages',
      counts: null,
      holdReason: null,
      activityState: 'active',
      topicId: null,
      live: {
        number: 1,
        trigger: {
          kind: 'event' as const,
          selection: { kind: 'system', action: 'contact.created' },
          entryPolicy: 'once' as const,
          cooldownHours: 1,
          enrollmentKey: '',
        },
        exitEvents: [],
        goalEvent: null,
        steps: { id: stepId(1), steps: [] },
      },
      publicationDecision: 'nothingToPublish',
      draft: null,
      revision: 1,
      ...TIMESTAMPS,
    }),
    getSiteAutomationReportsGetMockHandler({
      ...NO_AUTOMATION_REPORT,
      channels: [{ channel: 'telegram', clicks: 1, unsubscribed: 0 }],
      revenue: NO_CURRENCY,
      results: {
        ...NO_AUTOMATION_RESULTS,
        current: { ...NO_AUTOMATION_RESULTS.current, revenue: NO_CURRENCY },
        previous: { ...NO_AUTOMATION_RESULTS.previous, revenue: NO_CURRENCY },
      },
    }),
    getSiteEnrollmentsListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await screen.getByRole('tab', { name: 'Engagement · all time' }).click()
  await expect.element(screen.getByText('Clicks', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Orders', { exact: true })).not.toBeInTheDocument()
  await expect
    .element(screen.getByText('Revenue per recipient', { exact: true }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByText('Revenue per recipient by messages sent in the period'))
    .not.toBeInTheDocument()
})

// An active Automation with a draft above its live version (ADR 0065).
const PENDING: SiteAutomationResource = {
  archivedAt: null,
  id: testId(1),
  name: 'Welcome series',
  publicName: 'Welcome messages',
  counts: null,
  holdReason: null,
  activityState: 'active',
  topicId: null,
  live: {
    number: 1,
    trigger: {
      kind: 'event' as const,
      selection: { kind: 'customer' as const, action: 'signup' },
      entryPolicy: 'once' as const,
      cooldownHours: 1,
      enrollmentKey: '',
    },
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps: [] },
  },
  publicationDecision: 'publish',
  draft: {
    number: 2,
    trigger: {
      kind: 'event' as const,
      selection: { kind: 'customer' as const, action: 'signup' },
      entryPolicy: 'once' as const,
      cooldownHours: 1,
      enrollmentKey: '',
    },
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps: [{ id: stepId(11), type: 'wait', seconds: 60 }] },
  },
  revision: 1,
  ...TIMESTAMPS,
}

const PUBLISHED: SiteAutomationResource = {
  ...PENDING,
  live: PENDING.draft,
  publicationDecision: 'nothingToPublish',
  draft: null,
}

const PUBLISH_DIALOG = 'Publish this automation?'

// The review of a draft an agent wrote and a User touched, which calls a new host from an HTTP
// step and links to a known one (ADR 0132).
const REVIEW: SiteAutomationDraftReview = {
  publicationDecision: 'publish',
  revision: 1,
  authors: [agentConnectionAuthor('agent.example'), inAppAuthor('Ada Lovelace')],
  hosts: [
    { host: 'acme.com', new: false, uses: [HostUse.link] },
    { host: 'api.shopfront.io', new: true, uses: [HostUse.http] },
  ],
}

// Publish asks first with the review of the draft: who wrote it and the hosts it reaches, an HTTP
// step's by its host alone. Cancel publishes nothing; Publish in the dialog does.
test('Publish confirms with the draft review and publishes only once confirmed', async () => {
  const published: string[] = []
  let current = PENDING
  worker.use(
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteAutomationsReviewMockHandler(REVIEW),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        published.push(params.automationId)
        current = PUBLISHED
        return HttpResponse.json(PUBLISHED)
      },
    ),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await screen.getByRole('button', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: PUBLISH_DIALOG })
  const authors = dialog.getByRole('list', { name: 'Authors' })
  await expect.element(authors.getByText('Agent connection acting for Lena Park')).toBeVisible()
  await expectAccessible()
  await expect.element(authors.getByText('agent.example', { exact: true })).toBeVisible()
  await expect.element(authors.getByText('Ada Lovelace in the app')).toBeVisible()
  const hosts = dialog.getByRole('list', { name: 'Hosts' }).getByRole('listitem')
  await expect.element(hosts.getByText('acme.com', { exact: true })).toBeVisible()
  const shopfront = hosts.filter({ hasText: 'api.shopfront.io' })
  await expect.element(shopfront.getByText('HTTP', { exact: true })).toBeVisible()
  await expect.element(shopfront.getByText('New', { exact: true })).toBeVisible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(published).toEqual([])

  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(1)])
  await expect.element(screen.getByText('Automation published')).toBeInTheDocument()
})

test('shows what the live version does, its exit and goal events included, not the draft above it', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler({
      ...PENDING,
      live: {
        number: 1,
        trigger: {
          kind: 'event' as const,
          selection: { kind: 'customer' as const, action: 'signup' },
          entryPolicy: 'once' as const,
          cooldownHours: 1,
          enrollmentKey: '',
        },
        exitEvents: [{ selection: { kind: 'customer', action: 'account_closed' } }],
        goalEvent: { selection: { kind: 'customer', action: 'course_started' } },
        steps: {
          id: stepId(1),
          steps: [
            {
              id: stepId(11),
              type: 'email',
              subject: 'Welcome aboard',
              previewText: '',
              style: DEFAULT_STYLE,
              body: '',
              integrationId: null,
              doc: null,
            },
            {
              id: stepId(12),
              type: 'email',
              subject: 'Second look',
              previewText: '',
              style: DEFAULT_STYLE,
              body: '',
              integrationId: testId(21),
              doc: null,
            },
            { id: stepId(13), type: 'apply_tag', tag: 'onboarded' },
            { id: stepId(14), type: 'end' },
          ],
        },
      },
      publicationDecision: 'publish',
      draft: {
        number: 2,
        trigger: {
          kind: 'event' as const,
          selection: { kind: 'customer' as const, action: 'course_completed' },
          entryPolicy: 'once' as const,
          cooldownHours: 1,
          enrollmentKey: '',
        },
        exitEvents: [],
        goalEvent: null,
        steps: {
          id: stepId(1),
          steps: [
            {
              id: stepId(11),
              type: 'http',
              name: 'notify',
              body: '{}',
              headers: [],
              hasSecret: false,
              url: '',
              secret: '',
            },
          ],
        },
      },
    }),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteIntegrationsGetMockHandler(emailIntegration(testId(21), 'Mailgun relay')),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  // The status line names the live version, what enrolls a contact and its goal.
  await expect.element(screen.getByText('Live version 1')).toBeVisible()
  await expect.element(screen.getByText('Enrolls on signup')).toBeVisible()
  await expect.element(screen.getByText('Goal course_started')).toBeVisible()

  await screen.getByRole('tab', { name: 'Live version' }).click()
  const live = screen.getByRole('tabpanel', { name: 'Live version' })
  await expect.element(live.getByText('signup')).toBeVisible()
  await expect.element(live.getByText('account_closed')).toBeVisible()
  await expect.element(live.getByText('course_started')).toBeVisible()
  await expect.element(live.getByText('Send email: Welcome aboard')).toBeVisible()
  await expect.element(live.getByText('Send email: Second look · Mailgun relay')).toBeVisible()
  await expect.element(live.getByText('Apply tag: onboarded')).toBeVisible()
  await expect.element(live.getByText('End', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('course_completed')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Call a URL')).not.toBeInTheDocument()
})

test('a send step through a deleted Integration names it as deleted', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler({
      ...PENDING,
      live: {
        number: 1,
        trigger: {
          kind: 'event' as const,
          selection: { kind: 'customer' as const, action: 'signup' },
          entryPolicy: 'once' as const,
          cooldownHours: 1,
          enrollmentKey: '',
        },
        exitEvents: [],
        goalEvent: null,
        steps: {
          id: stepId(1),
          steps: [
            {
              id: stepId(11),
              type: 'email',
              subject: 'Second look',
              previewText: '',
              style: DEFAULT_STYLE,
              body: '',
              integrationId: testId(21),
              doc: null,
            },
          ],
        },
      },
    }),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteIntegrationsGetMockHandler(
      emailIntegration(testId(21), 'Mailgun relay', { discardedAt: '2026-02-01T00:00:00Z' }),
    ),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await screen.getByRole('tab', { name: 'Live version' }).click()

  await expect
    .element(screen.getByText('Send email: Second look · Mailgun relay (deleted)'))
    .toBeInTheDocument()
})

test('a draft above the live version is marked pending, and Publish makes it live', async () => {
  const published: string[] = []
  let current = PENDING
  worker.use(
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteAutomationsReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        published.push(params.automationId)
        current = PUBLISHED
        return HttpResponse.json(PUBLISHED)
      },
    ),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await expect.element(screen.getByText('Unpublished changes')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(1)])
  await expect.element(screen.getByText('Automation published')).toBeInTheDocument()
  await expect.element(screen.getByText('Unpublished changes')).not.toBeInTheDocument()
})

// The Enrollments the page reads: all of them (the tab, no state named) and the active ones, which
// the Deactivate confirmation counts.
const ENROLLMENTS_BY_STATE = new Map([
  [null, page([])],
  ['active', page([], 3)],
])

// The page's menu holds what its row offers besides Publish and Edit (docs/standards/ui.md, "Page
// header"): Deactivate, which asks first, and Archive, which acts at once.
test('the automation actions menu deactivates after a confirmation and archives at once', async () => {
  const deactivated: string[] = []
  const archived: string[] = []
  let current = PUBLISHED
  worker.use(
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteEnrollmentsListUrl(':workspaceId', ':automationId'),
      ({ request }) =>
        HttpResponse.json(
          answerOf(ENROLLMENTS_BY_STATE, new URL(request.url).searchParams.get('progressState')),
        ),
    ),
    http.post<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsDeactivateUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        deactivated.push(params.automationId)
        current = { ...PUBLISHED, publicationDecision: 'resume', activityState: 'inactive' }
        return HttpResponse.json({ ...current, ended: 3 })
      },
    ),
    http.post<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsArchiveUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        archived.push(params.automationId)
        current = { ...current, publicationDecision: 'archived', archivedAt: TIMESTAMPS.updatedAt }
        return HttpResponse.json(current)
      },
    ),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await expect.element(screen.getByRole('button', { name: 'Deactivate' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Automation actions' }).click()
  await screen.getByRole('menuitem', { name: 'Deactivate' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expect
    .element(screen.getByRole('dialog').getByText(/3 active enrollments end now/))
    .toBeInTheDocument()
  await expectAccessible()
  expect(deactivated).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Deactivate' }).click()
  await expect.poll(() => deactivated).toEqual([testId(1)])
  await expect
    .element(screen.getByText('Automation deactivated, 3 enrollments ended'))
    .toBeInTheDocument()

  await screen.getByRole('button', { name: 'Automation actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Deactivate' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Archive' }).click()
  await expect.poll(() => archived).toEqual([testId(1)])
  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
})

// An archived Automation is read-only: Restore is the one action of its page, so the menu stands
// alone with its label (docs/standards/ui.md, "Page header").
test('an archived automation offers Restore alone, in a menu that shows its label', async () => {
  const restored: string[] = []
  let current: SiteAutomationResource = {
    ...PUBLISHED,
    publicationDecision: 'archived',
    archivedAt: TIMESTAMPS.updatedAt,
  }
  worker.use(
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    http.post<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsUnarchiveUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        restored.push(params.automationId)
        current = { ...current, archivedAt: null }
        return HttpResponse.json(current)
      },
    ),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await expect.element(screen.getByRole('button', { name: 'Publish' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Automation actions' }).click()
  await screen.getByRole('menuitem', { name: 'Restore' }).click()
  await expect.poll(() => restored).toEqual([testId(1)])
  await expect.element(screen.getByRole('link', { name: 'Edit' })).toBeInTheDocument()
})

test('Revert drops the draft', async () => {
  const reverted: string[] = []
  const live: SiteAutomationResource = {
    ...PENDING,
    publicationDecision: 'nothingToPublish',
    draft: null,
  }
  let current = PENDING
  worker.use(
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    http.post<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsRevertUrl(':workspaceId', ':automationId'),
      ({ params }) => {
        reverted.push(params.automationId)
        current = live
        return HttpResponse.json(live)
      },
    ),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await screen.getByRole('button', { name: 'Revert' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Revert' }).click()

  await expect.poll(() => reverted).toEqual([testId(1)])
  await expect.element(screen.getByText('Unpublished changes reverted')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).not.toBeInTheDocument()
})

// Publish names the revision its review was read on, not the one the page read (ADR 0205); a
// draft changed again while the review is open is refused, and the refusal is said.
test('Publish names the revision its review was read on, and a draft changed since is refused and said so', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteAutomationsGetMockHandler(PENDING),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteAutomationsReviewMockHandler({ ...EMPTY_PUBLICATION_REVIEW, revision: 3 }),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      recording(bodies, revisionChanged),
    ),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => bodies).toEqual([{ revision: 3 }])
  await expect.element(screen.getByText('Failed to change automation status')).toBeInTheDocument()
})

test('a refused publish shows the reason', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler(PENDING),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteAutomationsReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      () => siteRefusal(400, { fields: {}, form: 'integration not found' }),
    ),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.element(screen.getByText('Failed to change automation status')).toBeInTheDocument()
  await expect.element(screen.getByText('integration not found')).toBeInTheDocument()
})

// The 30 days to 17 March against the 30 days before: what the report answers when the page names
// no period, the contract's default.
const MONTH: AutomationResults = {
  period: '30d',
  current: {
    entered: 4,
    completed: 1,
    goalReached: 1,
    exited: 1,
    failed: 1,
    from: '2026-02-16',
    to: '2026-03-17',
    contacts: 4,
    skipped: {
      cycle: 6,
      activeEnrollment: 2,
      once: 7,
      cooldown: 10,
      noEnrollmentKey: 12,
      enrollmentCeiling: 3,
      missed: 9,
      sendLocked: 13,
    },
    averageDurationSeconds: 85_050,
    revenue: { reportingCurrency: 'USD', orders: 1, amount: 3500 },
    // The period's texts are still in their Attribution window.
    revenuePerRecipient: {
      reportingCurrency: 'USD',
      amount: 3500,
      trackedMessages: 7,
      value: 500,
      creditClosesAt: '2999-03-22T10:00:00Z',
    },
  },
  previous: {
    entered: 3,
    completed: 1,
    goalReached: 1,
    exited: 1,
    failed: 0,
    from: '2026-01-17',
    to: '2026-02-15',
    contacts: 2,
    skipped: {
      cycle: 3,
      activeEnrollment: 1,
      once: 5,
      cooldown: 4,
      noEnrollmentKey: 8,
      enrollmentCeiling: 1,
      missed: 2,
      sendLocked: 6,
    },
    averageDurationSeconds: 57_600,
    revenue: { reportingCurrency: 'USD', orders: 1, amount: 2500 },
    revenuePerRecipient: {
      reportingCurrency: 'USD',
      amount: 2400,
      trackedMessages: 6,
      value: 400,
      // The previous period ended less than the Attribution window ago.
      creditClosesAt: '2999-02-20T10:00:00Z',
    },
  },
  series: [],
}

// The 7 days to 17 March against the 7 days before.
const WEEK: AutomationResults = {
  period: '7d',
  current: { ...MONTH.current, entered: 9, from: '2026-03-11', to: '2026-03-17' },
  previous: { ...MONTH.previous, entered: 6, from: '2026-03-04', to: '2026-03-10' },
  series: [],
}

// The results the report answers for the period a request names (none: the default).
const RESULTS_BY_PERIOD = new Map<string | null, AutomationResults>([
  [null, MONTH],
  ['7d', WEEK],
])

test('shows what the enrollments did in the period against the period before', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler(PENDING),
    getSiteAutomationReportsGetMockHandler({ ...NO_AUTOMATION_REPORT, results: MONTH }),
    getSiteEnrollmentsListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  // The key figures: an outcome's share is over the 4 enrollments that ended, its change in points.
  // Each change names its direction in text ("increase", "decrease", "no change"), not by colour alone.
  await expect
    .element(screen.getByRole('article', { name: 'Entered' }))
    .toMatchTextContent(/^Entered\+33\.33% increase44 contacts · 62 refused$/)
  await expect
    .element(screen.getByRole('article', { name: 'Goal conversion' }))
    .toMatchTextContent(/^Goal conversion-8\.3 pp decrease25%1 of 4 ended$/)
  await expect
    .element(screen.getByRole('article', { name: 'Exited or failed' }))
    .toMatchTextContent(/^Exited or failed\+16\.7 pp increase50%2 of 4 ended$/)
  await expect
    .element(screen.getByRole('article', { name: 'Revenue in the period' }))
    .toMatchTextContent(/^Revenue in the period\+40% increase\$35\.001 order$/)

  // Every figure in the table, against the 30 days before.
  await expect.element(screen.getByText('Previous 30 days', { exact: true })).toBeVisible()
  const row = (name: string | RegExp) => screen.getByRole('row', { name })
  await expect.element(row('Entered 4 3 +33.33% increase')).toBeVisible()
  await expect.element(row('Contacts 4 2 +100% increase')).toBeVisible()
  await expect
    .element(
      row(
        'Refused at entry See the refused entries 62 93.94% of entry attempts 30 +106.67% increase',
      ),
    )
    .toBeVisible()
  await expect.element(row('Skipped: a cycle 6 3 +100% increase')).toBeVisible()
  await expect.element(row('Skipped: an enrollment was active 2 1 +100% increase')).toBeVisible()
  await expect.element(row('Skipped: enrolled before 7 5 +40% increase')).toBeVisible()
  await expect.element(row('Skipped: within the cooldown 10 4 +150% increase')).toBeVisible()
  await expect.element(row('Skipped: no enrollment key 12 8 +50% increase')).toBeVisible()
  await expect
    .element(row('Skipped: too many enrollments of one contact 3 1 +200% increase'))
    .toBeVisible()
  await expect
    .element(row('Skipped: reached more than 24 hours late 9 2 +350% increase'))
    .toBeVisible()
  await expect
    .element(row('Skipped: the date was set by an agent that may not send 13 6 +116.67% increase'))
    .toBeVisible()
  await expect
    .element(row('Reached goal 1 25% of those that ended 1 · 33.33% 0% no change'))
    .toBeVisible()
  await expect
    .element(row('Exited 1 25% of those that ended 1 · 33.33% 0% no change'))
    .toBeVisible()
  // None failed before, so the change has no share.
  await expect.element(row('Failed 1 25% of those that ended 0 · 0%')).toBeVisible()
  await expect.element(row('Average duration 23h 37m 16h +47.66% increase')).toBeVisible()
  await expect.element(row('Revenue in the period $35.00 $25.00 +40% increase')).toBeVisible()
  // Both periods are still accruing: the current one, and the one before beside it.
  await expect
    .element(row(/^Revenue per recipient by messages sent in the period/))
    .toMatchTextContent(/\$5\.00Still accruing until .*2999\$4\.00Still accruing until .*2999/)
  // The refused entries are a link away.
  await expect
    .element(screen.getByRole('link', { name: 'See the refused entries' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(1)}/skipped-entries`)
})

test('the period picked shows the results of that period', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler(PENDING),
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationReportsGetUrl(':workspaceId', ':automationId'),
      ({ request }) => {
        const results = RESULTS_BY_PERIOD.get(new URL(request.url).searchParams.get('period'))
        return HttpResponse.json({
          ...NO_AUTOMATION_REPORT,
          results: results ?? NO_AUTOMATION_RESULTS,
        })
      },
    ),
    getSiteEnrollmentsListMockHandler(page([])),
  )
  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await expect
    .element(screen.getByRole('row', { name: 'Entered 4 3 +33.33% increase' }))
    .toBeVisible()

  await screen.getByText('7 days', { exact: true }).click()

  await expect.element(screen.getByRole('row', { name: 'Entered 9 6 +50% increase' })).toBeVisible()
  await expect.element(screen.getByText('Previous 7 days', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByText('03/11/2026 – 03/17/2026, against the 7 days before'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: 'Entered 4 3 +33.33% increase' }))
    .not.toBeInTheDocument()
})

test('shows what each send step sent, skipped by reason, has waiting by cause and earned per recipient, by its id across versions, named by the live version', async () => {
  const live = {
    number: 2,
    trigger: {
      kind: 'event' as const,
      selection: { kind: 'customer' as const, action: 'signup' },
      entryPolicy: 'once' as const,
      cooldownHours: 1,
      enrollmentKey: '',
    },
    exitEvents: [],
    goalEvent: null,
    steps: {
      id: stepId(1),
      steps: [
        {
          id: stepId(11),
          type: 'email' as const,
          subject: 'Welcome aboard',
          previewText: '',
          style: DEFAULT_STYLE,
          body: '',
          integrationId: null,
          doc: null,
        },
        { id: stepId(12), type: 'wait' as const, seconds: 60 },
      ],
    },
  }
  const emailFigures = {
    channel: 'email' as const,
    delivered: 0,
    bounced: 0,
    complained: 0,
    captured: 0,
    opens: { value: 0, confidence: 'low' as const },
    machineOpens: { value: 0, confidence: 'low' as const },
    unsubscribed: 0,
  }
  worker.use(
    getSiteAutomationsGetMockHandler({
      ...PENDING,
      live,
      publicationDecision: 'nothingToPublish',
      draft: null,
    }),
    getSiteAutomationReportsGetMockHandler({
      ...NO_AUTOMATION_REPORT,
      steps: [
        {
          stepId: stepId(11),
          figures: { ...emailFigures, clicks: 6 },
          sent: 41,
          unconfirmed: 5,
          skipped: 3,
          skippedByReason: [{ reason: 'suppressed', count: 3 }],
          waitingByCause: [{ cause: 'provider_limit', count: 2 }],
          singleZone: 0,
          revenuePerRecipient: {
            reportingCurrency: 'USD',
            amount: 3100,
            trackedMessages: 41,
            value: 3100 / 41,
            creditClosesAt: null,
          },
        },
        {
          stepId: stepId(13),
          figures: { channel: 'telegram', clicks: 3, unsubscribed: 0 },
          sent: 17,
          unconfirmed: 0,
          skipped: 29,
          skippedByReason: [],
          waitingByCause: [],
          singleZone: 0,
          revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
        },
      ],
      versionSteps: [
        {
          version: 1,
          stepId: stepId(13),
          figures: { channel: 'telegram', clicks: 3, unsubscribed: 0 },
          sent: 17,
          unconfirmed: 0,
          skipped: 29,
          skippedByReason: [],
          waitingByCause: [],
          singleZone: 0,
          revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
        },
        {
          version: 1,
          stepId: stepId(11),
          figures: { ...emailFigures, clicks: 4 },
          sent: 20,
          unconfirmed: 0,
          skipped: 3,
          skippedByReason: [],
          waitingByCause: [],
          singleZone: 0,
          revenuePerRecipient: {
            reportingCurrency: 'USD',
            amount: 1000,
            trackedMessages: 20,
            value: 50,
            creditClosesAt: null,
          },
        },
        {
          version: 2,
          stepId: stepId(11),
          figures: { ...emailFigures, clicks: 2 },
          sent: 21,
          unconfirmed: 2,
          skipped: 0,
          skippedByReason: [],
          waitingByCause: [],
          singleZone: 0,
          revenuePerRecipient: {
            reportingCurrency: 'USD',
            amount: 2100,
            trackedMessages: 21,
            value: 100,
            creditClosesAt: null,
          },
        },
      ],
    }),
    getSiteEnrollmentsListMockHandler(page([])),
    // The live version sends email: the page reads the Workspace's postal address (ADR 0156).
    getSiteWorkspacesListMockHandler([workspace()]),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await screen.getByRole('tab', { name: 'Steps' }).click()
  await expect.element(screen.getByText('Send steps')).toBeVisible()
  const email = screen.getByRole('row', { name: /^1\. Send email: Welcome aboard/ })
  const emailCells = email.getByRole('cell')
  await expect.element(emailCells.nth(0).getByText('Email', { exact: true })).toBeVisible()
  await expect.element(emailCells.nth(1)).toHaveTextContent('41')
  await expect.element(emailCells.nth(2)).toHaveTextContent('5')
  await expect.element(emailCells.nth(3)).toMatchTextContent(/^3\s*Suppressed: 3$/)
  await expect.element(emailCells.nth(4)).toMatchTextContent(/^2\s*Provider limit: 2$/)
  await expect.element(emailCells.nth(5)).toHaveTextContent('$0.76')
  await expect.element(emailCells.nth(6).getByText('Clicks 6', { exact: true })).toBeVisible()

  const removed = screen.getByRole('row', { name: /^Not in the live version/ })
  const removedCells = removed.getByRole('cell')
  await expect.element(removedCells.nth(0).getByText('Telegram', { exact: true })).toBeVisible()
  await expect.element(removedCells.nth(1)).toHaveTextContent('17')
  await expect.element(removedCells.nth(2)).toHaveTextContent('0')
  await expect.element(removedCells.nth(3)).toHaveTextContent('29')
  await expect.element(removedCells.nth(4)).toHaveTextContent('0')
  await expect.element(removedCells.nth(5)).toHaveTextContent('-')
  await expect.element(removedCells.nth(6).getByText('Clicks 3', { exact: true })).toBeVisible()
  await expect
    .element(removedCells.nth(6).getByText('Unsubscribed 0', { exact: true }))
    .toBeVisible()

  // More than one version sent: each version's share is a switch away.
  await screen.getByText('By version', { exact: true }).click()
  const firstVersion = screen.getByRole('row', { name: /^1 1\. Send email: Welcome aboard/ })
  await expect.element(firstVersion.getByText('Clicks 4', { exact: true })).toBeVisible()
  const secondVersion = screen.getByRole('row', { name: /^2 1\. Send email: Welcome aboard/ })
  const versionCells = secondVersion.getByRole('cell')
  await expect.element(versionCells.nth(2)).toHaveTextContent('21')
  await expect.element(versionCells.nth(3)).toHaveTextContent('2')
  await expect.element(versionCells.nth(4)).toHaveTextContent('0')
  await expect.element(versionCells.nth(5)).toHaveTextContent('0')
  await expect.element(versionCells.nth(6)).toHaveTextContent('$1.00')
  await expect.element(versionCells.nth(7).getByText('Clicks 2', { exact: true })).toBeVisible()
})

test('an archived automation is read-only: it offers no edit and no publish', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler({
      id: testId(1),
      name: 'Old referral nudge',
      publicName: null,
      counts: null,
      holdReason: null,
      activityState: 'inactive',
      topicId: null,
      live: null,
      draft: {
        number: 1,
        trigger: {
          kind: 'event' as const,
          selection: { kind: 'system', action: 'contact.created' },
          entryPolicy: 'once' as const,
          cooldownHours: 1,
          enrollmentKey: '',
        },
        exitEvents: [],
        goalEvent: null,
        steps: { id: stepId(1), steps: [] },
      },
      publicationDecision: 'archived',
      archivedAt: TIMESTAMPS.updatedAt,
      revision: 1,
      ...TIMESTAMPS,
    }),
    getSiteAutomationReportsGetMockHandler({
      ...NO_AUTOMATION_REPORT,
      revenue: { reportingCurrency: 'USD', orders: 0, amount: 0 },
    }),
    getSiteEnrollmentsListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await expect.element(screen.getByText('Old referral nudge')).toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).not.toBeInTheDocument()
})

test('shows what each Set field, Notify, Enroll and Record opt-out step did and skipped, every reason in words', async () => {
  const live = {
    number: 1,
    trigger: {
      kind: 'event' as const,
      selection: { kind: 'customer' as const, action: 'signup' },
      entryPolicy: 'once' as const,
      cooldownHours: 1,
      enrollmentKey: '',
    },
    exitEvents: [],
    goalEvent: null,
    steps: {
      id: stepId(1),
      steps: [
        {
          id: stepId(21),
          type: 'set_field' as const,
          field: 'plan',
          value: { kind: 'clear' as const },
        },
        { id: stepId(22), type: 'notify' as const, membershipIds: [], text: 'Hi' },
        { id: stepId(23), type: 'enroll' as const, automationId: testId(6) },
        {
          id: stepId(24),
          type: 'record_opt_out' as const,
          channel: 'sms' as const,
          sendingSource: { kind: 'everything' as const },
        },
      ],
    },
  }
  worker.use(
    getSiteAutomationsGetMockHandler({
      ...PENDING,
      live,
      publicationDecision: 'nothingToPublish',
      draft: null,
    }),
    getSiteAutomationReportsGetMockHandler({
      ...NO_AUTOMATION_REPORT,
      setFieldSteps: [
        {
          stepId: stepId(21),
          done: 40,
          skippedTotal: 6,
          skipped: { noProperty: 1, typeMismatch: 2, noField: 3 },
        },
      ],
      notifySteps: [
        {
          stepId: stepId(22),
          done: 9,
          skippedTotal: 10,
          skipped: { noMembers: 1, notifyCap: 2, noSystemSender: 3, renderFailed: 4 },
        },
      ],
      enrollSteps: [
        {
          stepId: stepId(23),
          done: 7,
          skippedTotal: 36,
          skipped: {
            noEnrollmentKey: 1,
            cycle: 2,
            activeEnrollment: 3,
            once: 4,
            cooldown: 5,
            enrollmentCeiling: 6,
            inactiveTarget: 7,
            dateTrigger: 8,
          },
        },
      ],
      optOutSteps: [
        { stepId: stepId(24), done: 3, skippedTotal: 4, skipped: { noDestination: 4 } },
      ],
    }),
    getSiteEnrollmentsListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await screen.getByRole('tab', { name: 'Steps' }).click()
  await expect.element(screen.getByText('Steps that send nothing')).toBeVisible()
  const field = screen.getByRole('row', { name: /^1\. Set a field/ }).getByRole('cell')
  await expect.element(field.nth(1)).toHaveTextContent('40')
  await expect
    .element(field.nth(2))
    .toMatchTextContent(
      /^6\s*The event lacked the property: 1\s*The field's type does not read the value: 2\s*The field is gone or its type changed: 3$/,
    )
  const notify = screen.getByRole('row', { name: /^2\. Notify the team/ }).getByRole('cell')
  await expect.element(notify.nth(1)).toHaveTextContent('9')
  await expect
    .element(notify.nth(2))
    .toMatchTextContent(
      /^10\s*Every member named has left the workspace: 1\s*The hourly cap of notices was reached: 2\s*No outbound mail to send the notice from: 3\s*The text could not be rendered with the contact's data: 4$/,
    )
  const enroll = screen.getByRole('row', { name: /^3\. Enroll in an automation/ }).getByRole('cell')
  await expect.element(enroll.nth(1)).toHaveTextContent('7')
  await expect
    .element(enroll.nth(2))
    .toMatchTextContent(
      /^36\s*The event lacked the enrollment key: 1\s*Caused by this automation: 2\s*An enrollment was active: 3\s*Enrolled before: 4\s*Within the cooldown: 5\s*Too many enrollments of one contact: 6\s*The target is inactive or archived: 7\s*The target starts on a date, so no entry was made: 8$/,
    )
  const optOut = screen.getByRole('row', { name: /^4\. Record opt-out/ }).getByRole('cell')
  await expect.element(optOut.nth(1)).toHaveTextContent('3')
  await expect.element(optOut.nth(2)).toMatchTextContent(/^4\s*No address on the channel: 4$/)
})

// A live version whose only email Step is in the `otherwise` path of a Branch.
const NESTED_LIVE: AutomationVersion = {
  number: 2,
  trigger: {
    kind: 'event',
    selection: { kind: 'customer' as const, action: 'signup' },
    entryPolicy: 'once',
    cooldownHours: 1,
    enrollmentKey: '',
  },
  exitEvents: [],
  goalEvent: null,
  steps: {
    id: stepId(1),
    steps: [
      {
        id: stepId(11),
        type: 'branch',
        paths: [],
        otherwise: {
          id: stepId(12),
          steps: [
            {
              id: stepId(13),
              type: 'email',
              subject: 'Inside the fork',
              previewText: '',
              style: DEFAULT_STYLE,
              body: '',
              integrationId: null,
              doc: null,
            },
          ],
        },
      },
    ],
  },
}

test('the live version lists its Steps inside forks, and the report names them', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler({
      ...PENDING,
      live: NESTED_LIVE,
      publicationDecision: 'nothingToPublish',
      draft: null,
    }),
    getSiteAutomationReportsGetMockHandler({
      ...NO_AUTOMATION_REPORT,
      steps: [
        {
          stepId: stepId(13),
          figures: {
            channel: 'email',
            delivered: 0,
            bounced: 0,
            complained: 0,
            captured: 0,
            clicks: 0,
            opens: { value: 0, confidence: 'low' },
            machineOpens: { value: 0, confidence: 'low' },
            unsubscribed: 0,
          },
          sent: 4,
          unconfirmed: 0,
          skipped: 0,
          skippedByReason: [],
          waitingByCause: [],
          singleZone: 0,
          revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
        },
      ],
    }),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteWorkspacesListMockHandler([workspace()]),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await screen.getByRole('tab', { name: 'Steps' }).click()
  await expect
    .element(screen.getByRole('row', { name: /^2\. Send email: Inside the fork/ }))
    .toBeVisible()
  await expect.element(screen.getByText('Not in the live version')).not.toBeInTheDocument()

  await screen.getByRole('tab', { name: 'Live version' }).click()
  const live = screen.getByRole('tabpanel', { name: 'Live version' })
  await expect.element(live.getByText('Send email: Inside the fork')).toBeVisible()
})

test('an email Step inside a fork shows the missing postal address', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler({
      ...PENDING,
      live: NESTED_LIVE,
      publicationDecision: 'nothingToPublish',
      draft: null,
    }),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteWorkspacesListMockHandler([workspace({ postalAddress: null })]),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await expect.element(screen.getByText(/This workspace has no postal address/)).toBeVisible()
})

// Someone saves after the page loaded: the dialog shows the Steps and warnings of the draft Publish
// arms, not the ones the page cached.
test('Publish shows the Content checks of the draft saved since the page loaded', async () => {
  const missingAlt = {
    code: 'missing_alt' as const,
    message: 'Image has no alt text',
    element: '<img src="https://cdn.example.com/hero.png">',
  }
  const saved: SiteAutomationResource = {
    ...PENDING,
    revision: 2,
    publicationDecision: 'publish',
    draft: {
      ...NESTED_LIVE,
      steps: {
        id: stepId(1),
        steps: [
          {
            id: stepId(11),
            type: 'email',
            subject: 'Saved meanwhile',
            previewText: '',
            style: DEFAULT_STYLE,
            body: '<img src="https://cdn.example.com/hero.png">',
            integrationId: null,
            doc: null,
          },
        ],
      },
    },
    warnings: [{ stepId: stepId(11), warnings: [missingAlt] }],
  }
  let current = PENDING
  worker.use(
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(current),
    ),
    getSiteAutomationReportsGetMockHandler(NO_AUTOMATION_REPORT),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteWorkspacesListMockHandler([workspace()]),
    getSiteAutomationsReviewMockHandler({ ...EMPTY_PUBLICATION_REVIEW, revision: 2 }),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await expect.element(screen.getByText('Welcome series')).toBeVisible()
  current = saved
  await screen.getByRole('button', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: PUBLISH_DIALOG })
  await expect.element(dialog.getByText('Send email: Saved meanwhile')).toBeVisible()
  await expect.element(dialog.getByText('Image has no alt text')).toBeVisible()
})
