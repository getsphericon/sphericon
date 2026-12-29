import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteMessageResource } from '../../generated/site-orval/models.ts'
import { getSiteMessagesListMockHandler } from '../../generated/site-orval/site-messages/site-messages.msw.ts'
import { getSiteMessagesListUrl } from '../../generated/site-orval/site-messages/site-messages.ts'
import { Route as messagesRoute } from '../../routes/workspaces/$workspaceId/messages/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { formatDateTime, formatDay, startOfDay } from '../../utils/datetime.ts'
import { MessagesListPage } from './list.tsx'

const LIST_ROUTE = routeMount(messagesRoute, { workspaceId: '101' })

const TEXT: SiteMessageResource = {
  id: testId(1),
  kind: 'broadcast',
  channel: 'sms',
  contactId: testId(4),
  destination: '+14155550100',
  subject: null,
  broadcastId: testId(7),
  automationId: null,
  templateId: null,
  deliveryState: 'delivered',
  skippedReason: null,
  error: null,
  captured: false,
  createdAt: '2026-03-04T10:15:00Z',
}
const FAILED: SiteMessageResource = {
  ...TEXT,
  id: testId(2),
  kind: 'automation',
  channel: 'email',
  contactId: null,
  destination: 'bob@example.com',
  subject: 'Your weekly summary',
  broadcastId: null,
  automationId: testId(8),
  deliveryState: 'failed',
  error: 'mailbox full',
  createdAt: '2026-03-05T11:30:00Z',
}
const SKIPPED: SiteMessageResource = {
  ...TEXT,
  id: testId(3),
  kind: 'transactional',
  channel: 'email',
  destination: 'carol@example.com',
  broadcastId: null,
  deliveryState: 'skipped',
  skippedReason: 'suppressed',
  captured: true,
}

const UNADDRESSED: SiteMessageResource = {
  ...SKIPPED,
  id: testId(5),
  contactId: testId(6),
  destination: null,
  skippedReason: 'no_destination',
  captured: false,
}

test('a message without an address still opens its Contact by a link', async () => {
  worker.use(getSiteMessagesListMockHandler(page([UNADDRESSED])))

  const { screen } = await renderWithRouter(<MessagesListPage />, LIST_ROUTE)

  await expect
    .element(screen.getByRole('link', { name: '-', exact: true }))
    .toHaveAttribute('href', `/workspaces/101/contacts/${testId(6)}`)
})

test('lists messages of every kind with who got them, how they ended and why', async () => {
  worker.use(getSiteMessagesListMockHandler(page([TEXT, FAILED, SKIPPED])))

  const { screen } = await renderWithRouter(<MessagesListPage />, LIST_ROUTE)

  await expect
    .element(screen.getByRole('link', { name: '+14155550100' }))
    .toHaveAttribute('href', `/workspaces/101/contacts/${testId(4)}`)
  await expectAccessible()
  await expect
    .element(screen.getByRole('link', { name: 'Broadcast', exact: true }))
    .toHaveAttribute('href', `/workspaces/101/sms-broadcasts/${testId(7)}/report`)
  await expect
    .element(screen.getByRole('link', { name: 'Automation', exact: true }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(8)}/report`)
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('Your weekly summary')).toBeInTheDocument()
  await expect.element(screen.getByText('mailbox full')).toBeInTheDocument()
  await expect.element(screen.getByText('Delivered', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Skipped', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Suppressed', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Captured, not delivered')).toBeInTheDocument()
  await expect.element(screen.getByText(formatDateTime(FAILED.createdAt, 'en'))).toBeInTheDocument()
})

test('every filter in the URL search narrows the list, and each is cleared from it', async () => {
  const createdAfter = startOfDay('2026-03-01')
  const createdBefore = startOfDay('2026-03-08')
  // The list each query answers: the filtered one, the one of the search alone and the whole.
  const lists = new Map([
    [
      new URLSearchParams([
        ['search', 'bob'],
        ['kind', 'automation'],
        ['channel', 'email'],
        ['deliveryState', 'failed'],
        ['createdAfter', createdAfter],
        ['createdBefore', createdBefore],
      ]).toString(),
      page([FAILED]),
    ],
    ['search=bob', page([FAILED])],
    ['', page([TEXT])],
  ])
  worker.use(
    http.get<{ workspaceId: string }>(getSiteMessagesListUrl(':workspaceId'), ({ request }) => {
      const query = new URL(request.url).searchParams
      query.delete('page')
      query.delete('pageSize')
      return HttpResponse.json(answerOf(lists, query.toString()))
    }),
  )

  const { screen, router } = await renderWithRouter(
    <MessagesListPage />,
    withSearch(LIST_ROUTE, {
      search: 'bob',
      kind: JSON.stringify(['automation']),
      channel: JSON.stringify(['email']),
      deliveryState: JSON.stringify(['failed']),
      createdAfter,
      createdBefore,
    }),
  )

  await expect.element(screen.getByText('mailbox full')).toBeVisible()
  const searchField = screen.getByRole('textbox', { name: 'Search by recipient' })
  await expect.element(searchField).toHaveValue('bob')
  await expect
    .element(screen.getByRole('button', { name: /^Sent/ }))
    .toHaveTextContent(`Sent${formatDay('2026-03-01', 'en')} – ${formatDay('2026-03-07', 'en')}`)
  // Clear filters clears the filters; the text search is the field's own.
  await screen.getByRole('button', { name: 'Clear filters', exact: true }).click()
  await expect.poll(() => router.state.location.search).toEqual({ search: 'bob' })
  await searchField.fill('')
  await expect.element(screen.getByRole('link', { name: '+14155550100' })).toBeVisible()
  expect(router.state.location.search).toEqual({})
})
