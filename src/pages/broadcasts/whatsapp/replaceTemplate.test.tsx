import { expect, test } from 'vitest'

import {
  getSiteIntegrationResourceMock,
  getSiteWhatsAppBroadcastResourceMock,
  getSiteWorkspaceResourceMock,
  getWhatsAppTemplateMock,
} from '../../../generated/site-orval/factories/index.faker.ts'
import type { SiteReplaceWhatsAppTemplateInput } from '../../../generated/site-orval/models.ts'
import {
  getSiteBroadcastLinksListMockHandler,
  getSiteWhatsAppBroadcastsGetMockHandler,
  getSiteWhatsAppBroadcastsReplaceTemplateMockHandler,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.msw.ts'
import { getSiteConnectionsListMockHandler } from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import {
  getSiteIntegrationsListMockHandler,
  getSiteIntegrationsListWhatsAppTemplatesMockHandler,
} from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as reportRoute } from '../../../routes/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/report.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { idle } from '../../../test/queryClients.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { WhatsAppBroadcastReportPage } from './report.tsx'

const PARAMS = { workspaceId: '101', broadcastId: '7' }

test('another template goes to the remaining recipients of the Broadcast it was held for', async () => {
  const sent: [unknown, SiteReplaceWhatsAppTemplateInput][] = []
  const broadcast = getSiteWhatsAppBroadcastResourceMock({
    id: PARAMS.broadcastId,
    integrationId: '3',
    segmentId: null,
    segmentVersion: null,
    topicId: null,
    sendState: 'sending',
    holdReason: 'template_unavailable',
    templateHold: 'replace_template',
    revision: 4,
  })
  worker.use(
    getSiteWorkspacesListMockHandler([getSiteWorkspaceResourceMock({ id: PARAMS.workspaceId })]),
    getSiteWhatsAppBroadcastsGetMockHandler(broadcast),
    getSiteBroadcastLinksListMockHandler({ items: [] }),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([
      getSiteIntegrationResourceMock({ id: '3', channel: 'whatsapp', isDefault: true }),
    ]),
    getSiteIntegrationsListWhatsAppTemplatesMockHandler({
      items: [
        getWhatsAppTemplateMock({
          name: 'summer_sale',
          language: 'en_US',
          header: { text: '', variables: [], mediaKind: null },
          body: { text: 'The sale is on.', variables: [] },
        }),
      ],
    }),
    getSiteWhatsAppBroadcastsReplaceTemplateMockHandler(async ({ params, request }) => {
      const { workspaceId, broadcastId } = params
      sent.push([{ workspaceId, broadcastId }, await request.json()])
      return broadcast
    }),
  )
  const { screen } = await renderWithRouter(
    <WhatsAppBroadcastReportPage />,
    routeMount(reportRoute, PARAMS),
  )
  const dialog = screen.getByRole('dialog')

  await screen.getByRole('button', { name: 'Pick another template' }).click()
  await dialog.getByRole('combobox', { name: 'Template' }).click()
  await screen.getByRole('option', { name: 'summer_sale (en_US)' }).click()
  await expectAccessible()
  await idle()
  expect(sent).toEqual([])
  await dialog.getByRole('button', { name: 'Send this template' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  expect(sent).toEqual([
    [
      PARAMS,
      {
        revision: 4,
        content: {
          templateName: 'summer_sale',
          templateLanguage: 'en_US',
          body: [],
          buttons: [],
        },
      },
    ],
  ])
})
