import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { TestSendWhatsAppInput } from '../../../generated/site-orval/models.ts'
import { getSiteWhatsAppBroadcastsGetUrl } from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteConnectionsListMockHandler } from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteIntegrationsListMockHandler,
  getSiteIntegrationsListWhatsAppTemplatesMockHandler,
} from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteIntegrationsTestSendWhatsAppUrl } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as whatsAppEditRoute } from '../../../routes/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/edit.tsx'
import { broadcastReads } from '../../../test/broadcastEditor.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  testId,
  whatsAppBroadcast,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { WhatsAppBroadcastEditPage } from './edit.tsx'

const EDIT_ROUTE = routeMount(whatsAppEditRoute, { workspaceId: '101', broadcastId: testId(7) })

const WHATSAPP_INTEGRATION = {
  ...emailIntegration(testId(3), 'Acme shop'),
  channel: 'whatsapp' as const,
  provider: 'meta' as const,
  isDefault: true,
  config: {
    kind: 'generic' as const,
    providerId: 'meta',
    connectionId: testId(5),
    channel: 'whatsapp' as const,
    values: { phoneNumberId: '1000000001', messagingAccountId: '2000000001' },
    address: '+15550100000',
    callbackSetup: 'registered' as const,
  },
}

// Serves the WhatsApp draft through WhatsApp's endpoints and what the editor reads beside it.
function serve() {
  worker.use(
    getSiteWorkspacesListMockHandler([workspacePayload({ postalAddress: null })]),
    http.get<{ workspaceId: string; broadcastId: string }>(
      getSiteWhatsAppBroadcastsGetUrl(':workspaceId', ':broadcastId'),
      () => HttpResponse.json(whatsAppBroadcast()),
    ),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([WHATSAPP_INTEGRATION]),
    getSiteIntegrationsListWhatsAppTemplatesMockHandler({ items: [] }),
    ...broadcastReads(),
  )
}

test('a WhatsApp broadcast is test-sent to the typed number', async () => {
  const tests: unknown[] = []
  serve()
  worker.use(
    http.post<{ workspaceId: string; integrationId: string }, TestSendWhatsAppInput>(
      getSiteIntegrationsTestSendWhatsAppUrl(':workspaceId', ':integrationId'),
      recording(tests),
    ),
  )
  const { screen } = await renderWithRouter(<WhatsAppBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send test…' }).click()
  await screen.getByLabelText('Send a test message to').fill('+1 415 555 0100')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Test message sent')).toBeInTheDocument()
  expect(tests).toMatchObject([{ phone: '+14155550100', content: { templateName: 'spring_sale' } }])
})

test('a refused WhatsApp test send says why', async () => {
  serve()
  worker.use(
    http.post<{ workspaceId: string; integrationId: string }, TestSendWhatsAppInput>(
      getSiteIntegrationsTestSendWhatsAppUrl(':workspaceId', ':integrationId'),
      () => siteRefusal(400, { fields: {}, form: 'Meta refused the message' }),
    ),
  )
  const { screen } = await renderWithRouter(<WhatsAppBroadcastEditPage />, EDIT_ROUTE)

  await screen.getByRole('button', { name: 'Send test…' }).click()
  await screen.getByLabelText('Send a test message to').fill('+1 415 555 0100')
  await screen.getByRole('button', { name: 'Send test', exact: true }).click()

  await expect.element(screen.getByText('Meta refused the message')).toBeInTheDocument()
})
