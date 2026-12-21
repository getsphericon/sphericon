import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteAutomationsGetMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteBroadcastsGetMockHandler } from '../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import { getSiteEventsActionsMockHandler } from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteEventsListUrl } from '../../generated/site-orval/site-events/site-events.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  broadcastSummary,
  eventActions,
  liveAutomation,
  page,
  testId,
} from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ActivityPage } from './page.tsx'

const mount = routeMount(activityRoute, { workspaceId: '101' })
const BROADCAST_ID = testId(5)
const AUTOMATION_ID = testId(6)

interface Query {
  action: string | null
  broadcastId: string | null
  automationId: string | null
}

// The feed of a send: the Broadcast and the Automation its filters name, and the queries the feed
// was asked, an empty page each, as the Events of an erased Contact leave it.
function serveSend(queries: Query[]) {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['email.unsubscribed'])),
    getSiteBroadcastsGetMockHandler(broadcastSummary({ id: BROADCAST_ID, name: 'Spring sale' })),
    getSiteAutomationsGetMockHandler(liveAutomation({ id: AUTOMATION_ID })),
    http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), ({ request }) => {
      const params = new URL(request.url).searchParams
      queries.push({
        action: params.get('action'),
        broadcastId: params.get('broadcastId'),
        automationId: params.get('automationId'),
      })
      return HttpResponse.json(page([]))
    }),
  )
}

test('a Broadcast in the URL filters the feed with the action and shows as an active filter by its name', async () => {
  const queries: Query[] = []
  serveSend(queries)
  const { screen, router } = await renderWithRouter(
    <ActivityPage />,
    withSearch(mount, { action: 'email.unsubscribed', broadcastId: BROADCAST_ID }),
  )

  await expect
    .poll(() => queries.at(-1))
    .toEqual({ action: 'email.unsubscribed', broadcastId: BROADCAST_ID, automationId: null })
  await expect.element(screen.getByText('Broadcast: Spring sale')).toBeVisible()
  // No row is not "no events yet": the filter found none, and it can be cleared.
  await expect.element(screen.getByText('No matching records')).toBeVisible()
  await expectAccessible()

  await screen.getByRole('button', { name: 'Remove Broadcast: Spring sale' }).click()

  await expect.poll(() => router.state.location.search).toEqual({ action: 'email.unsubscribed' })
})

test('an Automation in the URL filters the feed and shows as an active filter by its name', async () => {
  const queries: Query[] = []
  serveSend(queries)
  const { screen, router } = await renderWithRouter(
    <ActivityPage />,
    withSearch(mount, { automationId: AUTOMATION_ID }),
  )

  await expect
    .poll(() => queries.at(-1))
    .toEqual({ action: null, broadcastId: null, automationId: AUTOMATION_ID })
  await expect.element(screen.getByText('Automation: Welcome series')).toBeVisible()

  await screen.getByRole('button', { name: 'Remove Automation: Welcome series' }).click()

  await expect.poll(() => router.state.location.search).toEqual({})
})
