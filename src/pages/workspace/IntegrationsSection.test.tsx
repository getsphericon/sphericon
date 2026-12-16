import { defaultParseSearch } from '@tanstack/react-router'
import { escapeRegExp } from 'es-toolkit'
import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'
import type { Locator } from 'vitest/browser'

import {
  handleSiteAuditList,
  handleSiteWorkspacesList,
  handleSiteIntegrationsGet,
  handleSiteIntegrationsRegenerateKey,
  handleSiteIntegrationsCreate,
  handleSiteIntegrationsDelete,
  handleSiteIntegrationsList,
  handleSiteIntegrationsSaveCredentials,
  handleSiteIntegrationsUpdate,
} from '../../generated/site/msw.gen.ts'
import type {
  Permission,
  SiteIntegrationResource,
  SiteTelegramConfig,
  SiteTwilioApiKeyConfig,
  SiteTwilioAuthTokenConfig,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { Route as emailRoute } from '../../routes/workspaces/$workspaceId/settings/email.tsx'
import { Route as credentialsRoute } from '../../routes/workspaces/$workspaceId/settings/integrations/$integrationId/credentials.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { emailIntegration, testId, workspace as workspacePayload } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { IntegrationsSection } from './IntegrationsSection.tsx'
import { IntegrationCredentialsPage } from './settings/credentials.tsx'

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
  const { screen } = await renderWithRouter(<IntegrationsSection workspace={workspace} />, {
    ...routeMount(emailRoute, { workspaceId: workspace.id }),
    destinations: [{ route: credentialsRoute, ui: <IntegrationCredentialsPage /> }],
  })
  return screen
}

// Connects a `kind` of provider: opens the Connect provider dialog on it, lets `fill` type into
// it, and sends it. The dialog is returned for what the test checks after.
async function connect(screen: Screen, kind: string, fill?: (dialog: Locator) => Promise<void>) {
  await screen.getByRole('button', { name: 'Add integration' }).click()
  const dialog = screen.getByRole('dialog')
  // A tile is named by its title and the hint under it.
  await dialog.getByRole('button', { name: new RegExp(`^${escapeRegExp(kind)} `) }).click()
  await fill?.(dialog)
  await dialog.getByRole('button', { name: 'Connect provider' }).click()
  return dialog
}

// The two fields an SMTP server needs.
async function smtpServer(dialog: Locator) {
  await dialog.getByLabelText(/^SMTP host/).fill('smtp.acme.com')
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
  worker.use(handleSiteAuditList(() => problem(402)))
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

  await connect(screen, 'SMTP', smtpServer)

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: '',
        isDefault: false,
        maxPerSecond: null,
        maxPerDay: null,
        config: {
          kind: 'smtp',
          host: 'smtp.acme.com',
          port: 587,
          username: '',
          password: '',
          from: 'hi@acme.com',
          fromName: '',
        },
      },
    ])
})

// An empty Submit marks every field the person must fill (ADR 0234) and sends nothing; a field's
// error clears once it is filled and left.
const keepDefaults = async (dialog: Locator) => {
  await expect.element(dialog).toBeVisible()
}
const chooseAuthToken = async (dialog: Locator) => {
  await dialog.getByText('The Auth Token').click()
}
const requiredOnCreate: [tile: string, labels: RegExp[], choose: typeof chooseAuthToken][] = [
  ['SMTP', [/^SMTP host/, /^From address/], keepDefaults],
  [
    'Amazon SES',
    [/^AWS region/, /^Access key ID/, /^Secret access key/, /^From address/],
    keepDefaults,
  ],
  [
    'SES-compatible service',
    [/^Custom endpoint/, /^AWS region/, /^Access key ID/, /^Secret access key/, /^From address/],
    keepDefaults,
  ],
  ['Telegram', [/^Bot token/], keepDefaults],
  ['Twilio', [/^Account SID/, /^API key SID/, /^API key secret/, /^Send from/], keepDefaults],
  ['Twilio', [/^Account SID/, /^Auth Token/, /^Send from/], chooseAuthToken],
]

