import { defaultParseSearch } from '@tanstack/react-router'
import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'
import type { Locator } from 'vitest/browser'

import {
  handleSiteAuditList,
  handleSiteConnectionsCatalog,
  handleSiteConnectionsList,
  handleSiteConnectionsSenderOptions,
  handleSiteWorkspacesList,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsRegenerateKey,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsDelete,
  handleSiteIntegrationsList,
  handleSiteIntegrationsSaveCredentials,
  handleSiteIntegrationsUpdate,
  handleSiteSendingDomainsList,
  handleSiteSetupChecklistGet,
} from '../../generated/site/msw.gen.ts'
import type {
  ConnectionResource,
  Permission,
  SiteIntegrationResource,
  SiteTelegramConfig,
  SiteTwilioApiKeyConfig,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { Route as sendingProvidersRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  emailIntegration,
  page,
  testId,
  workspace as workspacePayload,
} from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { linkTarget, routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { docsLink } from '../../utils/docs.ts'
import { SendingProvidersPage } from './settings/sending-providers.tsx'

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

async function render(workspace = manager) {
  worker.use(handleSiteWorkspacesList({ body: [workspace] }))
  const { screen } = await renderWithRouter(
    <SendingProvidersPage />,
    routeMount(sendingProvidersRoute, { workspaceId: workspace.id }),
  )
  return screen
}

// Opens the setup and chooses the tab its Provider is on.
async function openProviders(screen: Screen, tab: 'Email' | 'SMS' | 'Messengers') {
  await screen.getByRole('button', { name: 'Add integration' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('tab', { name: tab }).click()
  return dialog
}

// Opens the form of a new sender on the Connection, from the Providers shown.
async function openSenderForm(dialog: Locator, connection: ConnectionResource) {
  await dialog.getByRole('button', { name: connection.providerId.toUpperCase() }).click()
  await dialog.getByRole('button', { name: connection.name }).click()
}

// Adds a sender of email to the Connection: `fill` types into its form before it is sent. The dialog is
// returned for what the test checks after.
async function addSender(
  screen: Screen,
  connection: ConnectionResource,
  fill?: (dialog: Locator) => Promise<void>,
) {
  const dialog = await openProviders(screen, 'Email')
  await openSenderForm(dialog, connection)
  await fill?.(dialog)
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  return dialog
}

async function connectTestInbox(screen: Screen, check?: (dialog: Locator) => Promise<void>) {
  const dialog = await openProviders(screen, 'Email')
  await dialog.getByRole('button', { name: /^Test inbox/ }).click()
  await check?.(dialog)
  await dialog.getByRole('button', { name: 'Connect provider' }).click()
}

// Opens the actions of the only provider listed; its account has a menu of its own.
async function openRowActions(screen: Screen) {
  await screen.getByRole('row').getByRole('button', { name: 'More actions' }).click()
}

const relayConnection = senderConnection(testId(44), 'smtp', 'Relay account')
const sesConnection = senderConnection(testId(45), 'ses', 'Email account')
const botConnection = senderConnection(testId(46), 'telegram', 'News bot account')
const twilioConnection = senderConnection(testId(47), 'twilio', 'SMS account')

// How the catalog describes the Provider of each Connection.
const PROVIDER_SETUPS = [
  { providerId: 'smtp', setup: 'smtp', capabilities: ['emailSend'], smsSendSchema: '' },
  { providerId: 'ses', setup: 'ses', capabilities: ['emailSend'], smsSendSchema: '' },
  { providerId: 'telegram', setup: 'telegram', capabilities: ['telegramBot'], smsSendSchema: '' },
  {
    providerId: 'twilio',
    setup: 'sms',
    capabilities: ['smsSend'],
    smsSendSchema: JSON.stringify({
      type: 'object',
      properties: { from: { type: 'string' } },
      required: ['from'],
    }),
  },
]

function senderConnection(id: string, providerId: string, name: string): ConnectionResource {
  return {
    id,
    providerId,
    name,
    settingsVersion: 1,
    paused: false,
    managed: false,
    canChangeAuthorization: true,
    canSetPause: true,
    canDelete: true,
    orderSubscriptionState: 'inactive',
  }
}

async function chooseConnection(screen: Screen, dialog: Locator, name: string) {
  await dialog.getByLabelText(/^Connection/).click()
  await screen.getByRole('option', { name }).click()
}

async function typeFrom(dialog: Locator) {
  await dialog.getByLabelText(/^From address/).fill('hi@acme.com')
}

// The list, and each Integration on its own: what an Integration's edit window opens with.
const list = (items: SiteIntegrationResource[]) => [
  handleSiteIntegrationsList({ body: items }),
  handleSiteIntegrationsGet(({ params }) => {
    const found = items.find((item) => item.id === params.id)
    return found ? HttpResponse.json(found) : problem(404)
  }),
]

const create = (bodies: unknown[]) => handleSiteIntegrationsCreate(recording(bodies, smtp, 201))

// Without a license the history row action probes the Audit log and is not offered.
beforeEach(() => {
  worker.use(
    handleSiteAuditList(() => problem(402)),
    handleSiteConnectionsCatalog({
      body: PROVIDER_SETUPS.map((setup) => ({
        ...setup,
        displayName: setup.providerId.toUpperCase(),
        description: '',
        documentationUrl: '',
        maturity: 'stable',
        categories: [],
        accountSchema: '',
        logoHash: '',
      })),
    }),
    handleSiteConnectionsList({
      body: [relayConnection, sesConnection, botConnection, twilioConnection],
    }),
    // A sender of email goes on to its domain once it is saved.
    handleSiteSendingDomainsList({ body: page([]) }),
    handleSiteSetupChecklistGet({ body: { dismissed: false, completedAt: null, senders: [] } }),
  )
})

test('refreshing reads the updated connected providers', async () => {
  worker.use(...list([smtp]))
  const screen = await render()

  await expect.element(screen.getByText('Primary SMTP')).toBeInTheDocument()
  await expectAccessible()

  const refresh = screen.getByRole('button', { name: 'Refresh' })
  worker.use(...list([{ ...smtp, name: 'Updated SMTP' }]))
  await refresh.click()
  await expect.element(screen.getByText('Updated SMTP')).toBeInTheDocument()
})

test('filters connected providers and keeps the search when refreshing', async () => {
  worker.use(...list([smtp, emailIntegration(testId(2), 'Backup SMTP')]))
  const screen = await render()
  const search = screen.getByRole('textbox', { name: 'Search', exact: true })
  await search.fill('backup')
  await expect.element(screen.getByText('Backup SMTP')).toBeVisible()
  await expect.element(screen.getByText('Primary SMTP')).not.toBeInTheDocument()
  worker.use(...list([smtp, emailIntegration(testId(2), 'New backup')]))
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.element(screen.getByText('New backup')).toBeVisible()
  await search.fill('missing')
  await expect.element(screen.getByText('No matching records')).toBeVisible()
  await search.fill('')
  await expect.element(screen.getByText('Primary SMTP')).toBeVisible()
})

// The server names a provider left unnamed after where it sends from, and makes the first of a
// Channel its default: the form sends what was typed.
test('connects an SMTP provider as typed', async () => {
  const bodies: unknown[] = []
  worker.use(...list([]), create(bodies))
  const screen = await render()

  await addSender(screen, relayConnection, async (dialog) => {
    await typeFrom(dialog)
    await expect
      .element(dialog.getByRole('link', { name: 'How to connect SMTP' }))
      .toHaveAttribute('href', docsLink('integration-smtp'))
  })

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: '',
        isDefault: false,
        maxPerSecond: null,
        maxPerDay: null,
        config: {
          kind: 'connectedSmtp',
          connectionId: relayConnection.id,
          from: 'hi@acme.com',
          fromName: '',
        },
      },
    ])
})

test.each([relayConnection, sesConnection])(
  'an empty Submit on the $name marks the From address and sends nothing',
  async (connection) => {
    const bodies: unknown[] = []
    worker.use(...list([]), create(bodies))
    const screen = await render()

    const dialog = await addSender(screen, connection)
    const address = dialog.getByLabelText(/^From address/)
    await expect.element(address).toBeInvalid()
    expect(bodies).toEqual([])

    await address.fill('hi@acme.com')
    await userEvent.tab()
    await expect.element(address).toBeValid()
  },
)

test('a second provider is the default only when asked, and may be named', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), create(bodies))
  const screen = await render()

  await addSender(screen, relayConnection, async (dialog) => {
    await typeFrom(dialog)
    await dialog.getByRole('button', { name: 'Advanced settings' }).click()
    await dialog.getByLabelText(/^Name/).fill(' Mailer ')
    await dialog.getByLabelText('Set as default').click()
    await expectAccessible()
  })

  await expect.poll(() => bodies).toMatchObject([{ name: ' Mailer ', isDefault: true }])
})

