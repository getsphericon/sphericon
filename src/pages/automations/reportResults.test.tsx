import { expect, test } from 'vitest'

import type { AutomationReport, AutomationSplitFigures } from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationsGetMockHandler,
  getSiteAutomationReportsGetMockHandler,
  getSiteEnrollmentsListMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  liveAutomation,
  NO_AUTOMATION_REPORT,
  NO_REVENUE_PER_RECIPIENT,
  page,
  stepId,
  testId,
  workspace,
} from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { AutomationReportPage } from './report.tsx'

// The Results of an Automation's report (ADR 0404).

const MOUNT = routeMount(automationsReportRoute, {
  workspaceId: '101',
  automationId: testId(1),
})

function result(id: number, name: string, count: number) {
  return { resultId: testId(id), name, count, rate: 0.5, counting: null }
}

function total(id: number, name: string, count: number) {
  return {
    ...result(id, name, count),
    afterEnd: 2,
    channels: [{ channel: 'sms' as const, count, rate: 0.5, counting: null }],
  }
}

const REPORT: AutomationReport = {
  ...NO_AUTOMATION_REPORT,
  channels: [{ channel: 'sms', delivered: 4, undelivered: 0, clicks: 2, unsubscribed: 0 }],
  steps: [
    {
      stepId: stepId(1),
      figures: { channel: 'sms', delivered: 4, undelivered: 0, clicks: 2, unsubscribed: 0 },
      sent: 4,
      clicked: 1,
      workspaceResults: [result(1, 'Demo booked', 3), result(2, 'Trial started', 7)],
      unconfirmed: 0,
      skipped: 0,
      skippedByReason: [],
      waitingByCause: [],
      singleZone: 0,
      revenuePerRecipient: { ...NO_REVENUE_PER_RECIPIENT, trackedMessages: 4 },
    },
  ],
  workspaceResults: [total(1, 'Demo booked', 3), total(2, 'Trial started', 7)],
  goalResultId: testId(2),
}

function answers(report: AutomationReport) {
  return [
    getSiteAutomationsGetMockHandler(liveAutomation({ id: testId(1) })),
    getSiteAutomationReportsGetMockHandler(report),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['results:manage'] })]),
  ]
}

test("opens on the Result of the goal and keeps another's choice in the URL", async () => {
  worker.use(...answers(REPORT))

  const { screen, router } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  const card = screen.getByRole('article', { name: 'Trial started after a click' })
  await expect.element(card.getByText('7', { exact: true })).toBeVisible()
  await expect.element(card.getByText(/After the enrollment ended: 2/)).toBeVisible()
  await expect
    .element(screen.getByRole('article', { name: 'Goal conversion' }))
    .not.toBeInTheDocument()
  await expectAccessible()

  await screen.getByRole('combobox', { name: 'Result' }).click()
  await screen.getByRole('option', { name: 'Demo booked' }).click()

  await expect
    .element(screen.getByRole('article', { name: 'Demo booked after a click' }))
    .toBeVisible()
  expect(router.state.location.search).toMatchObject({ result: testId(1) })

  await screen.getByRole('tab', { name: 'Steps' }).click()
  await expect
    .element(screen.getByRole('table').getByText('Demo booked after a click'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('cell', { name: /^1\s*25% of tracked messages$/ }))
    .toBeVisible()
  await screen.getByRole('tab', { name: 'Engagement · all time' }).click()
  await expect
    .element(
      screen
        .getByRole('region', { name: 'SMS', exact: true })
        .getByRole('article', { name: 'Demo booked after a click' }),
    )
    .toBeVisible()
})

test('a Result in the URL that the list no longer holds falls back to the first', async () => {
  worker.use(...answers({ ...REPORT, goalResultId: null }))

  const { screen } = await renderWithRouter(
    <AutomationReportPage />,
    withSearch(MOUNT, { result: testId(9) }),
  )

  await expect
    .element(screen.getByRole('article', { name: 'Demo booked after a click' }))
    .toBeVisible()
})

test('with an empty list the report is as before, with an invitation to add a Result', async () => {
  worker.use(...answers(NO_AUTOMATION_REPORT))

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)

  await expect.element(screen.getByRole('article', { name: 'Completed' })).toBeVisible()
  await expect.element(screen.getByText(/Add the first Result/)).toBeVisible()
  await expect.element(screen.getByRole('combobox', { name: 'Result' })).not.toBeInTheDocument()
})

