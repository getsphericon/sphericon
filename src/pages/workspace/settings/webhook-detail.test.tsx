import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'

import type { TestWebhookInput } from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import { getSiteEventsActionsMockHandler } from '../../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteWebhooksGetMockHandler } from '../../../generated/site-orval/site-webhooks/site-webhooks.msw.ts'
import {
  getSiteWebhooksTestUrl,
  getSiteWebhooksDeleteUrl,
} from '../../../generated/site-orval/site-webhooks/site-webhooks.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { eventActions, testId, TIMESTAMPS } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { WebhookDetailPage } from './webhook-detail.tsx'

test('shows the latest delivery outcome and expands its earlier failed request', async () => {
  const id = testId(1)
  const request = {
    deliveryId: 'evt_example',
    eventType: 'contact.created',
    createdAt: TIMESTAMPS.createdAt,
  }
  worker.use(
    // Without a license the History item probes the Audit log and hides itself.
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    getSiteWebhooksGetMockHandler({
      id,
      url: 'https://example.com/hook',
      secret: 'test',
      eventTypes: [],
      enabled: true,
      revision: 1,
      ...TIMESTAMPS,
      recentAttempts: [
        { ...request, id: testId(3), httpStatus: 204 },
        { ...request, id: testId(2), errorKind: 'timeout' },
      ],
    }),
  )
  const { screen } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: '101', webhookId: id }),
  )
  await expect.element(screen.getByText('HTTP 204')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('Timed out')).toBeVisible()
})

async function openEndpoint(id: string) {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    getSiteWebhooksGetMockHandler({
      id,
      url: 'https://example.com/hook',
      secret: 'whsec_selected',
      eventTypes: [],
      enabled: true,
      revision: 1,
      ...TIMESTAMPS,
      recentAttempts: [],
    }),
  )
  return renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: '101', webhookId: id }),
  )
}

test('sends a test event to the open endpoint only after confirming the event type', async () => {
  const id = testId(1)
  const sent: string[] = []
  worker.use(
    getSiteEventsActionsMockHandler(eventActions([])),
    http.post<{ workspaceId: string; webhookId: string }, TestWebhookInput>(
      getSiteWebhooksTestUrl(':workspaceId', ':webhookId'),
      ({ params }) => {
        sent.push(params.webhookId)
        return HttpResponse.json({ delivered: true, status: 204 })
      },
    ),
  )
  const { screen } = await openEndpoint(id)
  await screen.getByRole('button', { name: 'Send test event' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByRole('combobox', { name: 'Event type' })).toBeVisible()
  await expectAccessible()
  expect(sent).toEqual([])
  await dialog.getByRole('button', { name: 'Send' }).click()
  await expect.poll(() => sent).toEqual([id])
})

test('copies the selected endpoint’s secret and returns to the list after deletion', async () => {
  const id = testId(1)
  const deleted: string[] = []
  worker.use(
    http.delete<{ workspaceId: string; webhookId: string }>(
      getSiteWebhooksDeleteUrl(':workspaceId', ':webhookId'),
      ({ params }) => {
        deleted.push(params.webhookId)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen, router } = await openEndpoint(id)

  const copy = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined)
  try {
    await screen.getByRole('button', { name: 'Copy secret' }).click()
    expect(copy).toHaveBeenCalledWith('whsec_selected')
  } finally {
    copy.mockRestore()
  }

  await screen.getByRole('button', { name: 'Webhook actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Disable' })).toBeVisible()
  await expect.element(screen.getByRole('menuitem', { name: 'Regenerate secret' })).toBeVisible()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog
    .getByLabelText('Type https://example.com/hook to confirm')
    .fill('https://example.com/hook')
  expect(deleted).toEqual([])
  await dialog.getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toEqual([id])
  await expect.poll(() => router.state.location.pathname).toBe('/workspaces/101/settings/webhooks')
})