test('creates a sender from an SES Connection without accepting credentials', async () => {
  const bodies: unknown[] = []
  worker.use(...list([]), create(bodies))
  const screen = await render()

  await addSender(screen, sesConnection, async (dialog) => {
    await expect.element(dialog.getByLabelText(/^Custom endpoint/)).not.toBeInTheDocument()
    await expect.element(dialog.getByLabelText(/^Secret access key/)).not.toBeInTheDocument()
    await typeFrom(dialog)
    await dialog.getByLabelText(/^From name/).fill('Acme')
  })
  await expect
    .poll(() => bodies)
    .toMatchObject([
      { config: { kind: 'connectedSes', connectionId: sesConnection.id, fromName: 'Acme' } },
    ])
})

// A configuration set is named as SES names one: a name it would not take is flagged at the first
// submit, and nothing is sent until it is fixed.
test('checks an SES configuration set name at the submit', async () => {
  const bodies: unknown[] = []
  worker.use(...list([]), create(bodies))
  const screen = await render()

  const dialog = await addSender(screen, sesConnection, async (form) => {
    await typeFrom(form)
    await form.getByLabelText(/^Configuration set/).fill('my set')
    await form.getByLabelText(/^From address/).click()
    await expect.element(form.getByLabelText(/^Configuration set/)).toBeValid()
  })
  await expect.element(dialog.getByLabelText(/^Configuration set/)).toBeInvalid()
  expect(bodies).toEqual([])

  await dialog.getByLabelText(/^Configuration set/).fill('marketing')
  await dialog.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ config: { kind: 'connectedSes', configurationSet: 'marketing' } }])
})

test('connects the Test inbox with no credentials form', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), create(bodies))
  const screen = await render()

  await connectTestInbox(screen, async (dialog) => {
    await expect
      .element(dialog.getByText(/keeps every message it is given and delivers none/))
      .toBeInTheDocument()
    await expect.element(dialog.getByLabelText(/^SMTP host/)).not.toBeInTheDocument()
    await expect.element(dialog.getByLabelText(/^From address/)).not.toBeInTheDocument()
  })

  await expect.poll(() => bodies).toEqual([{ config: { kind: 'inbox' } }])
})

test('says why a second Test inbox is refused', async () => {
  worker.use(
    ...list([]),
    handleSiteIntegrationsCreate(() =>
      problem(409, { detail: 'The workspace already has a Test inbox' }),
    ),
  )
  const screen = await render()

  await connectTestInbox(screen)

  await expect
    .element(screen.getByText('The workspace already has a Test inbox'))
    .toBeInTheDocument()
})

// Deleting is for good, so the person types the provider's name before the button enables.
async function confirmDelete(screen: Screen) {
  await openRowActions(screen)
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/cannot be restored/)).toBeInTheDocument()
  await dialog.getByLabelText('Type Primary SMTP to confirm').fill('Primary SMTP')
  await dialog.getByRole('button', { name: 'Delete' }).click()
}

