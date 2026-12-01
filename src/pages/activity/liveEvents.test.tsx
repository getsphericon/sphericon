import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { handleSiteLiveEventsList } from '../../generated/site/msw.gen.ts'
import { Route } from '../../routes/workspaces/$workspaceId/live-events.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { LiveEventsPage } from './liveEvents.tsx'

test('looks up a rejected Identify and keeps its payload visible while paused', async () => {
  let lastQuery = ''
  worker.use(
    handleSiteLiveEventsList(({ request }) => {
      lastQuery = new URL(request.url).search
      return HttpResponse.json({
        items: [
          {
            id: testId(1),
            requestId: 'request-one',
            receivedAt: '2026-01-02T00:00:00Z',
            source: 'browser',
            action: 'Identify',
            outcome: 'rejected',
            reason: 'Invalid identity token',
            payload: { visitorId: 'visitor-one' },
            identityTokenPresent: true,
            identityVerification: 'failed',
          },
        ],
        page: 1,
        pageSize: 25,
        totalPages: 1,
        totalItems: 1,
      })
    }),
  )
  const mount = withSearch(routeMount(Route, { workspaceId: 'TestWs01' }), {
    identifier: 'visitor-one',
    source: 'browser',
    outcome: 'rejected',
    action: 'Identify',
  })
  const { screen } = await renderWithRouter(<LiveEventsPage />, mount)
  await expect.element(screen.getByText('Invalid identity token')).toBeVisible()
  await expectAccessible()
  const query = new URLSearchParams(lastQuery)
  expect(Object.fromEntries(query)).toMatchObject({
    identifier: 'visitor-one',
    source: 'browser',
    outcome: 'rejected',
    action: 'Identify',
  })
  await screen.getByText('Invalid identity token').click()
  await expect.element(screen.getByText('request-one', { exact: false })).toBeVisible()
  const live = screen.getByRole('switch')
  live.element().focus()
  await userEvent.keyboard(' ')
  await expect.element(live).not.toBeChecked()
  await expect.element(screen.getByText('"visitorId"', { exact: false })).toBeVisible()
  await userEvent.keyboard(' ')
  await expect.element(live).toBeChecked()
})
