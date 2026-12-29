import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteEventsListUrl } from '../../generated/site-orval/site-events/site-events.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, page, siteEvent, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { formatDateTime, formatDay, startOfDay } from '../../utils/datetime.ts'
import { ActivityPage } from './page.tsx'

const mount = routeMount(activityRoute, { workspaceId: '101' })

const noActions = () => getSiteEventsActionsMockHandler(eventActions())

const eventsPage = () =>
  getSiteEventsListMockHandler(
    page([
      siteEvent({
        contactId: testId(8),
        id: testId(2),
        subjectId: 'user:bob@example.com',
        email: 'bob@example.com',
        action: 'purchase',
        properties: { plan: 'pro', amount: 42 },
      }),
    ]),
  )

test('renders the event feed with a live toggle and action filter', async () => {
  worker.use(noActions(), eventsPage())

  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('purchase')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open contact profile' }))
    .toHaveAttribute('href', `/workspaces/101/contacts/${testId(8)}/events`)
  // Live mode is on by default.
  await expect.element(screen.getByLabelText('Live')).toBeChecked()
  await screen.getByRole('button', { name: 'Action', exact: true }).click()
  await expect.element(screen.getByRole('textbox', { name: 'Search' })).toBeInTheDocument()
})

test('shows when each event happened, and in the expanded row when it was recorded', async () => {
  worker.use(
    noActions(),
    getSiteEventsListMockHandler(
      page([
        siteEvent({
          action: 'purchase',
          occurredAt: '2026-01-02T12:00:00Z',
          createdAt: '2026-03-04T12:00:00Z',
        }),
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  const time = screen.getByRole('row', { name: /purchase/ }).getByRole('time')
  await expect.element(time).toHaveAttribute('datetime', '2026-01-02T12:00:00Z')
  await screen.getByText('purchase').click()
  await expect
    .poll(() => screen.getByText('Occurred at').element().parentElement?.textContent)
    .toContain(formatDateTime('2026-01-02T12:00:00Z', 'en'))
  await expect
    .poll(() => screen.getByText('Recorded at').element().parentElement?.textContent)
    .toContain(formatDateTime('2026-03-04T12:00:00Z', 'en'))
})

test('expands a row to reveal the full event properties', async () => {
  worker.use(noActions(), eventsPage())

  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await screen.getByText('purchase').click()

  await expect.element(screen.getByText('user:bob@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('"pro"', { exact: true })).toBeInTheDocument()
})

test('says an email event of a send through a Test inbox was captured, not delivered', async () => {
  worker.use(
    noActions(),
    getSiteEventsListMockHandler(
      page([
        siteEvent({
          id: testId(3),
          subjectId: 'user:cy@example.com',
          email: 'cy@example.com',
          action: 'message.delivered',
          channel: 'email',
          properties: { captured: true },
          occurredAt: '2026-01-03T00:00:00Z',
          createdAt: '2026-01-03T00:00:00Z',
        }),
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Message delivered')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open contact profile' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText('Captured, not delivered')).toBeInTheDocument()
})

test('the period in the URL search filters the feed and shows on its control', async () => {
  const occurredAfter = startOfDay('2026-03-01')
  const occurredBefore = startOfDay('2026-03-08')
  const requested: { occurredAfter: string | null; occurredBefore: string | null }[] = []
  worker.use(
    noActions(),
    http.get<{ workspaceId: string }>(getSiteEventsListUrl(':workspaceId'), ({ request }) => {
      const params = new URL(request.url).searchParams
      requested.push({
        occurredAfter: params.get('occurredAfter'),
        occurredBefore: params.get('occurredBefore'),
      })
      return HttpResponse.json(page([]))
    }),
  )

  const { screen } = await renderWithRouter(
    <ActivityPage />,
    withSearch(mount, { occurredAfter, occurredBefore }),
  )

  await expect
    .element(screen.getByRole('button', { name: /^Period/ }))
    .toHaveTextContent(`Period${formatDay('2026-03-01', 'en')} – ${formatDay('2026-03-07', 'en')}`)
  await expect.poll(() => requested).toContainEqual({ occurredAfter, occurredBefore })
})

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