test('deletes a provider once its name is typed', async () => {
  let deleted = false
  worker.use(
    ...list([smtp]),
    handleSiteIntegrationsDelete(() => {
      deleted = true
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const screen = await render()

  await confirmDelete(screen)

  await expect.poll(() => deleted).toBe(true)
  await expect.element(screen.getByText('Provider deleted')).toBeInTheDocument()
})

test('a provider that live work uses is not deleted and the work is named', async () => {
  worker.use(
    ...list([smtp]),
    handleSiteIntegrationsDelete(() =>
      problem(409, { usedBy: [{ kind: 'broadcast', id: testId(7), name: 'Summer sale teaser' }] }),
    ),
  )
  const screen = await render()

  await confirmDelete(screen)

  await expect.element(screen.getByText('Failed to delete the provider')).toBeInTheDocument()
  await expect.element(screen.getByText(/Broadcast "Summer sale teaser"/)).toBeInTheDocument()
})
test('reports a create failure', async () => {
  worker.use(
    ...list([]),
    handleSiteIntegrationsCreate(() => problem(400, { detail: 'bad host' })),
  )
  const screen = await render()

  await addSender(screen, relayConnection, typeFrom)

  await expect.element(screen.getByText('Failed to save provider')).toBeInTheDocument()
})

const limited: SiteIntegrationResource = {
  ...smtp,
  maxPerSecond: 14,
  maxPerDay: 50000,
  providerLimit: {
    perSecond: { limit: 14, source: 'manual' },
    perDay: { limit: 50000, source: 'manual' },
    sentLast24h: 1200,
    warnings: [],
  },
}

const update = (bodies: unknown[]) => handleSiteIntegrationsUpdate(recording(bodies, limited))
const saveCredentials = (bodies: unknown[]) =>
  handleSiteIntegrationsSaveCredentials(recording(bodies, limited))

test('a provider warning opens details for its row, including for a read-only member', async () => {
  const configured: SiteIntegrationResource = {
    ...smtp,
    inbound: {
      adapter: 'mailgun',
      signingKey: '',
      secretsSet: ['signingKey'],
      secretsRetiring: [],
    },
  }
  worker.use(...list([configured, { ...limited, id: testId(2), name: 'Backup SMTP' }]))
  const screen = await render(workspaceWith([]))

  const row = screen.getByRole('row', { name: /Primary SMTP/ })
  await expect.element(row.getByText('Per second: Unlimited')).toBeVisible()
  await expect
    .element(
      screen.getByRole('row', { name: /Backup SMTP/ }).getByRole('button', { name: 'No limit' }),
    )
    .not.toBeInTheDocument()
  await row.getByRole('button', { name: 'No limit' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Provider issues: Primary SMTP' })
  await expect.element(dialog).toBeVisible()
  await expectAccessible()
})

test('connects a provider with a Provider limit', async () => {
  const bodies: unknown[] = []
  worker.use(...list([]), create(bodies))
  const screen = await render()

  await addSender(screen, relayConnection, async (dialog) => {
    await typeFrom(dialog)
    await dialog.getByRole('button', { name: 'Advanced settings' }).click()
    await dialog.getByLabelText('Max per second').fill('5')
    await dialog.getByLabelText('Max per 24 hours').fill('1000')
  })

  await expect.poll(() => bodies).toMatchObject([{ maxPerSecond: 5, maxPerDay: 1000 }])
})

test('saves the limits over the provider as read, and a blank clears one', async () => {
  const bodies: unknown[] = []
  worker.use(...list([limited]), update(bodies))
  const screen = await render()

  await openRowActions(screen)
  await screen.getByRole('menuitem', { name: 'Provider limit' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByLabelText('Max per second')).toHaveValue('14')
  await dialog.getByLabelText('Max per second').fill('20')
  await dialog.getByLabelText('Max per 24 hours').clear()
  await dialog.getByRole('button', { name: 'Save limits' }).click()

  await expect.poll(() => bodies).toEqual([{ ...limited, maxPerSecond: 20, maxPerDay: null }])
})

const amazonConfig = {
  kind: 'ses',
  region: 'ru-central1',
  accessKeyId: '',
  secretAccessKey: '',
  accessKeyIdLast4: 'WXYZ',
  from: 'hi@acme.com',
  fromName: '',
  configurationSet: '',
  configurationSetMissing: false,
} as const

const compatibleConfig = {
  ...amazonConfig,
  kind: 'sesCompatible',
  endpoint: 'https://email.example.com',
} as const

test('a stopped provider leads with the hold and explains its other issues in the same dialog', async () => {
  const ses: SiteIntegrationResource = {
    ...limited,
    id: testId(3),
    name: 'Amazon SES',
    provider: 'ses',
    config: {
      ...amazonConfig,
      configurationSet: 'marketing',
      configurationSetMissing: true,
    },
    providerLimit: {
      ...limited.providerLimit,
      warnings: ['providerQuotaUnavailable', 'providerStopped'],
    },
  }
  worker.use(...list([smtp, ses]))
  const screen = await render()
  await screen
    .getByRole('row', { name: /Amazon SES/ })
    .getByRole('button', { name: 'Stopped' })
    .click()
  const dialog = screen.getByRole('dialog', { name: 'Provider issues: Amazon SES' })
  await expect.element(dialog.getByText(/the provider has paused sending/i)).toBeVisible()
  await expect.element(dialog.getByText(/configuration set “marketing”/)).toBeVisible()
  await expect.element(dialog.getByText(/without the provider quota/i)).toBeVisible()
})

test('an SES-compatible service keeps both values: the refusal of a blank shows on its field', async () => {
  const compatible: SiteIntegrationResource = {
    ...limited,
    provider: 'ses',
    config: compatibleConfig,
  }
  worker.use(
    ...list([compatible]),
    handleSiteIntegrationsUpdate(() =>
      problem(400, { errors: { maxPerDay: ['an SES-compatible service needs this limit'] } }),
    ),
  )
  const screen = await render()

  await openRowActions(screen)
  await screen.getByRole('menuitem', { name: 'Provider limit' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/so both are required/)).toBeInTheDocument()
  const perDay = dialog.getByLabelText(/^Max per 24 hours/)
  await perDay.clear()
  await dialog.getByRole('button', { name: 'Save limits' }).click()

  await expect.element(perDay).toBeInvalid()
  await expect.element(perDay).toHaveAccessibleDescription(/needs this limit/)
  await expect.element(dialog).toBeInTheDocument()
})

test('moves an existing SMTP sender to a Connection and preserves its From settings', async () => {
  const bodies: unknown[] = []
  const sender: SiteIntegrationResource = {
    ...smtp,
    config: {
      kind: 'smtp',
      host: 'smtp.example.com',
      port: 587,
      username: 'mailer',
      password: '',
      from: 'a@acme.com',
      fromName: 'Acme',
    },
  }
  worker.use(...list([sender]), saveCredentials(bodies))
  const screen = await render()
  const dialog = await openCredentials(screen)

  await expect.element(dialog.getByLabelText(/^From address/)).toHaveValue('a@acme.com')
  await expect.element(dialog.getByLabelText(/^SMTP host/)).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Save sender' }).click()
  await expect.element(dialog.getByLabelText(/^Connection/)).toBeInvalid()
  expect(bodies).toEqual([])

  await chooseConnection(screen, dialog, relayConnection.name)
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        config: {
          kind: 'connectedSmtp',
          connectionId: relayConnection.id,
          from: 'a@acme.com',
          fromName: 'Acme',
        },
      },
    ])
})

test('moves an existing SES sender to an SES Connection', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...list([{ ...smtp, provider: 'ses', config: { ...amazonConfig, configurationSet: 'news' } }]),
    saveCredentials(bodies),
  )
  const screen = await render()
  const dialog = await openCredentials(screen)

  await chooseConnection(screen, dialog, sesConnection.name)
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        config: {
          kind: 'connectedSes',
          connectionId: sesConnection.id,
          from: 'hi@acme.com',
          fromName: '',
          configurationSet: 'news',
        },
      },
    ])
})