test.each(requiredOnCreate)(
  'an empty Submit of the %s tile marks every required field and sends nothing',
  async (tile, labels, choose) => {
    const bodies: unknown[] = []
    worker.use(...list([]), create(bodies))
    const screen = await render()

    const dialog = await connect(screen, tile, choose)

    await Promise.all(
      labels.map(async (label) => expect.element(dialog.getByLabelText(label)).toBeInvalid()),
    )
    expect(bodies).toEqual([])

    const first = dialog.getByLabelText(labels.at(0) ?? '')
    // Any text is valid for the first field of a tile, an endpoint's being an https URL.
    await first.fill('https://x.example.com')
    await userEvent.tab()
    await expect.element(first).toBeValid()
  },
)

test('a second provider is the default only when asked, and may be named', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), create(bodies))
  const screen = await render()

  await connect(screen, 'SMTP', async (dialog) => {
    await smtpServer(dialog)
    await dialog.getByRole('button', { name: 'Advanced settings' }).click()
    await dialog.getByLabelText(/^Name/).fill(' Mailer ')
    await dialog.getByLabelText('Set as default').click()
    await expectAccessible()
  })

  await expect.poll(() => bodies).toMatchObject([{ name: ' Mailer ', isDefault: true }])
})

test('connects an Amazon SES provider, which asks for no endpoint', async () => {
  const bodies: unknown[] = []
  worker.use(...list([]), create(bodies))
  const screen = await render()

  await connect(screen, 'Amazon SES', async (dialog) => {
    await expect.element(dialog.getByLabelText(/^Custom endpoint/)).not.toBeInTheDocument()
    await dialog.getByLabelText(/^AWS region/).fill('eu-west-1')
    await dialog.getByLabelText(/^Access key ID/).fill('AKIA')
    await dialog.getByLabelText(/^Secret access key/).fill('shh')
    await dialog.getByLabelText(/^From address/).fill('hi@acme.com')
    await dialog.getByRole('button', { name: 'Advanced settings' }).click()
    await dialog.getByLabelText(/^From name/).fill('Acme')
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
          kind: 'ses',
          region: 'eu-west-1',
          accessKeyId: 'AKIA',
          secretAccessKey: 'shh',
          configurationSet: '',
          from: 'hi@acme.com',
          fromName: 'Acme',
        },
      },
    ])
})

// A configuration set is named as SES names one: a name it would not take is flagged at the first
// submit, and nothing is sent until it is fixed.
test('checks an SES configuration set name at the submit', async () => {
  const bodies: unknown[] = []
  worker.use(...list([]), create(bodies))
  const screen = await render()

  const dialog = await connect(screen, 'Amazon SES', async (form) => {
    await form.getByLabelText(/^AWS region/).fill('eu-west-1')
    await form.getByLabelText(/^Access key ID/).fill('AKIA')
    await form.getByLabelText(/^Secret access key/).fill('shh')
    await form.getByLabelText(/^From address/).fill('hi@acme.com')
    await form.getByLabelText(/^Configuration set/).fill('my set')
    await form.getByLabelText(/^From address/).click()
    await expect.element(form.getByLabelText(/^Configuration set/)).toBeValid()
    await form.getByRole('button', { name: 'Connect provider' }).click()
    await expect.element(form.getByLabelText(/^Configuration set/)).toBeInvalid()
  })
  expect(bodies).toEqual([])

  await dialog.getByLabelText(/^Configuration set/).fill('marketing')
  await dialog.getByRole('button', { name: 'Connect provider' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([{ config: { kind: 'ses', configurationSet: 'marketing' } }])
})

test('connects an SES-compatible service at its own endpoint, with its Provider limit', async () => {
  const bodies: unknown[] = []
  worker.use(...list([]), create(bodies))
  const screen = await render()

  await connect(screen, 'SES-compatible service', async (dialog) => {
    await dialog.getByLabelText(/^Custom endpoint/).fill('https://email.example.com')
    await dialog.getByLabelText(/^AWS region/).fill('ru-central1')
    await dialog.getByLabelText(/^Access key ID/).fill('YC')
    await dialog.getByLabelText(/^Secret access key/).fill('shh')
    await dialog.getByLabelText(/^From address/).fill('hi@acme.com')
    await dialog.getByLabelText(/^Max per second/).fill('1')
    await dialog.getByLabelText(/^Max per 24 hours/).fill('200')
  })

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        maxPerSecond: 1,
        maxPerDay: 200,
        config: {
          kind: 'sesCompatible',
          endpoint: 'https://email.example.com',
          region: 'ru-central1',
        },
      },
    ])
})

