import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteCreateConnectionInput,
  SiteCreateIntegrationInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsCheckMockHandler,
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteConnectionsCreateUrl } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { getSiteIntegrationsCreateUrl } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { Route as newAccountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  siteProvider,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { connection, object } from '../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { NewSenderModal } from './new-sending-account-sender.tsx'
import { NewSendingAccountPage } from './new-sending-account.tsx'

const workspace = workspacePayload({ permissions: ['integrations:manage'] })

const secret = (title: string) => ({ type: 'string', title, writeOnly: true })

const meta = siteProvider({
  providerId: 'meta',
  displayName: 'Meta',
  description: 'WhatsApp Business Platform.',
  setup: 'accountSchema',
  categories: [{ id: 'whatsapp', title: 'WhatsApp' }],
  capabilities: ['whatsappSend'],
  accountSchema: object(['accessToken', 'appId', 'appSecret', 'verifyToken'], {
    accessToken: secret('Access token'),
    appId: { type: 'string', title: 'App ID' },
    appSecret: secret('App secret'),
    verifyToken: secret('Verify token'),
  }),
  useSchemas: {
    whatsappSend: object(['phoneNumberId', 'messagingAccountId'], {
      phoneNumberId: { type: 'string', title: 'Phone number ID' },
      messagingAccountId: { type: 'string', title: 'Messaging account ID' },
    }),
  },
  sendersPerAccount: 'many',
})

const app = connection(12, 'meta', { name: 'Meta', senderChannels: ['whatsapp'] })

const sender = {
  name: '',
  isDefault: false,
  config: {
    kind: 'generic',
    providerId: 'meta',
    channel: 'whatsapp',
    values: { phoneNumberId: '1111111111', messagingAccountId: '2222222222' },
  },
}

beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteConnectionsListMockHandler([]),
    getSiteIntegrationsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([meta]),
  )
})

test('connects a Meta app with its first business number', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateConnectionInput>(
      getSiteConnectionsCreateUrl(':workspaceId'),
      recording(bodies, () => HttpResponse.json(app, { status: 201 })),
    ),
  )
  const { screen } = await renderWithRouter(
    <NewSendingAccountPage />,
    routeMount(newAccountRoute, { workspaceId: workspace.id, providerId: 'meta' }),
  )

  await expect.element(screen.getByLabelText(/^Access token/)).toBeVisible()
  await expectAccessible()

  await screen.getByLabelText(/^Access token/).fill('token')
  await screen.getByLabelText(/^App ID/).fill('123')
  await screen.getByLabelText(/^App secret/).fill('app-secret')
  await screen.getByLabelText(/^Verify token/).fill('verify')
  await screen.getByRole('button', { name: 'Next' }).click()
  await screen.getByLabelText(/^Phone number ID/).fill('1111111111')
  await screen.getByLabelText(/^Messaging account ID/).fill('2222222222')
  await screen.getByRole('button', { name: 'Connect' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: 'Meta',
        providerId: 'meta',
        authorization: {
          accessToken: 'token',
          appId: '123',
          appSecret: 'app-secret',
          verifyToken: 'verify',
        },
        sender,
      },
    ])
})

test('adds another business number to the Meta app', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteConnectionsListMockHandler([app]),
    getSiteConnectionsGetMockHandler(app),
    getSiteConnectionsCheckMockHandler({
      access: 'available',
      permissions: [],
      features: [],
      warnings: [],
    }),
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    http.post<{ workspaceId: string }, SiteCreateIntegrationInput>(
      getSiteIntegrationsCreateUrl(':workspaceId'),
      recording(bodies, emailIntegration(testId(1), 'hello@example.com'), 201),
    ),
  )
  const { screen } = await renderWithRouter(
    <NewSenderModal />,
    routeMount(newSenderRoute, {
      workspaceId: workspace.id,
      providerId: 'meta',
      accountId: app.id,
    }),
  )

  await expect.element(screen.getByRole('dialog', { name: 'Add sender' })).toBeVisible()
  await expectAccessible()

  await screen.getByLabelText(/^Phone number ID/).fill('1111111111')
  await screen.getByLabelText(/^Messaging account ID/).fill('2222222222')
  await screen.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...sender, config: { ...sender.config, connectionId: app.id } }])
})