test('the Test inbox has no credentials to save', async () => {
  const inbox: SiteIntegrationResource = { ...smtp, provider: 'inbox', config: { kind: 'inbox' } }
  worker.use(...list([inbox]))
  const screen = await render()

  await openRowActions(screen)
  await expect.element(screen.getByRole('menuitem', { name: 'Provider limit' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit sender' }))
    .not.toBeInTheDocument()
})

// A provider someone else deletes while its window is open: every write of the window answers 404,
// and the list that loads after it no longer has the provider.
const deletedMeanwhile = (row: SiteIntegrationResource) => {
  let rows = [row]
  return {
    list: [
      handleSiteIntegrationsList(() => HttpResponse.json(rows)),
      handleSiteIntegrationsGet(({ params }) => {
        const found = rows.find((item) => item.id === params.id)
        return found ? HttpResponse.json(found) : problem(404)
      }),
    ],
    gone: () => {
      rows = []
      return problem(404, { title: 'Not Found', detail: 'integration not found' })
    },
  }
}

const GONE =
  'This provider was deleted, so the change was not made. The list shows the providers that remain.'

test('a Provider limit window whose provider was deleted closes and the list drops it', async () => {
  const deleted = deletedMeanwhile(limited)
  worker.use(...deleted.list, handleSiteIntegrationsUpdate(deleted.gone))
  const screen = await render()

  await openRowActions(screen)
  await screen.getByRole('menuitem', { name: 'Provider limit' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Save limits' }).click()

  await expect.element(screen.getByText(GONE)).toBeInTheDocument()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expect.element(screen.getByText('Primary SMTP')).not.toBeInTheDocument()
})

test('makes another provider the default, and the default offers no such action', async () => {
  const backup: SiteIntegrationResource = {
    ...smtp,
    id: testId(2),
    name: 'Backup SMTP',
    isDefault: false,
  }
  const bodies: unknown[] = []
  worker.use(...list([smtp, backup]), update(bodies))
  const screen = await render()

  await screen
    .getByRole('row', { name: /Primary SMTP/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await expect.element(screen.getByRole('menuitem', { name: 'Provider limit' })).toBeInTheDocument()
  const setAsDefaultMenuitem = screen.getByRole('menuitem', { name: 'Set as default' }).elements()
  expect(setAsDefaultMenuitem).toEqual([])
  await userEvent.keyboard('{Escape}')

  await screen
    .getByRole('row', { name: /Backup SMTP/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Set as default' }).click()

  await expect.poll(() => bodies).toEqual([{ isDefault: true }])
  await expect.element(screen.getByText('Default provider changed')).toBeInTheDocument()
})

test('a member without integrations:manage reads the providers but does not change them', async () => {
  worker.use(...list([smtp]))
  const screen = await render(workspaceWith([]))

  await expect.element(screen.getByText('Primary SMTP')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Add integration' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Delete' })).not.toBeInTheDocument()
  const rowActions = screen
    .getByRole('row')
    .getByRole('button', { name: 'More actions' })
    .elements()
  expect(rowActions).toEqual([])
})

test("a provider's history opens the Audit log filtered to it", async () => {
  worker.use(...list([smtp]), handleSiteAuditList({ body: { nextCursor: null, items: [] } }))
  const screen = await render()

  await openRowActions(screen)
  const history = screen.getByRole('menuitem', { name: 'View history' })
  await expect.element(history).toBeInTheDocument()
  const href = history.element().getAttribute('href') ?? ''
  // Read back as the router reads it: it quotes a string that would parse as a number.
  expect(defaultParseSearch(href.slice(href.indexOf('?')))).toEqual({
    targetType: 'integration',
    targetId: testId(1),
  })
})

test('a member who reads the Audit log but cannot manage providers gets only the history', async () => {
  worker.use(...list([smtp]), handleSiteAuditList({ body: { nextCursor: null, items: [] } }))
  const screen = await render(workspaceWith([]))

  await openRowActions(screen)
  await expect.element(screen.getByRole('menuitem', { name: 'View history' })).toBeInTheDocument()
  const deleteMenuitem = screen.getByRole('menuitem', { name: 'Delete' }).elements()
  expect(deleteMenuitem).toEqual([])
})

// An SMTP provider that reads its callbacks with Postmark, its secret rotating.
const withPostmark: SiteIntegrationResource = {
  ...smtp,
  inbound: {
    adapter: 'postmark',
    user: 'hook',
    secret: '',
    secretsSet: ['secret'],
    secretsRetiring: ['secret'],
  },
}

// Opens the inbound settings of the only provider listed.
async function openInbound(screen: Screen) {
  await openRowActions(screen)
  await screen.getByRole('menuitem', { name: 'Inbound' }).click()
}

test.each([
  { receivedAt: null, text: 'No delivery notice has arrived yet' },
  { receivedAt: '2026-01-03T12:34:00Z', text: /Last delivery notice received.*2026/ },
])(
  'shows the delivery notice receipt in Inbound settings when $receivedAt',
  async ({ receivedAt, text }) => {
    worker.use(...list([{ ...withPostmark, lastDeliveryNoticeAt: receivedAt }]))
    const screen = await render()

    await openInbound(screen)
    await expect.element(screen.getByText(text)).toBeInTheDocument()
    await expectAccessible()
  },
)

// The inbound settings of the only provider listed, opened on a server that refuses every save with
// the problem given.
async function openInboundRefusing(refusal: Record<string, unknown>) {
  worker.use(
    ...list([smtp]),
    handleSiteIntegrationsUpdate(() => problem(400, refusal)),
  )
  const screen = await render()
  await openInbound(screen)
  return screen
}

const updates = (bodies: unknown[], answer = withPostmark) =>
  handleSiteIntegrationsUpdate(recording(bodies, answer))

async function chooseAdapter(screen: Screen, name: string) {
  await screen.getByRole('combobox', { name: 'Inbound adapter' }).click()
  await screen.getByRole('option', { name }).click()
}

const TOPIC = 'arn:aws:sns:eu-west-1:123456789012:ses-events'

async function chooseSesForm(screen: Screen, name: string) {
  await screen.getByRole('combobox', { name: 'How SES delivers its events' }).click()
  await screen.getByRole('option', { name }).click()
}

test('chooses the SES inbound adapter and sends it with its topic', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await openInbound(screen)
  await chooseAdapter(screen, 'Amazon SES')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...smtp, inbound: { adapter: 'ses', form: { form: 'sns', topic: TOPIC } } }])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('chooses the SES event-publishing form and sends its user name and password', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await openInbound(screen)
  await chooseAdapter(screen, 'Amazon SES')
  await chooseSesForm(screen, 'Event publishing, basic auth')
  await expect.element(screen.getByLabelText(/^SNS topic ARN/)).not.toBeInTheDocument()
  await screen.getByLabelText(/^Basic auth user name/).fill('hook')
  await screen.getByLabelText(/^Basic auth password/).fill('pw')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...smtp,
        inbound: {
          adapter: 'ses',
          form: { form: 'eventPublishing', user: 'hook', secret: 'pw' },
        },
      },
    ])
})

const savedEventPublishing: SiteIntegrationResource = {
  ...smtp,
  inbound: {
    adapter: 'ses',
    form: {
      form: 'eventPublishing',
      user: 'hook',
      secret: '',
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  },
}

test('a saved event-publishing form shows its user name and keeps the password on a blank', async () => {
  worker.use(...list([savedEventPublishing]))
  const screen = await render()
  await openInbound(screen)

  await expect.element(screen.getByLabelText(/^Basic auth user name/)).toHaveValue('hook')
  await expect
    .element(screen.getByLabelText(/^Basic auth password/))
    .toHaveAttribute('placeholder', 'Stored. Leave blank to keep it.')
})

test('switching the SES form starts the other form blank and sends it in full', async () => {
  const bodies: unknown[] = []
  worker.use(...list([savedEventPublishing]), updates(bodies))
  const screen = await render()
  await openInbound(screen)

  await chooseSesForm(screen, 'SNS notifications')
  await expect.element(screen.getByLabelText(/^SNS topic ARN/)).toHaveValue('')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...savedEventPublishing,
        inbound: { adapter: 'ses', form: { form: 'sns', topic: TOPIC } },
      },
    ])
})