test('connects the Test inbox with no credentials form', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), create(bodies))
  const screen = await render()

  await connect(screen, 'Test inbox', async (dialog) => {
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

  await connect(screen, 'Test inbox')

  await expect
    .element(screen.getByText('The workspace already has a Test inbox'))
    .toBeInTheDocument()
})

// Deleting is for good, so the person types the provider's name before the button enables.
async function confirmDelete(screen: Screen) {
  await screen.getByRole('button', { name: 'More actions' }).click()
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

  await connect(screen, 'SMTP', smtpServer)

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
  worker.use(...list([smtp, { ...limited, id: testId(2), name: 'Backup SMTP' }]))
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

  await connect(screen, 'SMTP', async (dialog) => {
    await smtpServer(dialog)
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

  await screen.getByRole('button', { name: 'More actions' }).click()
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

  await screen.getByRole('button', { name: 'More actions' }).click()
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

test('saves an SMTP server again as read back, its password kept when left blank', async () => {
  const bodies: unknown[] = []
  const withLogin: SiteIntegrationResource = {
    ...smtp,
    config: {
      kind: 'smtp',
      host: 'smtp.test',
      port: 587,
      username: 'mailer',
      password: '',
      from: 'a@acme.com',
      fromName: 'Acme',
    },
  }
  worker.use(...list([withLogin]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  await expect.element(dialog.getByLabelText(/^SMTP host/)).toHaveValue('smtp.test')
  await dialog.getByRole('button', { name: 'Save credentials' }).click()

  await expect.poll(() => bodies).toEqual([withLogin])
})

test('an SES account is saved again with its access key ID left blank, which keeps it', async () => {
  const bodies: unknown[] = []
  const ses: SiteIntegrationResource = {
    ...smtp,
    provider: 'ses',
    config: { ...amazonConfig, configurationSet: 'marketing' },
  }
  worker.use(...list([ses]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  const keyId = dialog.getByLabelText(/^Access key ID/)
  await expect.element(keyId).toHaveValue('')
  await expect.element(keyId).not.toBeRequired()
  await expect.element(keyId).toHaveAccessibleDescription(/ends in WXYZ/)
  await dialog.getByRole('button', { name: 'Save credentials' }).click()

  await expect.poll(() => bodies).toEqual([ses])
  await expect.element(dialog).not.toBeInTheDocument()
})

// The kind of an SES service is fixed at creation (ADR 0234): the credentials page of an
// SES-compatible service shows its endpoint, required, and an Amazon SES one shows none.
test('the credentials of an SES-compatible service show its endpoint, required', async () => {
  const bodies: unknown[] = []
  const compatible: SiteIntegrationResource = {
    ...smtp,
    provider: 'ses',
    config: compatibleConfig,
  }
  worker.use(...list([compatible]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  const endpoint = dialog.getByLabelText(/^Custom endpoint/)
  await expect.element(endpoint).toHaveValue('https://email.example.com')
  await endpoint.clear()
  await dialog.getByRole('button', { name: 'Save credentials' }).click()
  await expect.element(endpoint).toBeInvalid()
  expect(bodies).toEqual([])

  await endpoint.fill('https://other.example.com')
  await dialog.getByRole('button', { name: 'Save credentials' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([
      { ...compatible, config: { ...compatibleConfig, endpoint: 'https://other.example.com' } },
    ])
})

test('the credentials of an Amazon SES account show no endpoint', async () => {
  const ses: SiteIntegrationResource = { ...smtp, provider: 'ses', config: amazonConfig }
  worker.use(...list([ses]))
  const screen = await render()

  const dialog = await openCredentials(screen)
  await expect.element(dialog.getByLabelText(/^AWS region/)).toBeVisible()
  await expect.element(dialog.getByLabelText(/^Custom endpoint/)).not.toBeInTheDocument()
})

test('the Test inbox has no credentials to save', async () => {
  const inbox: SiteIntegrationResource = { ...smtp, provider: 'inbox', config: { kind: 'inbox' } }
  worker.use(...list([inbox]))
  const screen = await render()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Provider limit' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Edit credentials' }))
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

  await screen.getByRole('button', { name: 'More actions' }).click()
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
  const moreActionsButton = screen.getByRole('button', { name: 'More actions' }).elements()
  expect(moreActionsButton).toEqual([])
})

test("a provider's history opens the Audit log filtered to it", async () => {
  worker.use(...list([smtp]), handleSiteAuditList({ body: { nextCursor: null, items: [] } }))
  const screen = await render()

  await screen.getByRole('button', { name: 'More actions' }).click()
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

  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'View history' })).toBeInTheDocument()
  const deleteMenuitem = screen.getByRole('menuitem', { name: 'Delete' }).elements()
  expect(deleteMenuitem).toEqual([])
})

// An SMTP provider that reads its callbacks with the generic adapter, its secret rotating.
const withGeneric: SiteIntegrationResource = {
  ...smtp,
  inbound: {
    adapter: 'generic',
    secret: '',
    reports: [],
    receivesReplies: false,
    secretsSet: ['secret'],
    secretsRetiring: ['secret'],
  },
}

// Opens the inbound settings of the only provider listed.
async function openInbound(screen: Screen) {
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Inbound' }).click()
}

test.each([
  { receivedAt: null, text: 'No delivery notice has arrived yet' },
  { receivedAt: '2026-01-03T12:34:00Z', text: /Last delivery notice received.*2026/ },
])(
  'shows the delivery notice receipt in Inbound settings when $receivedAt',
  async ({ receivedAt, text }) => {
    worker.use(...list([{ ...withGeneric, lastDeliveryNoticeAt: receivedAt }]))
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

const updates = (bodies: unknown[], answer = withGeneric) =>
  handleSiteIntegrationsUpdate(recording(bodies, answer))

test('shows the hook URL and chooses the generic adapter, its secret and what it reports', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), updates(bodies))
  const screen = await render()

  await openInbound(screen)
  await expect.element(screen.getByText('https://app.test/hooks/omik_one')).toBeInTheDocument()
  await chooseAdapter(screen, 'Generic (signed Delivery notices)')
  await screen.getByLabelText(/^Signing secret/).fill('whsec_abc')
  // Neither kind is declared by default; one is picked from the list like any other choice.
  await screen.getByText('Also sends').click()
  await screen.getByRole('option', { name: 'Complaints' }).click()
  await screen.getByText('Hook URL').click() // closes the list
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...smtp,
        inbound: {
          adapter: 'generic',
          secret: 'whsec_abc',
          reports: ['complaint'],
          receivesReplies: false,
        },
      },
    ])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('saves the SMS reply capability independently of delivery reporting', async () => {
  const translator: SiteIntegrationResource = {
    ...smtp,
    name: 'Translator',
    channel: 'sms',
    provider: 'smsHttp',
    config: {
      kind: 'smsHttp',
      endpoint: 'https://sms.example.com/send',
      accountId: 'account',
      from: 'Sphericon',
      secret: '',
    },
    inboundAdapters: ['generic'],
    inbound: {
      adapter: 'generic',
      secret: '',
      reports: ['delivery'],
      receivesReplies: false,
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  }
  const bodies: unknown[] = []
  worker.use(...list([translator]), updates(bodies, translator))
  const screen = await render()

  await openInbound(screen)
  const dialog = screen.getByRole('dialog')
  const replies = dialog.getByRole('switch', { name: /^Receives SMS replies/ })
  await expect.element(replies).not.toBeChecked()
  await expectAccessible()
  await replies.click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...translator,
        inbound: { ...translator.inbound, receivesReplies: true },
      },
    ])
})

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
    errors: { 'inbound.secret': ['is not a whsec_ secret'] },
  })

  await chooseAdapter(screen, 'Generic (signed Delivery notices)')
  await screen.getByLabelText(/^Signing secret/).fill('nope')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByLabelText(/^Signing secret/))
    .toHaveAccessibleDescription(/is not a whsec_ secret/)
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
      adapter: 'generic',
      secret: '',
      reports: [],
      receivesReplies: false,
      secretsSet: ['secret'],
      secretsRetiring: [],
    },
  }
  const bodies: unknown[] = []
  worker.use(...list([stored]), updates(bodies))
  const screen = await render()
  await openInbound(screen)

  const secret = screen.getByLabelText(/^Signing secret/)
  await expect.element(secret).toHaveValue('')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toEqual([stored])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()

  await openInbound(screen)
  await screen.getByLabelText(/^Signing secret/).fill('whsec_new')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([stored, { ...stored, inbound: { ...stored.inbound, secret: 'whsec_new' } }])
})

