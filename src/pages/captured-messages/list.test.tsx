import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { SiteCapturedMessageSummary } from '../../generated/site-orval/models.ts'
import { getSiteCapturedMessagesListMockHandler } from '../../generated/site-orval/site-captured-messages/site-captured-messages.msw.ts'
import { getSiteCapturedMessagesDeleteAllUrl } from '../../generated/site-orval/site-captured-messages/site-captured-messages.ts'
import { Route as capturedMessagesRoute } from '../../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { formatDateTime } from '../../utils/datetime.ts'
import { CapturedMessagesListPage } from './list.tsx'

const LIST_ROUTE = routeMount(capturedMessagesRoute, { workspaceId: '101' })

const WELCOME: SiteCapturedMessageSummary = {
  id: testId(1),
  integrationId: testId(5),
  outboundMessageId: testId(9),
  surface: 'transactional',
  sendingSource: null,
  recipient: 'alice@example.com',
  from: 'hi@acme.com',
  fromName: 'Acme',
  subject: 'Welcome aboard',
  fromUnverified: false,
  createdAt: '2026-03-04T10:15:00Z',
}
const NEWSLETTER: SiteCapturedMessageSummary = {
  ...WELCOME,
  id: testId(2),
  surface: 'broadcast',
  recipient: 'bob@example.com',
  subject: 'March news',
  fromUnverified: true,
  createdAt: '2026-03-05T11:30:00Z',
}

test('lists captured messages with recipient, subject, surface and time', async () => {
  worker.use(getSiteCapturedMessagesListMockHandler(page([NEWSLETTER, WELCOME])))

  const { screen } = await renderWithRouter(<CapturedMessagesListPage />, LIST_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Messages' })).toBeVisible()
  await expect
    .element(screen.getByRole('tab', { name: 'Test inbox' }))
    .toHaveAttribute('aria-selected', 'true')
  await expect
    .element(screen.getByRole('tab', { name: 'Sent' }))
    .toHaveAttribute('href', '/workspaces/101/messages')
  await expectAccessible()
  await expect.element(screen.getByText('alice@example.com')).toBeInTheDocument()
  await expect.element(screen.getByText('March news')).toBeInTheDocument()
  await expect.element(screen.getByText('Broadcast', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByText(formatDateTime(WELCOME.createdAt, 'en')))
    .toBeInTheDocument()
  await expect.element(screen.getByText('From not verified')).toBeInTheDocument()
})

test('deletes all captured messages after a confirmation', async () => {
  let deleted = false
  worker.use(
    getSiteCapturedMessagesListMockHandler(page([WELCOME])),
    http.delete<{ workspaceId: string }>(
      getSiteCapturedMessagesDeleteAllUrl(':workspaceId'),
      () => {
        deleted = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<CapturedMessagesListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'Delete all' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete all' }).click()

  await expect.poll(() => deleted).toBe(true)
})