test("the server's refusal of the topic lands on its field", async () => {
  const screen = await openInboundRefusing({
    errors: { 'inbound.form.topic': ['is not an SNS topic ARN'] },
  })

  await chooseAdapter(screen, 'Amazon SES')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByLabelText(/^SNS topic ARN/))
    .toHaveAccessibleDescription(/is not an SNS topic ARN/)
})

// A refusal of the form as a whole has no field of its own below it: it shows on the field that
// holds it, the SES form's choice, or the adapter's choice for the adapter as a whole.
test('a refusal of the whole SES form shows in the form', async () => {
  const screen = await openInboundRefusing({
    errors: { 'inbound.form': ['needs the settings of its form in full'] },
  })

  await chooseAdapter(screen, 'Amazon SES')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'How SES delivers its events' }))
    .toHaveAccessibleDescription(/needs the settings of its form in full/)
})

test('a refusal of the adapter as a whole shows on the adapter choice', async () => {
  const screen = await openInboundRefusing({
    errors: { 'inbound.adapter': ['this provider does not take that adapter'] },
  })

  await chooseAdapter(screen, 'Amazon SES')
  await screen.getByLabelText(/^SNS topic ARN/).fill(TOPIC)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Inbound adapter' }))
    .toHaveAccessibleDescription(/this provider does not take that adapter/)
})

test('a saved SES adapter shows its topic', async () => {
  const saved: SiteIntegrationResource = {
    ...smtp,
    inbound: { adapter: 'ses', form: { form: 'sns', topic: TOPIC } },
  }
  worker.use(...list([saved]))
  const screen = await render()
  await openInbound(screen)

  await expect.element(screen.getByLabelText(/^SNS topic ARN/)).toHaveValue(TOPIC)
  await expect
    .element(screen.getByRole('combobox', { name: 'Inbound adapter' }))
    .toHaveValue('Amazon SES')
})

test('changing the adapter starts the new one blank, with nothing carried over', async () => {
  const bodies: unknown[] = []
  const saved: SiteIntegrationResource = {
    ...smtp,
    inbound: {
      adapter: 'postmark',
      user: 'pm-user',
      secret: '',
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  }
  worker.use(...list([saved]), updates(bodies))
  const screen = await render()
  await openInbound(screen)

  await chooseAdapter(screen, 'Amazon SES')
  await chooseSesForm(screen, 'Event publishing, basic auth')
  await expect.element(screen.getByLabelText(/^Basic auth user name/)).toHaveValue('')
  await expect
    .element(screen.getByLabelText(/^Basic auth password/))
    .not.toHaveAttribute('placeholder', 'Stored. Leave blank to keep it.')
  await screen.getByLabelText(/^Basic auth user name/).fill('hook')
  await screen.getByLabelText(/^Basic auth password/).fill('pw')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...saved,
        inbound: { adapter: 'ses', form: { form: 'eventPublishing', user: 'hook', secret: 'pw' } },
      },
    ])
})

