import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteBroadcastLinksListUrl,
  getSiteWhatsAppBroadcastsGetUrl,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteConnectionsListMockHandler } from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteIntegrationsListMockHandler,
  getSiteIntegrationsListWhatsAppTemplatesMockHandler,
} from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as whatsAppReportRoute } from '../../../routes/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  WHATSAPP_BROADCAST_FIGURES,
  emailIntegration,
  testId,
  whatsAppBroadcast,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { WhatsAppBroadcastReportPage } from './report.tsx'

const REPORT_ROUTE = routeMount(whatsAppReportRoute, {
  workspaceId: '101',
  broadcastId: testId(7),
})

// WhatsApp reports the messages delivered, read and undelivered; a read is no open and has no rate.
test('a WhatsApp broadcast shows its delivered, read and undelivered figures', async () => {
  const broadcast = whatsAppBroadcast({
    segmentId: null,
    sendState: 'sent',
    stats: {
      ...WHATSAPP_BROADCAST_FIGURES,
      recipientsTotal: 200,
      sentCount: 200,
      deliveredCount: 150,
      readCount: 90,
      undeliveredCount: 17,
      deliveryRate: 0.75,
    },
  })
  worker.use(
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteWhatsAppBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(broadcast),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
  )

  const { screen } = await renderWithRouter(<WhatsAppBroadcastReportPage />, REPORT_ROUTE)

  await expect
    .element(screen.getByRole('row', { name: /^Delivered/ }))
    .toHaveTextContent('Delivered15075%of sent')
  await expect
    .element(screen.getByRole('row', { name: /^Undelivered/ }))
    .toHaveTextContent('Undelivered178.5%of sent')
  const read = screen.getByRole('row', { name: /^Read/ })
  await expect.element(read.getByText('90', { exact: true })).toBeVisible()
  await expect.element(read.getByText(/read receipts off/)).toBeVisible()
  await expect.element(read.getByText(/%/)).not.toBeInTheDocument()
  for (const absent of ['Opened', 'Read rate', 'Open rate']) {
    expect(screen.getByText(absent, { exact: true }).query()).toBeNull()
  }
  await expectAccessible()
})

test('Cancel asks before it drops a picked template', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspacePayload({ postalAddress: null })]),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteWhatsAppBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () =>
        HttpResponse.json(
          whatsAppBroadcast({
            segmentId: null,
            integrationId: null,
            sendState: 'sending',
            holdReason: 'template_unavailable',
            templateHold: 'replace_template',
          }),
        ),
    ),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteBroadcastLinksListUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json({ items: [] }),
    ),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([
      {
        ...emailIntegration(testId(3), 'Acme shop'),
        channel: 'whatsapp',
        provider: 'meta',
        isDefault: true,
        config: {
          kind: 'generic',
          providerId: 'meta',
          connectionId: testId(5),
          channel: 'whatsapp',
          values: { phoneNumberId: '1000000001', messagingAccountId: '2000000001' },
          address: '+15550100000',
          callbackSetup: 'registered',
        },
      },
    ]),
    getSiteIntegrationsListWhatsAppTemplatesMockHandler({
      items: [
        {
          name: 'summer_sale',
          language: 'en_US',
          header: { text: '', variables: [], mediaKind: null },
          body: { text: 'The sale is on.', variables: [] },
          footer: '',
          buttons: [],
        },
      ],
    }),
  )
  const { screen } = await renderWithRouter(<WhatsAppBroadcastReportPage />, REPORT_ROUTE)
  await screen.getByRole('button', { name: 'Pick another template' }).click()
  await screen.getByRole('combobox', { name: 'Template' }).click()
  await screen.getByRole('option', { name: 'summer_sale (en_US)' }).click()
  await expectAccessible()

  await screen.getByRole('button', { name: 'Cancel' }).click()

  await expect.element(screen.getByText('Leave without saving?')).toBeVisible()
  await screen.getByRole('button', { name: 'Keep editing' }).click()
  await expect.element(screen.getByText('The sale is on.')).toBeVisible()
})