// A Split compares its paths on the picked Result (ADR 0404): each path's count and share, and the
// difference from the first with its interval, with no verdict.

function splitResult(id: number, name: string, [first, second]: [number, number]) {
  const control = { pathId: stepId(4), count: 40, successes: first, value: first / 40 }
  const path = { pathId: stepId(5), count: 40, successes: second, value: second / 40 }
  return {
    resultId: testId(id),
    name,
    paths: [
      { pathId: stepId(4), conversions: first },
      { pathId: stepId(5), conversions: second },
    ],
    // The interval leaves zero out.
    comparisons: [
      { control, path, difference: path.value - control.value, lower: 0.01, upper: 0.6 },
    ],
  }
}

function split(
  version: number,
  results: AutomationSplitFigures['workspaceResults'],
): AutomationSplitFigures {
  return {
    stepId: stepId(3),
    version,
    conversionWindowDays: 7,
    paths: [
      { pathId: stepId(4), enrollments: 50, counted: 40 },
      { pathId: stepId(5), enrollments: 50, counted: 40 },
    ],
    comparisons: [],
    absent: [],
    workspaceResults: results,
  }
}

const SPLIT_REPORT: AutomationReport = {
  ...REPORT,
  splits: [
    split(2, [splitResult(1, 'Demo booked', [2, 20]), splitResult(2, 'Trial started', [4, 6])]),
  ],
}

const EARLIER_REPORT: AutomationReport = {
  ...REPORT,
  splits: [
    split(1, [splitResult(1, 'Demo booked', [8, 30]), splitResult(2, 'Trial started', [1, 3])]),
  ],
}

test('a Split shows the picked Result with its interval and no verdict, in each version', async () => {
  const reports = new Map([
    [null, SPLIT_REPORT],
    ['1', EARLIER_REPORT],
  ])
  const automation = liveAutomation({ id: testId(1) })
  worker.use(
    getSiteAutomationsGetMockHandler({
      ...automation,
      live: automation.live && { ...automation.live, number: 2 },
    }),
    getSiteAutomationReportsGetMockHandler(({ request }) =>
      answerOf(reports, new URL(request.url).searchParams.get('version')),
    ),
    getSiteEnrollmentsListMockHandler(page([])),
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['results:manage'] })]),
  )

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await screen.getByRole('tab', { name: 'Splits' }).click()

  const trial = screen.getByRole('table', { name: 'Trial started' })
  await expect
    .element(trial.getByRole('row', { name: /Path 1[^\n\r4\u2028\u2029]*4.*10%/ }))
    .toBeVisible()
  await expect
    .element(trial.getByRole('row', { name: /Path 2[^\n\r6\u2028\u2029]*6.*15%.*5 points/ }))
    .toBeVisible()
  await expect.element(trial.getByRole('img', { name: /interval/ })).toBeVisible()
  await expect.element(trial.getByText('Better', { exact: true })).not.toBeInTheDocument()
  await expect.element(trial.getByText('Worse', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText(/Results are shown without a verdict/)).toBeVisible()
  await expectAccessible()

  await screen.getByRole('combobox', { name: 'Result' }).click()
  await screen.getByRole('option', { name: 'Demo booked' }).click()
  const demo = screen.getByRole('table', { name: 'Demo booked' })
  await expect.element(demo.getByRole('row', { name: /Path 2.*20.*50%/ })).toBeVisible()

  await screen.getByRole('combobox', { name: 'Version' }).click()
  await screen.getByRole('option', { name: 'Version 1' }).click()
  await expect.element(demo.getByRole('row', { name: /Path 2.*30.*75%/ })).toBeVisible()
})

test('with an empty list a Split has no Result table and no word about verdicts', async () => {
  worker.use(...answers({ ...NO_AUTOMATION_REPORT, splits: [split(1, [])] }))

  const { screen } = await renderWithRouter(<AutomationReportPage />, MOUNT)
  await screen.getByRole('tab', { name: 'Splits' }).click()

  await expect.element(screen.getByRole('heading', { name: 'Split 1' })).toBeVisible()
  await expect.element(screen.getByText(/without a verdict/)).not.toBeInTheDocument()
})