test('the server refuses a secret on its field', async () => {
  const screen = await openInboundRefusing({
    errors: { 'inbound.secret': ['is required'] },
  })

  await chooseAdapter(screen, 'Postmark')
  await screen.getByLabelText(/^Basic auth user name/).fill('hook')
  await screen.getByLabelText(/^Basic auth password/).fill('nope')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByLabelText(/^Basic auth password/))
    .toHaveAccessibleDescription(/is required/)
})

test('chooses the Postmark inbound adapter and sends it with its basic auth', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await openInbound(screen)
  await chooseAdapter(screen, 'Postmark')
  await screen.getByLabelText(/^Basic auth user name/).fill('pm-user')
  await screen.getByLabelText(/^Basic auth password/).fill('pm-password')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...smtp,
        inbound: { adapter: 'postmark', user: 'pm-user', secret: 'pm-password' },
      },
    ])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('chooses the Mailgun inbound adapter and sends it with its signing key', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await openInbound(screen)
  await chooseAdapter(screen, 'Mailgun')
  await screen.getByLabelText(/^HTTP webhook signing key/).fill('signing-value')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...smtp,
        inbound: { adapter: 'mailgun', signingKey: 'signing-value' },
      },
    ])
})

test('a saved Postmark adapter shows its user and keeps its stored password when left blank', async () => {
  const bodies: unknown[] = []
  const saved: SiteIntegrationResource = {
    ...smtp,
    inbound: {
      adapter: 'postmark',
      user: 'pm-user',
      secret: '',
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  }
  worker.use(...list([saved]), updates(bodies))
  const screen = await render()
  await openInbound(screen)

  await expect.element(screen.getByLabelText(/^Basic auth user name/)).toHaveValue('pm-user')
  await expect.element(screen.getByLabelText(/^Basic auth password/)).toHaveValue('')
  await screen.getByLabelText(/^Basic auth user name/).fill('pm-user-2')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    // The saved adapter is sent as it was read, its secret blank: the server keeps the stored one.
    .toEqual([{ ...saved, inbound: { ...saved.inbound, user: 'pm-user-2' } }])
})

test('a saved secret shows blank, a blank keeps it and a new value starts a rotation', async () => {
  const stored: SiteIntegrationResource = {
    ...smtp,
    inbound: {
      adapter: 'postmark',
      user: 'hook',
      secret: '',
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  }
  const bodies: unknown[] = []
  worker.use(...list([stored]), updates(bodies))
  const screen = await render()
  await openInbound(screen)

  const secret = screen.getByLabelText(/^Basic auth password/)
  await expect.element(secret).toHaveValue('')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toEqual([stored])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()

  await openInbound(screen)
  await screen.getByLabelText(/^Basic auth password/).fill('new-password')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([stored, { ...stored, inbound: { ...stored.inbound, secret: 'new-password' } }])
})

test('retires the old secrets of a rotating adapter', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...list([withPostmark]),
    handleSiteIntegrationsUpdate(
      recording(bodies, {
        ...withPostmark,
        inbound: {
          adapter: 'postmark',
          user: 'hook',
          secret: '',
          secretsSet: ['secret'],
          secretsRetiring: [],
        },
      }),
    ),
  )
  const screen = await render()

  await openRowActions(screen)
  await screen.getByRole('menuitem', { name: 'Inbound' }).click()
  await screen.getByRole('button', { name: 'Retire old secrets' }).click()

  await expect.poll(() => bodies).toEqual([{ retireSecrets: true }])
  await expect.element(screen.getByRole('dialog', { name: /^Inbound/ })).toBeInTheDocument()
})

test('regenerates the hook URL after a confirmation', async () => {
  const calls: string[] = []
  worker.use(
    ...list([smtp]),
    handleSiteIntegrationsRegenerateKey(({ params }) => {
      calls.push(params.id)
      return HttpResponse.json({ ...smtp, hookUrl: 'https://app.test/hooks/omik_two' })
    }),
  )
  const screen = await render()

  await openRowActions(screen)
  await screen.getByRole('menuitem', { name: 'Inbound' }).click()
  await screen.getByRole('button', { name: 'Regenerate URL' }).click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Regenerate the hook URL?' }))
    .toBeVisible()
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Regenerate the hook URL?' })
    .getByRole('button', { name: 'Regenerate URL' })
    .click()

  await expect.poll(() => calls).toEqual([testId(1)])
})

// Retiring a rotation's old secrets and a new hook key act on the stored provider: they wait while
// the form holds a change, which a Save sends first.
test('the operations on the hook wait while the form holds a change', async () => {
  worker.use(...list([withPostmark]))
  const screen = await render()
  await openInbound(screen)
  const dialog = screen.getByRole('dialog', { name: /^Inbound/ })

  await expectAccessible()
  await expect.element(dialog.getByRole('button', { name: 'Retire old secrets' })).toBeEnabled()
  await dialog.getByLabelText(/^Basic auth password/).fill('new-password')

  await expect.element(dialog.getByRole('button', { name: 'Retire old secrets' })).toBeDisabled()
  await expect.element(dialog.getByRole('button', { name: 'Regenerate URL' })).toBeDisabled()
})

const telegramConfig: SiteTelegramConfig = {
  kind: 'telegram',
  token: '',
  botId: 7000000001,
  username: 'acme_news_bot',
}

const telegramBot: SiteIntegrationResource = {
  ...smtp,
  id: testId(7),
  name: 'Telegram bot',
  channel: 'telegram',
  provider: 'telegram',
  isDefault: true,
  providerLimit: {
    perSecond: { limit: 30, source: 'provider' },
    perDay: { limit: null, source: null },
    sentLast24h: 0,
    warnings: [],
  },
  config: telegramConfig,
  inbound: { adapter: 'telegram' },
  lastDeliveryNoticeAt: null,
  inboundAdapters: [],
}