test('retires the old secrets of a rotating adapter', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...list([withGeneric]),
    handleSiteIntegrationsUpdate(
      recording(bodies, {
        ...withGeneric,
        inbound: {
          adapter: 'generic',
          secret: '',
          reports: [],
          receivesReplies: false,
          secretsSet: ['secret'],
          secretsRetiring: [],
        },
      }),
    ),
  )
  const screen = await render()

  await screen.getByRole('button', { name: 'More actions' }).click()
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

  await screen.getByRole('button', { name: 'More actions' }).click()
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
  worker.use(...list([withGeneric]))
  const screen = await render()
  await openInbound(screen)
  const dialog = screen.getByRole('dialog', { name: /^Inbound/ })

  await expectAccessible()
  await expect.element(dialog.getByRole('button', { name: 'Retire old secrets' })).toBeEnabled()
  await dialog.getByLabelText(/^Signing secret/).fill('whsec_new')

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
  const bodies: unknown[] = []
  let saved: SiteIntegrationResource[] = [smtp]
  worker.use(
    handleSiteIntegrationsList(() => HttpResponse.json(saved)),
    handleSiteIntegrationsCreate(async ({ request }) => {
      bodies.push(await request.json())
      saved = [smtp, telegramBot]
      return HttpResponse.json(telegramBot, { status: 201 })
    }),
  )
  const screen = await render()

  await connect(screen, 'Telegram bot', async (dialog) => {
    await expect
      .element(dialog.getByText("Connecting replaces the bot's webhook"))
      .toBeInTheDocument()
    await dialog.getByLabelText(/^Bot token/).fill(' 7000000001:AAtoken ')
  })

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: '',
        isDefault: false,
        maxPerSecond: null,
        maxPerDay: null,
        config: { kind: 'telegram', token: ' 7000000001:AAtoken ' },
      },
    ])
  await expect.element(screen.getByText('@acme_news_bot')).toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Telegram' })).toBeInTheDocument()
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
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Edit credentials' }).click()
  return screen.getByRole('dialog')
}

