import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsCheck,
  handleSiteConnectionsGet,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { ConnectionResource, Permission } from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { inTurn } from '../../../test/answers.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { emailIntegration, testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SendingAccountPage } from './sending-account.tsx'

const account: ConnectionResource = {
  id: testId(10),
  name: 'Marketing relay',
  providerId: 'smtp',
  settingsVersion: 1,
  paused: false,
  managed: false,
  canChangeAuthorization: true,
  canSetPause: true,
  canDelete: true,
  orderSubscriptionState: 'inactive',
}

const catalog = handleSiteConnectionsCatalog({
  body: [
    {
      providerId: 'smtp',
      displayName: 'SMTP',
      description: 'Send through any SMTP server.',
      documentationUrl: '',
      maturity: 'beta',
      categories: ['email'],
      capabilities: ['emailSend'],
      setup: 'smtp',
      accountSchema: JSON.stringify({
        type: 'object',
        required: ['host'],
        properties: { host: { type: 'string', title: 'Server host' } },
      }),
      smsSendSchema: '',
      logoHash: '',
    },
  ],
})

function sender(id: number, name: string, from: string) {
  return emailIntegration(testId(id), name, {
    config: { kind: 'connectedSmtp', connectionId: account.id, from, fromName: '' },
  })
}

const available = {
  access: 'available',
  issue: '',
  permissions: [],
  features: [],
}

async function mount(
  permissions: Permission[],
  extra: Parameters<typeof worker.use> = [],
  record: ConnectionResource = account,
) {
  const workspace = workspacePayload({ permissions })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsGet(({ params }) =>
      params.id === record.id ? HttpResponse.json(record) : problem(404),
    ),
    handleSiteAuditList(() => problem(402)),
    catalog,
    ...extra,
  )
  return renderWithRouter(
    <SendingAccountPage />,
    routeMount(Route, { workspaceId: workspace.id, connectionId: record.id }),
  )
}

test('shows the Provider, the working access and the senders of the account', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCheck({ body: available }),
      handleSiteIntegrationsList({
        body: [
          { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true },
          {
            ...sender(2, 'Elsewhere', 'other@example.com'),
            config: {
              kind: 'connectedSmtp',
              connectionId: testId(99),
              from: 'other@example.com',
              fromName: '',
            },
          },
        ],
      }),
    ],
  )
  await expect
    .element(screen.getByRole('heading', { level: 1, name: 'Marketing relay' }))
    .toBeVisible()
  await expect.element(screen.getByText('SMTP', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Sending provider', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Sending providers' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText('Send through any SMTP server.')).toBeVisible()
  await expect.element(screen.getByText('Beta')).toBeVisible()
  await expect.element(screen.getByText('Access works')).toBeVisible()
  const senders = screen.getByRole('region', { name: 'Senders' })
  const row = senders.getByRole('row', { name: /Newsletter/ })
  await expect.element(row.getByText('news@example.com')).toBeVisible()
  await expect.element(row.getByText('Email')).toBeVisible()
  await expect.element(row.getByText('Default')).toBeVisible()
  await expect.element(senders.getByText('Elsewhere')).not.toBeInTheDocument()
  await expectAccessible()
})

test('says when access could not be confirmed and checks again on request', async () => {
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCheck(
        inTurn(
          () =>
            HttpResponse.json({ ...available, access: 'unknown', issue: 'temporarilyUnavailable' }),
          () => HttpResponse.json(available),
        ),
      ),
      handleSiteIntegrationsList({ body: [] }),
    ],
  )
  const access = screen.getByRole('region', { name: 'Access' })
  await expect.element(screen.getByText('Access could not be confirmed')).toBeVisible()
  await access.getByRole('button', { name: 'Check again' }).click()
  await expect.element(screen.getByText('Access works')).toBeVisible()
  await expectAccessible()
})

test('says that an account without senders has none and adds a sender on the account', async () => {
  const bodies: unknown[] = []
  const records: ReturnType<typeof sender>[] = []
  const { screen } = await mount(
    ['integrations:manage'],
    [
      handleSiteConnectionsCheck({ body: available }),
      handleSiteIntegrationsList(() => HttpResponse.json(records)),
      handleSiteIntegrationsCreate(async ({ request }) => {
        bodies.push(await request.json())
        const added = { ...sender(3, 'sales@example.com', 'sales@example.com'), isDefault: true }
        records.push(added)
        return HttpResponse.json(added, { status: 201 })
      }),
    ],
  )
  const senders = screen.getByRole('region', { name: 'Senders' })
  await expect.element(senders.getByText('This account has no senders yet.')).toBeVisible()
  await senders.getByRole('button', { name: 'Add sender' }).click()
  await senders.getByRole('textbox', { name: 'From address' }).fill('sales@example.com')
  await senders.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(senders.getByRole('row', { name: /sales@example.com/ })).toBeVisible()
  expect(bodies).toMatchObject([
    { config: { kind: 'connectedSmtp', connectionId: account.id, from: 'sales@example.com' } },
  ])
})

test('a Member without the permission to manage integrations reads the page and changes nothing', async () => {
  const { screen } = await mount(
    [],
    [
      handleSiteIntegrationsList({
        body: [{ ...sender(1, 'Newsletter', 'news@example.com'), authorizationRefused: true }],
      }),
    ],
  )
  const access = screen.getByRole('region', { name: 'Access' })
  await expect
    .element(access.getByText('The Provider refused the saved credentials.'))
    .toBeVisible()
  const senders = screen.getByRole('region', { name: 'Senders' })
  await expect.element(senders.getByRole('row', { name: /Newsletter/ })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Check again' })).not.toBeInTheDocument()
  await expect.element(senders.getByRole('button', { name: 'Add sender' })).not.toBeInTheDocument()
  await expect
    .element(senders.getByRole('button', { name: 'More actions' }))
    .not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Account actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Review uses' })).toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit connection' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Pause all uses' }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('a Managed Connection offers only the controls the Workspace is granted', async () => {
  const managed = { ...account, managed: true, canSetPause: false, canChangeAuthorization: false }
  const { screen } = await mount(
    ['integrations:manage'],
    [handleSiteConnectionsCheck({ body: available }), handleSiteIntegrationsList({ body: [] })],
    managed,
  )
  await expect.element(screen.getByText('Operator-managed')).toBeVisible()
  await screen.getByRole('button', { name: 'Account actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Review uses' })).toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Pause all uses' }))
    .not.toBeInTheDocument()
})

test('a Connection that is not in the Workspace is not found', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsGet(() => problem(404)),
    handleSiteAuditList(() => problem(402)),
    catalog,
    handleSiteIntegrationsList({ body: [] }),
  )
  const { screen } = await renderWithRouter(
    <SendingAccountPage />,
    routeMount(Route, { workspaceId: workspace.id, connectionId: testId(77) }),
  )
  await expect.element(screen.getByText('404')).toBeVisible()
})