test('connecting a Telegram bot warns that its webhook is replaced, then shows the bot', async () => {
  const connectedBot: SiteIntegrationResource = {
    ...telegramBot,
    config: {
      kind: 'connectedTelegram',
      connectionId: botConnection.id,
      botId: telegramConfig.botId,
      username: telegramConfig.username,
    },
  }
  const bodies: unknown[] = []
  let saved: SiteIntegrationResource[] = [smtp]
  worker.use(
    handleSiteIntegrationsList(() => HttpResponse.json(saved)),
    handleSiteIntegrationsCreate(async ({ request }) => {
      bodies.push(await request.json())
      saved = [smtp, connectedBot]
      return HttpResponse.json(connectedBot, { status: 201 })
    }),
  )
  const screen = await render()

  const dialog = await openProviders(screen, 'Messengers')
  await openSenderForm(dialog, botConnection)
  await expect
    .element(dialog.getByText("Connecting replaces the bot's webhook"))
    .toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Add sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: '',
        isDefault: false,
        maxPerSecond: null,
        maxPerDay: null,
        config: { kind: 'connectedTelegram', connectionId: botConnection.id },
      },
    ])
  const account = screen.getByRole('region', { name: botConnection.name })
  await expect.element(account.getByText('@acme_news_bot')).toBeInTheDocument()
})

test("a Telegram bot's inbound settings offer no adapter to choose", async () => {
  worker.use(...list([telegramBot]))
  const screen = await render()

  await openInbound(screen)

  await expect.element(screen.getByText('https://app.test/hooks/omik_one')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('combobox', { name: 'Inbound adapter' }))
    .not.toBeInTheDocument()
})

async function openCredentials(screen: Screen) {
  await openRowActions(screen)
  await screen.getByRole('menuitem', { name: 'Edit sender' }).click()
  return screen.getByRole('dialog')
}

test('moves a Telegram sender to its bot Connection', async () => {
  const bodies: unknown[] = []
  worker.use(...list([telegramBot]), saveCredentials(bodies))
  const screen = await render()
  const dialog = await openCredentials(screen)

  await expect.element(dialog.getByLabelText(/^Bot token/)).not.toBeInTheDocument()
  await chooseConnection(screen, dialog, botConnection.name)
  await dialog.getByRole('button', { name: 'Save sender' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ config: { kind: 'connectedTelegram', connectionId: botConnection.id } }])
})

const twilioConfig: SiteTwilioApiKeyConfig = {
  kind: 'twilioApiKey',
  accountSid: 'AC-test-account',
  apiKeySid: 'SK-test-key',
  secret: '',
  from: '+15017250604',
  fromKind: 'number',
  callbacksSet: true,
}

const twilioAccount: SiteIntegrationResource = {
  ...smtp,
  id: testId(8),
  name: 'Twilio (+15017250604)',
  channel: 'sms',
  provider: 'twilio',
  isDefault: true,
  config: twilioConfig,
  inbound: { adapter: 'twilio', authToken: '', secretsSet: ['authToken'], secretsRetiring: [] },
  lastDeliveryNoticeAt: null,
  inboundAdapters: [],
  hookUrl: 'https://app.test/hooks/omik_sms',
}

test("a Twilio account's Auth Token is rotated in the inbound settings, its adapter fixed", async () => {
  const bodies: unknown[] = []
  worker.use(...list([twilioAccount]), updates(bodies))
  const screen = await render()
  await openInbound(screen)

  await expect
    .element(screen.getByRole('combobox', { name: 'Inbound adapter' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('combobox', { name: 'Inbound adapter' }))
    .not.toBeInTheDocument()
  await screen.getByLabelText(/^Auth Token/).fill('rotatedauthtoken')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      { ...twilioAccount, inbound: { ...twilioAccount.inbound, authToken: 'rotatedauthtoken' } },
    ])
})

test('creates a Twilio sender using the Connection and no account credentials', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), create(bodies))
  const screen = await render()

  const dialog = await openProviders(screen, 'SMS')
  await openSenderForm(dialog, twilioConnection)
  await expect.element(dialog.getByLabelText(/^Auth Token/)).not.toBeInTheDocument()
  await dialog.getByLabelText(/^Send from/).fill('+15017250604')
  await dialog.getByRole('button', { name: 'Add sender' }).click()
  await expect
    .poll(() => bodies)
    .toMatchObject([
      { config: { kind: 'connectedSms', connectionId: twilioConnection.id, from: '+15017250604' } },
    ])
})

// A Provider whose senders depend on the region chosen first.
function regionCatalog() {
  const smsSendSchema = JSON.stringify({
    type: 'object',
    properties: {
      region: { type: 'string', title: 'Region', enum: ['East', 'West'] },
      from: {
        type: 'string',
        title: 'Approved sender',
        'x-options': { source: 'senders', dependsOn: ['region'] },
      },
    },
    required: ['region', 'from'],
  })
  return handleSiteConnectionsCatalog({
    body: [
      {
        providerId: 'vonage',
        displayName: 'VONAGE',
        description: '',
        documentationUrl: '',
        maturity: 'stable',
        categories: ['sms'],
        capabilities: ['smsSend'],
        setup: 'vonage',
        logoHash: '',
        accountSchema: '',
        smsSendSchema,
      },
    ],
  })
}

test('moving an SMS sender to another Connection clears its sender and region', async () => {
  const account = senderConnection(testId(31), 'vonage', 'Example account')
  const spare = senderConnection(testId(48), 'vonage', 'Spare account')
  worker.use(
    ...list([
      {
        ...twilioAccount,
        provider: 'vonage',
        config: {
          kind: 'connectedSms',
          connectionId: account.id,
          from: 'EastShop',
          dependencies: { region: 'East' },
          callbacksSet: true,
        },
      },
    ]),
    regionCatalog(),
    handleSiteConnectionsList({ body: [relayConnection, account, spare] }),
    handleSiteConnectionsSenderOptions({
      body: { options: [{ value: 'EastShop', label: 'EastShop' }], nextPageToken: '' },
    }),
  )
  const screen = await render()
  const dialog = await openCredentials(screen)
  const region = dialog.getByLabelText(/^Region/)
  const sender = dialog.getByLabelText(/^Approved sender/)
  await expect.element(region).toHaveValue('East')
  await expect.element(sender).toHaveValue('EastShop')

  await dialog.getByLabelText(/^Connection/).click()
  await expect.element(screen.getByRole('option', { name: spare.name })).toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: relayConnection.name }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: spare.name }).click()
  await expect.element(sender).toHaveValue('')
  await expect.element(region).toHaveValue('')
  // The senders wait for a region to be chosen again.
  await expect.element(sender).toBeDisabled()
})

