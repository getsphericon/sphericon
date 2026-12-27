import { expect, test } from 'vitest'

import {
  getSiteAutomationsGetMockHandler,
  getSiteEnrollmentsGetMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteUserGetMeQueryKey } from '../../generated/site-orval/site-user/site-user.ts'
import { Route as enrollmentRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/enrollments/$enrollmentId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { liveAutomation, siteUser, stepId, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { EnrollmentPage } from './Enrollment.tsx'

const MOUNT = routeMount(enrollmentRoute, {
  workspaceId: '101',
  automationId: testId(1),
  enrollmentId: testId(6),
})

// What an Enrollment waits until, a wait's or a retried send's, names the zone it is written in
// (docs/standards/ui.md, "Timestamps").
test("names the User's zone beside what the Enrollment is waiting until", async () => {
  worker.use(
    getSiteAutomationsGetMockHandler(liveAutomation({ id: testId(1) })),
    getSiteEnrollmentsGetMockHandler({
      id: testId(6),
      automationId: testId(1),
      contactId: testId(42),
      progressState: 'active',
      ordinal: 1,
      timeline: [
        {
          stepId: stepId(1),
          kind: 'wait',
          reachedAt: '2026-03-19T09:30:00Z',
          dueAt: '2026-03-20T09:30:00Z',
        },
        {
          stepId: stepId(2),
          kind: 'email',
          reachedAt: '2026-03-20T09:30:00Z',
          retryAt: '2026-03-21T09:30:00Z',
        },
      ],
      awaited: [],
      http: [],
      ...TIMESTAMPS,
    }),
  )

  const { screen, queryClient } = await renderWithRouter(<EnrollmentPage />, MOUNT)
  queryClient.setQueryData(getSiteUserGetMeQueryKey(), siteUser({ timezone: 'Asia/Kathmandu' }))

  await expect
    .element(screen.getByText('Waiting until 03/20/2026 3:15:00 PM Asia/Kathmandu'))
    .toBeVisible()
  await expect
    .element(screen.getByText('Waiting until 03/21/2026 3:15:00 PM Asia/Kathmandu'))
    .toBeVisible()
  await expectAccessible()
})

test('words why the Enrollment skipped a Step', async () => {
  worker.use(
    getSiteAutomationsGetMockHandler(liveAutomation({ id: testId(1) })),
    getSiteEnrollmentsGetMockHandler({
      id: testId(6),
      automationId: testId(1),
      contactId: testId(42),
      progressState: 'active',
      ordinal: 1,
      timeline: [
        {
          stepId: stepId(1),
          kind: 'email',
          reachedAt: '2026-03-19T09:30:00Z',
          outcome: 'skipped',
          skipReason: 'no_confirmation',
        },
        {
          stepId: stepId(2),
          kind: 'set_field',
          reachedAt: '2026-03-19T09:30:00Z',
          outcome: 'skipped',
          skipReason: 'no_property',
        },
      ],
      awaited: [],
      http: [],
      ...TIMESTAMPS,
    }),
  )

  const { screen } = await renderWithRouter(<EnrollmentPage />, MOUNT)

  await expect.element(screen.getByText('skipped · Not confirmed')).toBeVisible()
  await expect.element(screen.getByText('skipped · The event lacked the property')).toBeVisible()
})
