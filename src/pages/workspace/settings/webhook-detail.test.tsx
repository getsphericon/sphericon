import { HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteWebhooksDelete,
  handleSiteWebhooksGet,
} from '../../../generated/site/msw.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, TIMESTAMPS } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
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
    handleSiteAuditList(() => problem(402)),
    handleSiteWebhooksGet({
      body: {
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
      },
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

// The page's menu holds the endpoint's row actions, the destructive ones last
// (docs/standards/ui.md, "Page header"); a deleted endpoint's page leaves for the list.
test('copies the selected endpoint’s secret and returns to the list after deletion', async () => {
  const id = testId(1)
  const deleted: string[] = []
  worker.use(
    handleSiteAuditList(() => problem(402)),
    handleSiteWebhooksGet({
      body: {
        id,
        url: 'https://example.com/hook',
        secret: 'whsec_selected',
        eventTypes: [],
        enabled: true,
        revision: 1,
        ...TIMESTAMPS,
        recentAttempts: [],
      },
    }),
    handleSiteWebhooksDelete(({ params }) => {
      deleted.push(params.id)
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen, router } = await renderWithRouter(
    <WebhookDetailPage />,
    routeMount(Route, { workspaceId: '101', webhookId: id }),
  )

  const copy = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined)
  try {
    await screen.getByRole('button', { name: 'Copy secret' }).click()
    expect(copy).toHaveBeenCalledWith('whsec_selected')
  } finally {
    copy.mockRestore()
  }

  await screen.getByRole('button', { name: 'Webhook actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Send test event' })).toBeVisible()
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
