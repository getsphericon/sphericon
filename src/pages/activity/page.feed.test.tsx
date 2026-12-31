import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import type { SiteEventResource } from '../../generated/site-orval/models.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteEventsListUrl } from '../../generated/site-orval/site-events/site-events.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, page, siteEvent, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ActivityPage } from './page.tsx'

const WORKSPACE_ID = '101'
const mount = routeMount(activityRoute, { workspaceId: WORKSPACE_ID })

const event = (n: number, over: Partial<SiteEventResource> = {}) =>
  siteEvent({ id: testId(n), subjectId: `anon:${n}`, ...over })

test('a redacted System event shows its Channel and only retained details', async () => {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions([])),
    getSiteEventsListMockHandler(
      page([
        event(1, {
          action: 'message.clicked',
          channel: 'email',
          system: {
            action: 'message.clicked',
            channel: 'email',
            properties: { channel: 'email', machine: false, sendingDomain: 'example.com' },
            redacted: true,
          },
          properties: { legacyField: 'Unretained detail' },
        }),
      ]),
    ),
  )
  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('Personal properties were erased.')).toBeVisible()
  await expect.element(screen.getByText(/example\.com/)).toBeVisible()
  await expect.element(screen.getByText(/Unretained detail/)).not.toBeInTheDocument()
  await expectAccessible()
})

test('live mode refetches the feed at its interval until it is switched off', async () => {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'] })
  try {
    // Each read of the feed brings the next event, so a refetch shows as a new row.
    const reads: number[] = []
    worker.use(
      getSiteEventsActionsMockHandler(eventActions()),
      http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), () => {
        const served = reads.length + 1
        reads.push(served)
        return HttpResponse.json(page([event(served)]))
      }),
    )
    const { screen } = await renderWithRouter(<ActivityPage />, mount)
    await expect.element(screen.getByText('anon:1')).toBeVisible()

    await vi.advanceTimersByTimeAsync(5000)
    await expect.element(screen.getByText('anon:2')).toBeVisible()

    const live = screen.getByRole('switch', { name: 'Live' })
    live.element().focus()
    await userEvent.keyboard(' ')
    await expect.element(live).not.toBeChecked()
    const paused = [...reads]
    await vi.advanceTimersByTimeAsync(15_000)
    expect(reads).toEqual(paused)
  } finally {
    vi.useRealTimers()
  }
})
