import { expect, test } from 'vitest'

import type { AutomationReport } from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationsGetMockHandler,
  getSiteAutomationReportsGetMockHandler,
  getSiteEnrollmentsListMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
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