test("saves a Telegram bot's stored token again when the token is left blank", async () => {
  const bodies: unknown[] = []
  worker.use(...list([telegramBot]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  const token = dialog.getByLabelText(/^Bot token/)
  await expect.element(token).toHaveValue('')
  await expect.element(token).not.toBeRequired()
  await expect.element(token).toHaveAccessibleDescription(/Leave blank to keep the stored one/)
  await dialog.getByRole('button', { name: 'Save credentials' }).click()

  await expect.poll(() => bodies).toEqual([telegramBot])
  await expect.element(dialog).not.toBeInTheDocument()
})

test("a provider's refusal of the credentials shows on its field, and the form stays open", async () => {
  worker.use(
    ...list([telegramBot]),
    handleSiteIntegrationsSaveCredentials(() =>
      problem(400, {
        title: 'Unprocessable Entity',
        detail: 'Telegram refused the bot token.',
        errors: { 'config.token': ['Telegram refused the bot token.'] },
      }),
    ),
  )
  const screen = await render()

  const dialog = await openCredentials(screen)
  await dialog.getByRole('button', { name: 'Save credentials' }).click()

  const token = dialog.getByLabelText(/^Bot token/)
  await expect.element(token).toBeInvalid()
  await expect.element(token).toHaveAccessibleDescription(/Telegram refused the bot token/)
  await expect.element(dialog).toBeInTheDocument()
})

test("saves a Telegram bot's new token", async () => {
  const bodies: unknown[] = []
  worker.use(...list([telegramBot]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  await dialog.getByLabelText(/^Bot token/).fill('7000000001:AAnew')
  await dialog.getByRole('button', { name: 'Save credentials' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...telegramBot, config: { ...telegramConfig, token: '7000000001:AAnew' } }])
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

const { apiKeySid: _apiKeySid, kind: _kind, ...tokenFields } = twilioConfig
const tokenConfig: SiteTwilioAuthTokenConfig = { ...tokenFields, kind: 'twilioAuthToken' }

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

test('connects a Twilio account with an API key, its Auth Token kept apart, and shows its sender', async () => {
  const bodies: unknown[] = []
  let saved: SiteIntegrationResource[] = [smtp]
  worker.use(
    handleSiteIntegrationsList(() => HttpResponse.json(saved)),
    handleSiteIntegrationsCreate(async ({ request }) => {
      bodies.push(await request.json())
      saved = [smtp, twilioAccount]
      return HttpResponse.json(twilioAccount, { status: 201 })
    }),
  )
  const screen = await render()

  await expect.element(screen.getByText(/10DLC/)).not.toBeInTheDocument()
  await connect(screen, 'Twilio', async (dialog) => {
    await expect.element(dialog.getByText(/10DLC/)).toBeVisible()
    await dialog.getByLabelText(/^Account SID/).fill(' AC-test-account ')
    await dialog.getByLabelText(/^API key SID/).fill('SK-test-key')
    await dialog.getByLabelText(/^API key secret/).fill('keysecret')
    await dialog.getByLabelText(/^Auth Token/).fill('authtoken')
    await dialog.getByLabelText(/^Send from/).fill('+15017250604')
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
          kind: 'twilioApiKey',
          accountSid: ' AC-test-account ',
          apiKeySid: 'SK-test-key',
          secret: 'keysecret',
          from: '+15017250604',
        },
        inbound: { adapter: 'twilio', authToken: 'authtoken' },
      },
    ])
  await expect.element(screen.getByRole('heading', { name: 'SMS' })).toBeInTheDocument()
  await expect.element(screen.getByRole('cell', { name: '+15017250604' })).toBeInTheDocument()
})

// The server signs the callbacks of an account that sends with its Auth Token with that token.
test('a Twilio account sending with its Auth Token asks for the one token', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), create(bodies))
  const screen = await render()

  await connect(screen, 'Twilio', async (dialog) => {
    await dialog.getByText('The Auth Token').click()
    await expect.element(dialog.getByLabelText(/^API key SID/)).not.toBeInTheDocument()
    await dialog.getByLabelText(/^Account SID/).fill('AC-test-account')
    await dialog.getByLabelText(/^Auth Token/).fill('authtoken')
    await dialog.getByLabelText(/^Send from/).fill('Acme Shop')
  })

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        config: {
          kind: 'twilioAuthToken',
          accountSid: 'AC-test-account',
          secret: 'authtoken',
          from: 'Acme Shop',
        },
        inbound: { adapter: 'twilio', authToken: '' },
      },
    ])
  await expect.element(screen.getByLabelText(/^Auth Token/)).not.toBeInTheDocument()
})

