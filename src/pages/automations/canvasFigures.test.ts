import { expect, test } from 'vitest'

import type { PathComparison } from '../../generated/site-orval/models.ts'
import {
  NO_AUTOMATION_REPORT,
  NO_REVENUE_PER_RECIPIENT,
  stepId,
  testId,
} from '../../test/payloads.ts'
import { canvasFigures } from './canvasFigures.ts'

// The report lists only what something went through, and in its own order: a node finds its figures
// by its id, and one the report leaves out has zero.

test('a send Step has what it sent and skipped by its id, and zero when the report leaves it out', () => {
  const figures = canvasFigures({
    ...NO_AUTOMATION_REPORT,
    steps: [
      {
        clicked: 0,
        workspaceResults: [],
        stepId: stepId(15),
        figures: { channel: 'sms', delivered: 0, undelivered: 0, clicks: 0, unsubscribed: 0 },
        sent: 1204,
        unconfirmed: 0,
        skipped: 12,
        skippedByReason: [],
        waitingByCause: [],
        singleZone: 0,
        revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
      },
    ],
  })

  expect(figures.step(stepId(15), 'sms')).toMatchObject({ sent: 1204, skipped: 12 })
  expect(figures.step(stepId(14), 'email')).toEqual({ sent: 0, skipped: 0 })
})

test('a path has the Enrollments that took it by its fork and its own id, and zero when none did', () => {
  const figures = canvasFigures({
    ...NO_AUTOMATION_REPORT,
    paths: [
      { stepId: stepId(30), pathId: stepId(32), enrollments: 40, goalReached: 4 },
      { stepId: stepId(20), pathId: stepId(21), enrollments: 120, goalReached: 30 },
    ],
  })

  expect(figures.path(stepId(20), stepId(21))).toEqual({
    enrollments: 120,
    goalReached: 30,
    comparison: null,
  })
  expect(figures.path(stepId(30), stepId(32))).toMatchObject({ enrollments: 40, goalReached: 4 })
  expect(figures.path(stepId(20), stepId(22))).toEqual({
    enrollments: 0,
    goalReached: 0,
    comparison: null,
  })
})

test("a Split's path is compared by its goal, whatever its Results show", () => {
  const first = { pathId: stepId(41), count: 200, successes: 60, value: 0.3 }
  const second = { pathId: stepId(42), count: 200, successes: 20, value: 0.1 }
  const onGoal: PathComparison = {
    figure: 'goal_rate',
    control: first,
    path: second,
    difference: -0.2,
    lower: -0.3,
    upper: -0.1,
    status: 'significant',
    direction: 'worse',
  }
  // Worse on the goal, and above the first path on a Result.
  const figures = canvasFigures({
    ...NO_AUTOMATION_REPORT,
    splits: [
      {
        stepId: stepId(40),
        version: 1,
        conversionWindowDays: 7,
        paths: [
          { pathId: stepId(41), enrollments: 200, counted: 200, conversions: 60 },
          { pathId: stepId(42), enrollments: 200, counted: 200, conversions: 20 },
        ],
        comparisons: [onGoal],
        absent: [],
        workspaceResults: [
          {
            resultId: testId(1),
            name: 'Trial started',
            paths: [
              { pathId: stepId(41), conversions: 20 },
              { pathId: stepId(42), conversions: 100 },
            ],
            comparisons: [
              {
                control: { ...first, successes: 20, value: 0.1 },
                path: { ...second, successes: 100, value: 0.5 },
                difference: 0.4,
                lower: 0.3,
                upper: 0.5,
              },
            ],
          },
        ],
      },
    ],
  })

  expect(figures.path(stepId(40), stepId(41)).comparison).toBeNull()
  expect(figures.path(stepId(40), stepId(42)).comparison).toEqual(onGoal)
})

test('a Step that sends nothing has what it did and skipped by its id, of every such kind', () => {
  const figures = canvasFigures({
    ...NO_AUTOMATION_REPORT,
    setFieldSteps: [
      {
        stepId: stepId(30),
        done: 1204,
        skippedTotal: 12,
        skipped: { noProperty: 12, typeMismatch: 0, noField: 0 },
      },
    ],
    notifySteps: [
      {
        stepId: stepId(32),
        done: 5,
        skippedTotal: 2,
        skipped: { noMembers: 0, notifyCap: 2, noSystemSender: 0, renderFailed: 0 },
      },
    ],
    optOutSteps: [{ stepId: stepId(33), done: 3, skippedTotal: 4, skipped: { noDestination: 4 } }],
  })

  expect(figures.effect(stepId(30))).toEqual({ done: 1204, skipped: 12 })
  expect(figures.effect(stepId(32))).toEqual({ done: 5, skipped: 2 })
  expect(figures.effect(stepId(33))).toEqual({ done: 3, skipped: 4 })
  expect(figures.effect(stepId(31))).toEqual({ done: 0, skipped: 0 })
})
