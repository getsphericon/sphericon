import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { InboundForm } from '../../../components/sending-setup/InboundForm.tsx'
import type {
  HookOwnership,
  HookActionInput,
  Permission,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
  SiteGenericConfig,
  SiteWorkspaceResource,
  SiteUpdateIntegrationInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAuditListUrl } from '../../../generated/site-orval/site-audit/site-audit.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteConnectionsGetUrl } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import {
  getSiteIntegrationsGetUrl,
  getSiteIntegrationsConfigureHookUrl,
  getSiteIntegrationsInspectHookUrl,
  getSiteIntegrationsUpdateUrl,
  getSiteIntegrationsCreateKeyRotationUrl,
} from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSendingDomainsListMockHandler } from '../../../generated/site-orval/site-sending-domains/site-sending-domains.msw.ts'
import { getSiteSetupChecklistGetMockHandler } from '../../../generated/site-orval/site-setup-checklist/site-setup-checklist.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  emailIntegration,
  page,
  siteProvider,
  testId,
  workspace as workspacePayload,
} from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { connection } from '../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { SenderModal } from './sending-sender.tsx'

const smtp = emailIntegration(testId(1), 'Primary SMTP', {
  isDefault: true,
  hookUrl: 'https://app.test/hooks/omik_one',
})

// The Workspace as the signed-in User sees it: writing Integrations needs integrations:manage.
const workspaceWith = (permissions: Permission[]): SiteWorkspaceResource =>
  workspacePayload({
    postalAddress: null,
    permissions,
    role: 'member',
  })
const manager = workspaceWith(['integrations:manage'])

// The sender a test lists is the one whose page it opens: its inbound settings or its credentials.
let listed: SiteIntegrationResource | undefined

async function render(workspace = manager, kind: 'notices' | 'edit' = 'notices') {
  worker.use(getSiteWorkspacesListMockHandler([workspace]))
  const sender = listed ?? smtp
  const { screen } =
    kind === 'notices'
      ? await renderWithRouter(
          // The inbound settings are the form of a sender's delivery notifications section.
          <QueryBoundary fallback={null} errorTitle="Could not load">
            <InboundForm workspaceId={workspace.id} id={sender.id} onClose={() => undefined} />
          </QueryBoundary>,
        )
      : await renderWithRouter(
          <SenderModal />,
          routeMount(senderRoute, {
            workspaceId: workspace.id,
            providerId: 'smtp',
            accountId: 'connectionId' in sender.config ? sender.config.connectionId : 'account',
            senderId: sender.id,
          }),
        )
  return screen
}

const relayConnection = connection(44, 'smtp', { name: 'Relay account' })
const botConnection = connection(46, 'telegram', { name: 'News bot account' })
const twilioConnection = connection(47, 'twilio', { name: 'SMS account' })

// How the catalog describes the Provider of each Connection.
const PROVIDER_SETUPS: Pick<
  SiteProviderCatalogEntry,
  'providerId' | 'setup' | 'capabilities' | 'useSchemas'
>[] = [
  { providerId: 'smtp', setup: 'accountSchema', capabilities: ['emailSend'], useSchemas: {} },
  {
    providerId: 'telegram',
    setup: 'accountSchema',
    capabilities: ['telegramBot'],
    useSchemas: {},
  },
  {
    providerId: 'twilio',
    setup: 'accountSchema',
    capabilities: ['smsSend'],
    useSchemas: {
      smsSend: JSON.stringify({
        type: 'object',
        properties: { from: { type: 'string' } },
        required: ['from'],
      }),
    },
  },
]

// The list, and each Integration on its own: what an Integration's edit window opens with.
const list = (items: SiteIntegrationResource[]) => [
  ((listed = items[0]), getSiteIntegrationsListMockHandler(items)),
  http.get<{ workspaceId: string; integrationId: string }>(
    getSiteIntegrationsGetUrl(':workspaceId', ':integrationId'),
    ({ params }) => {
      const found = items.find((item) => item.id === params.integrationId)
      return found ? HttpResponse.json(found) : siteRefusal(404)
    },
  ),
]

// Without a license the history row action probes the Audit log and is not offered.
beforeEach(() => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteAuditListUrl(':workspaceId'), () => siteRefusal(402)),
    getSiteConnectionsCatalogMockHandler(
      PROVIDER_SETUPS.map((setup) =>
        siteProvider({
          ...setup,
          displayName: setup.providerId.toUpperCase(),
          description: '',
          documentationUrl: '',
          maturity: 'stable',
          categories: [],
          accountSchema: '',
          logoHash: '',
        }),
      ),
    ),
    getSiteConnectionsListMockHandler([relayConnection, botConnection, twilioConnection]),
    // A sender of email goes on to its domain once it is saved.
    getSiteSendingDomainsListMockHandler(page([])),
    getSiteSetupChecklistGetMockHandler({ dismissed: false, completedAt: null, senders: [] }),
  )
})

