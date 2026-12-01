import { expect, test } from 'vitest'

import { handleSiteWebhooksGet } from '../../../generated/site/msw.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/webhooks_/$webhookId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, TIMESTAMPS } from '../../../test/payloads.ts'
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
    routeMount(Route, { workspaceId: 'TestWs01', webhookId: id }),
  )
  await expect.element(screen.getByText('HTTP 204')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Show 2 attempts' }).click()
  await expect.element(screen.getByText('Timed out')).toBeVisible()
})
