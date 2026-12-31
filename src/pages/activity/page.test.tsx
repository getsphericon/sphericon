import { expect, test } from 'vitest'

import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, page } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { startOfDay } from '../../utils/datetime.ts'
import { ActivityPage } from './page.tsx'

const mount = routeMount(activityRoute, { workspaceId: '101' })

const noActions = () => getSiteEventsActionsMockHandler(eventActions())

test('a period is applied once both of its days are picked', async () => {
  worker.use(noActions(), getSiteEventsListMockHandler(page([])))

  const { screen, router } = await renderWithRouter(
    <ActivityPage />,
    withSearch(mount, {
      occurredAfter: startOfDay('2026-03-01'),
      occurredBefore: startOfDay('2026-03-08'),
    }),
  )
  await screen.getByRole('button', { name: /^Period/ }).click()
  await expectAccessible()
  await screen.getByRole('button', { name: '10 March 2026' }).click()
  expect(router.state.location.search).toEqual({
    occurredAfter: startOfDay('2026-03-01'),
    occurredBefore: startOfDay('2026-03-08'),
  })
  await screen.getByRole('button', { name: '12 March 2026' }).click()

  await expect
    .poll(() => router.state.location.search)
    .toEqual({
      occurredAfter: startOfDay('2026-03-10'),
      occurredBefore: startOfDay('2026-03-13'),
    })
})