// An SMTP provider that reads its callbacks with Postmark, its secret rotating.
const withPostmark: SiteIntegrationResource = {
  ...smtp,
  inbound: {
    adapter: 'postmark',
    values: { user: 'hook' },
    secretsSet: ['password'],
    secretsRetiring: ['password'],
  },
}

// The same provider once no old secret is left, under a user name.
const settled = (user: string): SiteIntegrationResource => ({
  ...smtp,
  inbound: {
    adapter: 'postmark',
    values: { user },
    secretsSet: ['password'],
    secretsRetiring: [],
  },
})

const updates = (bodies: unknown[], answer = withPostmark) =>
  http.put<{ workspaceId: string; integrationId: string }, SiteUpdateIntegrationInput>(
    getSiteIntegrationsUpdateUrl(':workspaceId', ':integrationId'),
    recording(bodies, answer),
  )

// Opens the dialog of the Inbound adapter from the inbound settings.
async function openAdapterDialog(screen: Screen) {
  await screen.getByRole('button', { name: 'Change the inbound adapter' }).click()
}

async function chooseAdapter(screen: Screen, name: string) {
  await screen.getByRole('combobox', { name: 'Inbound adapter' }).click()
  await screen.getByRole('option', { name }).click()
}

test('chooses the Postmark adapter and sends its user name and password', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await openAdapterDialog(screen)
  await chooseAdapter(screen, 'postmark')
  await expect.element(screen.getByLabelText(/^SNS topic ARN/)).not.toBeInTheDocument()
  await screen.getByLabelText(/^Webhook username/).fill('pm-user')
  await screen.getByLabelText(/^Webhook password/).fill('pm-password')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        inbound: {
          adapter: 'postmark',
          values: { user: 'pm-user' },
          secrets: { password: 'pm-password' },
        },
      },
    ])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('a saved adapter shows its values and keeps its stored secret when left blank', async () => {
  const bodies: unknown[] = []
  worker.use(...list([settled('pm-user')]), updates(bodies))
  const screen = await render()
  await expect.element(screen.getByText('postmark')).toBeInTheDocument()
  await openAdapterDialog(screen)

  await expect.element(screen.getByLabelText(/^Webhook username/)).toHaveValue('pm-user')
  await expect.element(screen.getByLabelText(/^Webhook password/)).toHaveValue('')
  await screen.getByLabelText(/^Webhook username/).fill('pm-user-2')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    // The saved adapter is sent as it was read, its secret blank: the server keeps the stored one.
    .toEqual([{ inbound: { adapter: 'postmark', values: { user: 'pm-user-2' }, secrets: {} } }])
})

test('changing the adapter starts the new one blank, with nothing carried over', async () => {
  worker.use(...list([settled('pm-user')]))
  const screen = await render()
  await openAdapterDialog(screen)

  await chooseAdapter(screen, 'mailgun')

  await expect.element(screen.getByLabelText(/^Webhook username/)).not.toBeInTheDocument()
  await expect.element(screen.getByLabelText(/^Webhook signing key/)).toHaveValue('')
})

test('the adapter can be removed', async () => {
  const bodies: unknown[] = []
  worker.use(...list([withPostmark]), updates(bodies, smtp))
  const screen = await render()
  await openAdapterDialog(screen)

  await screen.getByRole('combobox', { name: 'Inbound adapter' }).click()
  await screen.getByRole('button', { name: 'Clear', includeHidden: true }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ inbound: null }])
})

test('retires the old secrets of a rotating adapter', async () => {
  const bodies: unknown[] = []
  worker.use(...list([withPostmark]), updates(bodies, settled('hook')))
  const screen = await render()

  await screen.getByRole('button', { name: 'Retire old secrets' }).click()

  await expect.poll(() => bodies).toEqual([{ retireSecrets: true }])
})