test.each([
  { sender: smtp, link: 'Connect an SMTP, Mailgun or Postmark account', setup: 'email' },
  {
    sender: { ...smtp, provider: 'ses' as const, config: amazonConfig },
    link: 'Connect an SES account',
    setup: 'email',
  },
  { sender: telegramBot, link: 'Connect a Telegram bot', setup: 'telegram' },
  {
    sender: {
      ...twilioAccount,
      config: {
        kind: 'connectedSms' as const,
        connectionId: twilioConnection.id,
        from: '+15017250604',
        callbacksSet: true,
      },
    },
    link: 'Connect an SMS account',
    setup: 'sms',
  },
])('with no account to move a sender to, "$link" opens its setup', async (row) => {
  worker.use(...list([row.sender]), handleSiteConnectionsList({ body: [] }))
  const screen = await render()
  const dialog = await openCredentials(screen)

  const link = dialog.getByRole('link', { name: row.link })
  await expect.element(link).toBeVisible()
  const target = linkTarget(link.element())
  expect(target).toEqual({
    path: `/workspaces/${manager.id}/settings/sending-providers`,
    search: { setup: row.setup },
  })
})

test('a Twilio sender whose callbacks sphericon could not set shows the address to copy', async () => {
  const alphanumeric: SiteIntegrationResource = {
    ...twilioAccount,
    id: testId(9),
    name: 'Alphanumeric',
    isDefault: false,
    hookUrl: 'https://app.test/hooks/omik_alpha',
    config: {
      kind: 'connectedSms',
      connectionId: twilioConnection.id,
      from: 'Acme',
      callbacksSet: false,
    },
  }
  worker.use(...list([twilioAccount, alphanumeric]))
  const screen = await render()

  const row = screen.getByRole('row', { name: /Alphanumeric/ })
  await row.getByRole('button', { name: 'Callbacks not configured' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Provider issues: Alphanumeric' })
  await expect.element(dialog.getByText(alphanumeric.hookUrl)).toBeVisible()
  await expect.element(dialog.getByRole('button', { name: 'Copy' })).toBeVisible()
  await expect.element(dialog.getByText(twilioAccount.hookUrl)).not.toBeInTheDocument()
})

test("a Twilio account's inbound settings rotate its Auth Token with no adapter to choose", async () => {
  worker.use(...list([twilioAccount]))
  const screen = await render()

  await openInbound(screen)

  await expect.element(screen.getByText('https://app.test/hooks/omik_sms')).toBeInTheDocument()
  await expect
    .element(screen.getByRole('combobox', { name: 'Inbound adapter' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByLabelText(/^Auth Token/)).toBeInTheDocument()
})

test('disables one Vonage sender without changing the other sender on its connection', async () => {
  const primary: SiteIntegrationResource = {
    ...smtp,
    name: 'Primary sender',
    provider: 'vonage',
    channel: 'sms',
    config: { kind: 'connectedSms', callbacksSet: false, connectionId: testId(31), from: 'Shop' },
  }
  const secondary: SiteIntegrationResource = {
    ...primary,
    ...limited,
    id: testId(32),
    name: 'Secondary sender',
    provider: 'vonage',
    channel: 'sms',
    isDefault: false,
    config: {
      kind: 'connectedSms',
      callbacksSet: false,
      connectionId: testId(31),
      from: 'ShopSupport',
    },
  }
  const bodies: unknown[] = []
  const disabled = { ...secondary, enabled: false }
  worker.use(
    ...list([primary, secondary]),
    handleSiteIntegrationsUpdate(async (request) => {
      bodies.push(await request.request.json())
      worker.use(...list([primary, disabled]))
      return HttpResponse.json(disabled)
    }),
  )
  const screen = await render()
  const spare = screen.getByRole('row', { name: /Secondary sender/ })
  await expect.element(spare.getByText('ShopSupport')).toBeVisible()
  await expect.element(spare.getByText('Per second: 14')).toBeVisible()
  await spare.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Disable sender' }).click()
  await expect.poll(() => bodies).toEqual([{ enabled: false }])
  await expect.element(spare.getByText('Disabled', { exact: true })).toBeVisible()
  const main = screen.getByRole('row', { name: /Primary sender/ })
  await main.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Disable sender' })).toBeVisible()
})

test('replaces the available sender choices when the region changes', async () => {
  const account = senderConnection(testId(31), 'vonage', 'Example account')
  const { id } = account
  const requests: unknown[] = []
  worker.use(
    ...list([]),
    regionCatalog(),
    handleSiteConnectionsList({ body: [account] }),
    handleSiteConnectionsSenderOptions(async ({ params, request }) => {
      const { dependencies, search, pageToken } = await request.json()
      const region = dependencies?.region ?? ''
      const scope = [region, search ?? '', pageToken ?? ''].join('/')
      requests.push({ id: params.id, scope })
      const [sender, nextPageToken] = answerOf(
        new Map([
          ['East//', ['EastShop', '']],
          ['East/shop/', ['EastShop', 'more']],
          ['East/shop/more', ['EastOutlet', '']],
          ['West//', ['WestShop', '']],
        ]),
        scope,
      )
      return HttpResponse.json({ options: [{ value: sender, label: sender }], nextPageToken })
    }),
  )
  const screen = await render()
  const dialog = await openProviders(screen, 'SMS')
  await openSenderForm(dialog, account)
  const region = dialog.getByLabelText(/^Region/)
  await region.click()
  await screen.getByRole('option', { name: 'East' }).click()
  await dialog.getByRole('textbox', { name: 'Search senders' }).fill('shop')
  await dialog.getByRole('button', { name: 'Load more senders' }).click()
  const sender = dialog.getByLabelText(/^Approved sender/)
  await sender.click()
  await screen.getByRole('option', { name: 'EastOutlet' }).click()
  await expect.element(sender).toHaveValue('EastOutlet')
  await region.click()
  await screen.getByRole('option', { name: 'West' }).click()
  await expect.element(sender).toHaveValue('')
  await sender.click()
  await expect.element(screen.getByRole('option', { name: 'WestShop' })).toBeVisible()
  await expect
    .poll(() => requests)
    .toEqual(
      expect.arrayContaining([
        { id, scope: 'East/shop/more' },
        { id, scope: 'West//' },
      ]),
    )
})
