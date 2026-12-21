import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteTransactionalEmailResource } from '../../generated/site-orval/models.ts'
import { getSiteTransactionalEmailsListMockHandler } from '../../generated/site-orval/site-transactional-emails/site-transactional-emails.msw.ts'
import { getSiteTransactionalEmailsListUrl } from '../../generated/site-orval/site-transactional-emails/site-transactional-emails.ts'
import { Route as transactionalEmailsRoute } from '../../routes/workspaces/$workspaceId/transactional-emails/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { formatDateTime } from '../../utils/datetime.ts'
import { TransactionalEmailsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(transactionalEmailsRoute, { workspaceId: '101' })

const SENT: SiteTransactionalEmailResource = {
  id: testId(1),
  channel: 'email' as const,
  templateId: testId(1),
  destination: 'alice@example.com',
  deliveryState: 'sent' as const,
  captured: false,
  contactId: testId(4),
  error: null,
  createdAt: '2026-03-04T10:15:00Z',
}
const FAILED: SiteTransactionalEmailResource = {
  id: testId(2),
  channel: 'email' as const,
  templateId: testId(1),
  destination: 'bob@example.com',
  deliveryState: 'failed' as const,
  captured: false,
  contactId: null,
  error: 'mailbox full',
  createdAt: '2026-03-05T11:30:00Z',
}

test('lists transactional emails with status, error and sent time', async () => {
  worker.use(getSiteTransactionalEmailsListMockHandler(page([SENT, FAILED])))

  const { screen } = await renderWithRouter(<TransactionalEmailsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('Transactional emails')).toBeInTheDocument()
  await expectAccessible()
  await expect
    .element(screen.getByRole('link', { name: 'alice@example.com' }))
    .toHaveAttribute('href', `/workspaces/101/contacts/${testId(4)}`)
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('Sent', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Failed', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('mailbox full')).toBeInTheDocument()
  await expect.element(screen.getByText(formatDateTime(SENT.createdAt, 'en'))).toBeInTheDocument()
})

test('says a message sent through a Test inbox was captured, not delivered', async () => {
  worker.use(
    getSiteTransactionalEmailsListMockHandler(
      page([
        { ...SENT, captured: true },
        { ...FAILED, id: testId(3), captured: false },
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<TransactionalEmailsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('Captured, not delivered')).toBeInTheDocument()
})

test('filters the collection by recipient and outcome and clears each from the URL', async () => {
  // The list each filter answers, by its recipient and outcome: no filter lists the sent email.
  const lists = new Map([
    ['bob / failed', page([FAILED])],
    ['bob / null', page([FAILED])],
    ['null / null', page([SENT])],
  ])
  worker.use(
    http.get<{ workspaceId: string }>(
      getSiteTransactionalEmailsListUrl(':workspaceId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        return HttpResponse.json(
          answerOf(lists, `${query.get('search')} / ${query.get('deliveryState')}`),
        )
      },
    ),
  )
  const { screen, router } = await renderWithRouter(
    <TransactionalEmailsListPage />,
    withSearch(LIST_ROUTE, { search: 'bob', deliveryState: JSON.stringify(['failed']) }),
  )
  await expect.element(screen.getByText('mailbox full')).toBeVisible()
  const searchField = screen.getByRole('textbox', { name: 'Search by email' })
  await expect.element(searchField).toHaveValue('bob')
  // Clear filters clears the chips; the text search is the field's own.
  await screen.getByRole('button', { name: 'Clear filters', exact: true }).click()
  await expect.poll(() => router.state.location.search).toEqual({ search: 'bob' })
  await searchField.fill('')
  await expect.element(screen.getByRole('link', { name: 'alice@example.com' })).toBeVisible()
  expect(router.state.location.search).toEqual({})
})
