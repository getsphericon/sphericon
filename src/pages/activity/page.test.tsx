import { expect, test } from 'vitest'

import { handleSiteEventsActions, handleSiteEventsList } from '../../generated/site/msw.gen.ts'
import { Route as activityRoute } from '../../routes/workspaces/$workspaceId/activity.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ActivityPage } from './page.tsx'

const mount = routeMount(activityRoute, { workspaceId: 'TestWs01' })

const noActions = () =>
  handleSiteEventsActions({
    body: eventActions(),
  })

const eventsPage = () =>
  handleSiteEventsList({
    body: {
      items: [
        {
          contactId: testId(8),
          emailSubject: null,
          tag: null,
          customField: null,
          automation: null,
          broadcast: null,
          id: testId(2),
          subjectId: 'user:bob@example.com',
          email: 'bob@example.com',
          action: 'purchase',
          properties: { plan: 'pro', amount: 42 },
          occurredAt: '2026-01-02T00:00:00Z',
          createdAt: '2026-01-02T00:00:00Z',
        },
      ],
      page: 1,
      pageSize: 25,
      totalItems: 1,
      totalPages: 1,
    },
  })

test('renders the event feed with a live toggle and action filter', async () => {
  worker.use(noActions(), eventsPage())

  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('purchase')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('bob@example.com')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open contact profile' }))
    .toHaveAttribute('href', `/workspaces/TestWs01/contacts/${testId(8)}/events`)
  await expect
    .element(screen.getByRole('link', { name: 'Open contact profile' }))
    .toHaveStyle({ cursor: 'pointer' })
  // Live mode is on by default.
  await expect.element(screen.getByLabelText('Live')).toBeChecked()
  await screen.getByRole('button', { name: 'Filter by action' }).click()
  await expect.element(screen.getByPlaceholder('Filter by action')).toBeInTheDocument()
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
    handleSiteEventsList({
      body: {
        items: [
          {
            contactId: null,
            emailSubject: null,
            tag: null,
            customField: null,
            automation: null,
            broadcast: null,
            id: testId(3),
            subjectId: 'user:cy@example.com',
            email: 'cy@example.com',
            action: 'email.delivered',
            properties: { captured: true },
            occurredAt: '2026-01-03T00:00:00Z',
            createdAt: '2026-01-03T00:00:00Z',
          },
        ],
        page: 1,
        pageSize: 25,
        totalItems: 1,
        totalPages: 1,
      },
    }),
  )

  const { screen } = await renderWithRouter(<ActivityPage />, mount)

  await expect.element(screen.getByText('Received an email')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Open contact profile' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText('Captured, not delivered')).toBeInTheDocument()
})
