import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteAutomationResource,
  AutomationResults,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationsGetMockHandler,
  getSiteAutomationReportsGetMockHandler,
  getSiteEnrollmentsListMockHandler,
  getSiteAutomationsReviewMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationsGetUrl,
  getSiteAutomationReportsGetUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  NO_AUTOMATION_REPORT,
  EMPTY_PUBLICATION_REVIEW,
  page,
  stepId,
  testId,
  TIMESTAMPS,
  workspace,
  DEFAULT_STYLE,
  eventTrigger,
} from '../../test/payloads.ts'
import { pickRange } from '../../test/pickPeriod.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { AutomationReportPage } from './report.tsx'

const MOUNT = routeMount(automationsReportRoute, {
  workspaceId: '101',
  automationId: testId(1),
})

// An active Automation with a draft above its live version (ADR 0065).
const PENDING: SiteAutomationResource = {
  archivedAt: null,
  id: testId(1),
  name: 'Welcome series',
  publicName: 'Welcome messages',
  counts: null,
  holdReason: null,
  templateHold: null,
  activityState: 'active',
  topicId: null,
  live: {
    number: 1,
    trigger: eventTrigger('signup'),
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps: [] },
  },
  publicationDecision: 'publish',
  draft: {
    number: 2,
    trigger: eventTrigger('signup'),
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps: [{ id: stepId(11), type: 'wait', seconds: 60 }] },
  },
  revision: 1,
  ...TIMESTAMPS,
}

const PUBLISH_DIALOG = 'Publish this automation?'

// The 30 days to 17 March against the 30 days before: what the report answers for the period
// the page opens with.
const MONTH: AutomationResults = {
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
    revenue: { reportingCurrency: 'USD', orders: 1, amount: '35.00' },
    // The period's texts are still in their Attribution window.
    revenuePerRecipient: {
      reportingCurrency: 'USD',
      amount: '35.00',
      trackedMessages: 7,
      value: 5,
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
    revenue: { reportingCurrency: 'USD', orders: 1, amount: '25.00' },
    revenuePerRecipient: {
      reportingCurrency: 'USD',
      amount: '24.00',
      trackedMessages: 6,
      value: 4,
      // The previous period ended less than the Attribution window ago.
      creditClosesAt: '2999-02-20T10:00:00Z',
    },
  },
  series: [],
}

// The 7 days to 17 March against the 7 days before.
const WEEK: AutomationResults = {
  current: { ...MONTH.current, entered: 9, from: '2026-03-11', to: '2026-03-17' },
  previous: { ...MONTH.previous, entered: 6, from: '2026-03-04', to: '2026-03-10' },
  series: [],
}

test('shows what the enrollments did in the period against the period before', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler(PENDING),
    getSiteAutomationReportsGetMockHandler({ ...NO_AUTOMATION_REPORT, results: MONTH }),
    getSiteEnrollmentsListMockHandler(page([])),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  // An outcome's share is over the 4 enrollments that ended, its change in points.
  await expect
    .element(screen.getByRole('article', { name: 'Goal conversion' }))
    .toMatchTextContent(/-8\.3 pp .*25%1 of 4 ended/)
  await expect
    .element(screen.getByRole('article', { name: 'Exited or failed' }))
    .toMatchTextContent(/\+16\.7 pp .*50%2 of 4 ended/)
  // The refused entries are the sum of every reason, over the attempts: those and the 4 entered.
  await expect
    .element(screen.getByRole('row', { name: /^Refused at entry .*62 93\.94% .*30 \+106\.67%/ }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /^Exited 1 25% .*1 · 33\.33%/ }))
    .toBeVisible()
  await expectAccessible()
})

test('a period the server refuses keeps the control that picks another', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler(PENDING),
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationReportsGetUrl(':workspaceId', ':automationId'),
      ({ request }) =>
        answerOf(
          new Map([
            ['30d', () => siteRefusal(400, { fields: {}, form: 'The period ends after today' })],
            ['7d', () => HttpResponse.json({ ...NO_AUTOMATION_REPORT, results: WEEK })],
          ]),
          new URL(request.url).searchParams.get('range'),
        )(),
    ),
    getSiteEnrollmentsListMockHandler(page([])),
  )
  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await expect.element(screen.getByRole('alert')).toBeVisible()

  await pickRange('Last 7 days')

  await expect.element(screen.getByRole('row', { name: 'Entered 9 6 +50% increase' })).toBeVisible()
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
    draft: PENDING.draft && {
      ...PENDING.draft,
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
  await expect.element(screen.getByRole('heading', { name: 'Welcome series' })).toBeVisible()
  current = saved
  await screen.getByRole('button', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: PUBLISH_DIALOG })
  await expect.element(dialog.getByText('Send email: Saved meanwhile')).toBeVisible()
  await expect.element(dialog.getByText('Image has no alt text')).toBeVisible()
})