// An API key's secret is not the Auth Token: switching the credential clears the typed secret.
test('switching the Twilio credential does not carry the typed secret to the other kind', async () => {
  worker.use(...list([smtp]))
  const screen = await render()
  await connect(screen, 'Twilio', async (dialog) => {
    await dialog.getByLabelText(/^API key secret/).fill('keysecret')

    await dialog.getByText('The Auth Token').click()

    await expect.element(dialog.getByLabelText(/^Auth Token/)).toHaveValue('')
  })
})

test('saves a Twilio account again with its stored secret and Auth Token left blank', async () => {
  const bodies: unknown[] = []
  worker.use(...list([twilioAccount]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  await expect.element(dialog.getByLabelText(/^Account SID/)).toHaveValue('AC-test-account')
  await expect.element(dialog.getByLabelText(/^API key SID/)).toHaveValue('SK-test-key')
  await expect.element(dialog.getByLabelText(/^API key secret/)).not.toBeRequired()
  // The Auth Token that signs its callbacks rotates in the inbound settings, not here.
  await expect.element(dialog.getByLabelText(/^Auth Token/)).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Save credentials' }).click()

  await expect.poll(() => bodies).toEqual([twilioAccount])
})

test('a Twilio account saved again needs its Account SID', async () => {
  const bodies: unknown[] = []
  worker.use(...list([twilioAccount]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  const accountSid = dialog.getByLabelText(/^Account SID/)
  await accountSid.clear()
  await dialog.getByRole('button', { name: 'Save credentials' }).click()

  await expect.element(accountSid).toBeInvalid()
  await expect.element(accountSid).toHaveAccessibleDescription(/This field is required/)
  expect(bodies).toEqual([])
})

test("a Twilio account's credentials are switched by the kind and saved as that kind", async () => {
  const bodies: unknown[] = []
  worker.use(...list([twilioAccount]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  await dialog.getByText('The Auth Token').click()
  await expect.element(dialog.getByLabelText(/^API key SID/)).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Save credentials' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...twilioAccount,
        config: {
          kind: 'twilioAuthToken',
          accountSid: 'AC-test-account',
          secret: '',
          from: '+15017250604',
        },
      },
    ])
})

test('switching a Twilio account back to an API key asks for its SID again', async () => {
  const bodies: unknown[] = []
  const tokenOnly: SiteIntegrationResource = { ...twilioAccount, config: tokenConfig }
  worker.use(...list([tokenOnly]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  await dialog.getByText('An API key').click()
  await expect.element(dialog.getByLabelText(/^API key SID/)).toHaveValue('')
  await dialog.getByRole('button', { name: 'Save credentials' }).click()

  await expect.element(dialog.getByLabelText(/^API key SID/)).toBeInvalid()
  expect(bodies).toEqual([])
})

test("the server's refusal of a Twilio account's signing Auth Token beside an API key is shown under its field", async () => {
  worker.use(
    ...list([smtp]),
    handleSiteIntegrationsCreate(() =>
      problem(400, {
        errors: { 'inbound.authToken': ['the Auth Token does not match the account'] },
      }),
    ),
  )
  const screen = await render()

  const dialog = await connect(screen, 'Twilio', async (form) => {
    await form.getByLabelText(/^Account SID/).fill('AC-test-account')
    await form.getByLabelText(/^API key SID/).fill('SK-test-key')
    await form.getByLabelText(/^API key secret/).fill('keysecret')
    await form.getByLabelText(/^Auth Token/).fill('wrong')
    await form.getByLabelText(/^Send from/).fill('+15017250604')
  })

  await expect.element(dialog.getByText('the Auth Token does not match the account')).toBeVisible()
})

// The server rotates the Auth Token the callbacks are signed with to the new one.
test('a Twilio account that sends with its Auth Token saves a new one', async () => {
  const bodies: unknown[] = []
  const tokenOnly: SiteIntegrationResource = {
    ...twilioAccount,
    config: tokenConfig,
  }
  worker.use(...list([tokenOnly]), saveCredentials(bodies))
  const screen = await render()

  const dialog = await openCredentials(screen)
  await expect.element(dialog.getByLabelText(/^API key SID/)).not.toBeInTheDocument()
  await dialog.getByLabelText(/^Auth Token/).fill('newtoken')
  await dialog.getByRole('button', { name: 'Save credentials' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...tokenOnly,
        config: { ...tokenConfig, secret: 'newtoken' },
      },
    ])
})

test('a Twilio sender whose callbacks sphericon could not set shows the address to copy', async () => {
  const alphanumeric: SiteIntegrationResource = {
    ...twilioAccount,
    id: testId(9),
    name: 'Alphanumeric',
    isDefault: false,
    hookUrl: 'https://app.test/hooks/omik_alpha',
    config: {
      ...tokenConfig,
      from: 'Acme',
      fromKind: 'alphanumeric',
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

test('connects and edits SMS over HTTP with a write-only key', async () => {
  const created: unknown[] = []
  const updated: unknown[] = []
  const config = {
    kind: 'smsHttp',
    endpoint: 'https://sms.example.com/send',
    accountId: 'example-account',
    secret: '',
    from: 'Example',
  } as const
  const integration: SiteIntegrationResource = {
    ...smtp,
    name: 'SMS over HTTP',
    provider: 'smsHttp',
    channel: 'sms',
    config,
  }
  let saved: SiteIntegrationResource[] = []
  worker.use(
    handleSiteIntegrationsList(() => HttpResponse.json(saved)),
    handleSiteIntegrationsGet({ body: integration }),
    handleSiteIntegrationsCreate(async ({ request }) => {
      created.push(await request.json())
      saved = [integration]
      return HttpResponse.json(integration, { status: 201 })
    }),
    handleSiteIntegrationsSaveCredentials(recording(updated, integration)),
  )
  const screen = await render()
  await connect(screen, 'SMS over HTTP', async (dialog) => {
    await dialog.getByLabelText(/^Custom endpoint/).fill(config.endpoint)
    await dialog.getByLabelText(/^Account ID/).fill(config.accountId)
    await dialog.getByLabelText(/^Secret key/).fill('private-key')
    await dialog.getByLabelText(/^Send from/).fill(config.from)
    await expectAccessible()
  })

  await expect
    .poll(() => created)
    .toEqual([
      {
        name: '',
        isDefault: false,
        maxPerSecond: null,
        maxPerDay: null,
        config: { ...config, secret: 'private-key' },
      },
    ])
  await expect.element(screen.getByRole('cell', { name: 'Example' })).toBeInTheDocument()
  const credentials = await openCredentials(screen)
  await expect.element(credentials.getByLabelText(/^Secret key/)).toHaveValue('')
  await expectAccessible()
  await credentials.getByLabelText(/^Send from/).fill('New sender')
  await credentials.getByRole('button', { name: 'Save credentials' }).click()
  await expect
    .poll(() => updated)
    .toEqual([{ ...integration, config: { ...config, from: 'New sender' } }])
})