test('rotates the hook URL after a confirmation', async () => {
  const calls: string[] = []
  worker.use(
    ...list([smtp]),
    http.post<{ workspaceId: string; integrationId: string }>(
      getSiteIntegrationsCreateKeyRotationUrl(':workspaceId', ':integrationId'),
      ({ params }) => {
        calls.push(params.integrationId)
        return HttpResponse.json(
          {
            id: testId(9),
            startedAt: '2026-12-10T09:00:00Z',
            previousKeyExpiresAt: '2026-12-11T09:00:00Z',
            integration: { ...smtp, hookUrl: 'https://app.test/hooks/omik_two' },
          },
          { status: 201 },
        )
      },
    ),
  )
  const screen = await render()

  await screen.getByRole('button', { name: 'Rotate URL' }).click()
  await expect.element(screen.getByRole('dialog', { name: 'Rotate hook URL' })).toBeVisible()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Rotate hook URL' })
    .getByRole('button', { name: 'Rotate URL' })
    .click()

  await expect.poll(() => calls).toEqual([testId(1)])
})

const telegramConfig: SiteGenericConfig = {
  kind: 'generic',
  providerId: 'telegram',
  connectionId: botConnection.id,
  channel: 'telegram',
  values: { username: 'acme_news_bot' },
  address: 'acme_news_bot',
}

const telegramBot: SiteIntegrationResource = {
  ...smtp,
  id: testId(7),
  name: 'Telegram bot',
  channel: 'telegram',
  provider: 'telegram',
  isDefault: true,
  config: telegramConfig,
  inbound: { adapter: 'telegram', values: {}, secretsSet: ['secret'], secretsRetiring: [] },
  lastDeliveryNoticeAt: null,
  warnings: [],
  inboundAdapters: [],
}

test('checks a callback endpoint before offering registration or release', async () => {
  let ownership: HookOwnership = 'held'
  const replyByAction = { register: 'owned', release: 'free' } as const
  worker.use(
    ...list([smtp]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      ({ params }) => HttpResponse.json({ ...relayConnection, id: params.connectionId }),
    ),
    getSiteConnectionsCatalogMockHandler([
      siteProvider({ providerId: 'smtp', capabilities: ['emailSend', 'hookSetup'] }),
    ]),
    http.get(getSiteIntegrationsInspectHookUrl(':workspaceId', ':integrationId'), () =>
      HttpResponse.json({ ownership }),
    ),
    http.put<{ workspaceId: string; integrationId: string }, HookActionInput>(
      getSiteIntegrationsConfigureHookUrl(':workspaceId', ':integrationId'),
      async ({ request }) => {
        const { action } = await request.json()
        ownership = replyByAction[action]
        return HttpResponse.json({ ownership })
      },
    ),
  )
  const screen = await render(manager, 'edit')
  const check = screen.getByRole('button', { name: 'Check callback endpoint' })
  const register = screen.getByRole('button', { name: 'Register callback' })
  const release = screen.getByRole('button', { name: 'Release callback' })

  await check.click()
  await expect.element(screen.getByText(/Another route holds/)).toBeVisible()
  await expect.element(register).not.toBeInTheDocument()
  await expect.element(release).not.toBeInTheDocument()

  ownership = 'free'
  await check.click()
  await register.click()
  await expect.element(release).toBeEnabled()
  await release.click()
  await screen
    .getByRole('dialog', { name: 'Release callback endpoint' })
    .getByRole('button', { name: 'Release callback' })
    .click()
  await expect.element(register).toBeEnabled()
  await expect.element(release).not.toBeInTheDocument()
})

test('records a callback found registered on a sender stored as manual', async () => {
  const bodies: HookActionInput[] = []
  const manual: SiteIntegrationResource = {
    ...telegramBot,
    name: 'SMS number',
    channel: 'sms',
    provider: 'twilio',
    config: { ...telegramConfig, providerId: 'twilio', channel: 'sms', callbackSetup: 'manual' },
    inbound: null,
  }
  worker.use(
    ...list([manual]),
    http.get<{ workspaceId: string; connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      ({ params }) => HttpResponse.json({ ...relayConnection, id: params.connectionId }),
    ),
    getSiteConnectionsCatalogMockHandler([
      siteProvider({ providerId: 'twilio', capabilities: ['smsSend', 'hookSetup'] }),
    ]),
    http.get(getSiteIntegrationsInspectHookUrl(':workspaceId', ':integrationId'), () =>
      HttpResponse.json({ ownership: 'owned' }),
    ),
    http.put<{ workspaceId: string; integrationId: string }, HookActionInput>(
      getSiteIntegrationsConfigureHookUrl(':workspaceId', ':integrationId'),
      async ({ request }) => {
        bodies.push(await request.json())
        return HttpResponse.json({ ownership: 'owned' })
      },
    ),
  )
  const screen = await render(manager, 'edit')
  await screen.getByRole('button', { name: 'Check callback endpoint' }).click()
  await screen.getByRole('button', { name: 'Register callback' }).click()

  await expect.poll(() => bodies).toEqual([{ action: 'register' }])
})
