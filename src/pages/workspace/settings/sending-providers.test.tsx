import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsDependencies,
  handleSiteConnectionsList,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsList,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { ConnectionResource } from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { emailIntegration, testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { problem } from '../../../test/problem.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { SendingProvidersPage } from './sending-providers.tsx'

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
const unused = { ...account, id: testId(11), name: 'Backup relay', paused: true }

function sender(id: number, name: string, from: string) {
  return emailIntegration(testId(id), name, {
    config: { kind: 'connectedSmtp', connectionId: account.id, from, fromName: '' },
  })
}

const catalog = handleSiteConnectionsCatalog({
  body: [
    {
      providerId: 'smtp',
      displayName: 'SMTP',
      description: '',
      documentationUrl: '',
      maturity: '',
      categories: ['email'],
      capabilities: ['emailSend'],
      setup: 'smtp',
      accountSchema: '',
      smsSendSchema: '',
      logoHash: '',
    },
  ],
})

test('groups senders and shows an unused sending account', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account, unused] }),
    handleSiteIntegrationsList({
      body: [
        { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true },
        sender(2, 'Announcements', 'updates@example.com'),
      ],
    }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const marketing = screen.getByRole('region', { name: 'Marketing relay' })
  const newsletter = marketing.getByRole('row', { name: /Newsletter/ })
  await expect.element(newsletter.getByText('news@example.com')).toBeVisible()
  await expect.element(newsletter.getByText('Email')).toBeVisible()
  await expect.element(newsletter.getByText('Default')).toBeVisible()
  await expect.element(newsletter.getByText('Enabled')).toBeVisible()
  await expect.element(marketing.getByRole('row', { name: /Announcements/ })).toBeVisible()
  const backup = screen.getByRole('region', { name: 'Backup relay' })
  await expect.element(backup.getByText('No senders use this connection.')).toBeVisible()
  await expect.element(backup.getByText('Paused')).toBeVisible()
  await expectAccessible()
})

test('adds a sender to the selected account', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const backup = { ...unused, paused: false }
  const first = { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true }
  const added = emailIntegration(testId(2), 'sales@example.com', {
    config: {
      kind: 'connectedSmtp',
      connectionId: backup.id,
      from: 'sales@example.com',
      fromName: '',
    },
  })
  const records = [first]
  const requests: unknown[] = []
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account, backup] }),
    handleSiteIntegrationsList(() => HttpResponse.json(records)),
    handleSiteIntegrationsCreate(async ({ request }) => {
      requests.push(await request.json())
      records.push(added)
      return HttpResponse.json(added, { status: 201 })
    }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const group = screen.getByRole('region', { name: 'Backup relay' })
  await group.getByRole('button', { name: 'Add sender' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add sender to Backup relay' })
  await dialog.getByRole('textbox', { name: 'From address' }).fill('sales@example.com')
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  await expect.element(group.getByRole('row', { name: /sales@example.com/ })).toBeVisible()
  expect(requests).toMatchObject([
    {
      config: { kind: 'connectedSmtp', connectionId: backup.id, from: 'sales@example.com' },
    },
  ])
})

test('a read-only Member can see channel settings and an empty account list', async () => {
  const workspace = workspacePayload({ permissions: [], requireConfirmedOptIn: true })
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [] }),
    handleSiteIntegrationsList({ body: [] }),
    catalog,
  )
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  await expect.element(screen.getByText('No providers connected yet')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Add integration' }))
    .not.toBeInTheDocument()
  await screen.getByRole('tab', { name: 'Channel settings' }).click()
  await expect.element(screen.getByRole('heading', { name: 'Confirmed opt-in' })).toBeVisible()
  await expectAccessible()
})

test('reviews dependencies before removing an account with senders', async () => {
  const workspace = workspacePayload({ permissions: ['integrations:manage'] })
  const newsletter = { ...sender(1, 'Newsletter', 'news@example.com'), isDefault: true }
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteConnectionsDependencies({
      body: { senders: [{ id: newsletter.id, name: newsletter.name }], orderSubscription: false },
    }),
    handleSiteIntegrationsList({ body: [newsletter] }),
    handleSiteAuditList(() => problem(402)),
    catalog,
  )

  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(Route, { workspaceId: workspace.id }),
  )
  const group = screen.getByRole('region', { name: 'Marketing relay' })
  await group.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Review uses' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Review uses' })
  await expect.element(dialog.getByText('Newsletter')).toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'Delete connection' }))
    .not.toBeInTheDocument()
})
