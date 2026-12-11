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
  handleSitePresetsList,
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

// The built-in Presets as the server lists them (internal/domain/sending/preset/builtin), and a custom one with
// params that are not strings.
const generic = {
  name: 'generic',
  description: 'A body already in the Delivery notice shape, signed with Standard Webhooks.',
  paramsSchema: {
    type: 'object',
    required: ['secret'],
    additionalProperties: false,
    properties: {
      secret: {
        type: 'string',
        title: 'Signing secret',
        description: 'The whsec_ secret the sender signs with.',
        writeOnly: true,
      },
      reports: {
        type: 'array',
        uniqueItems: true,
        title: 'Also sends',
        description: 'The kinds of notice, besides bounces, that this source sends.',
        items: { type: 'string', enum: ['complaint', 'delivery'] },
      },
    },
  },
}
const ses = {
  name: 'ses',
  description: 'Amazon SES events through SNS.',
  paramsSchema: {
    type: 'object',
    required: ['topic_arn'],
    additionalProperties: false,
    properties: {
      topic_arn: {
        type: 'string',
        title: 'SNS topic ARN',
        description: 'The one SNS topic your SES events are published to.',
        pattern: '^arn:aws[a-z-]*:sns:[a-z0-9-]+:[0-9]+:[A-Za-z0-9_-]+$',
      },
    },
  },
}
const postmark = {
  name: 'postmark',
  description: 'Postmark webhooks behind basic auth.',
  paramsSchema: {
    type: 'object',
    required: ['user', 'secret'],
    additionalProperties: false,
    properties: {
      user: { type: 'string', title: 'Basic auth user name' },
      secret: { type: 'string', title: 'Basic auth password', writeOnly: true },
    },
  },
}
const mailgun = {
  name: 'mailgun',
  description: 'Mailgun webhooks.',
  paramsSchema: {
    type: 'object',
    required: ['signing_key'],
    additionalProperties: false,
    properties: {
      signing_key: { type: 'string', title: 'HTTP webhook signing key', writeOnly: true },
    },
  },
}
const custom = {
  name: 'acme-relay',
  description: 'A custom Preset.',
  paramsSchema: {
    type: 'object',
    required: ['retries'],
    properties: {
      retries: { type: 'integer', title: 'Retries', minimum: 0 },
      strict: { type: 'boolean', title: 'Strict mode' },
      relay: { type: 'string', title: 'Relay address', format: 'ipv4' },
    },
  },
}
const PRESETS = [generic, ses, postmark, mailgun, custom]

const withPreset: SiteIntegrationResource = {
  ...smtp,
  preset: 'generic',
  params: {},
  secretsSet: ['secret'],
  secretsRetiring: ['secret'],
}

// Opens the inbound settings of the only provider listed.
async function openInbound(screen: Screen) {
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Inbound' }).click()
}

async function choosePreset(screen: Screen, name: string) {
  await screen.getByRole('combobox', { name: 'Preset' }).click()
  await screen.getByRole('option', { name }).click()
}

const updates = (bodies: unknown[], answer = withPreset) =>
  handleSiteIntegrationsUpdate(recording(bodies, answer))

test('shows the hook URL and chooses a Preset, its params as fields', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), handleSitePresetsList({ body: PRESETS }), updates(bodies))
  const screen = await render()

  await openInbound(screen)
  await expect.element(screen.getByText('https://app.test/hooks/omik_one')).toBeInTheDocument()
  await choosePreset(screen, 'generic')
  await screen.getByLabelText(/^Signing secret/).fill('whsec_abc')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...smtp, preset: 'generic', params: { secret: 'whsec_abc' } }])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('the generic Preset shows what its source may declare, and sends it with the params', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), handleSitePresetsList({ body: PRESETS }), updates(bodies))
  const screen = await render()

  await openInbound(screen)
  await choosePreset(screen, 'generic')
  // Neither is declared by default; a kind is picked from the list like any other choice.
  await screen.getByLabelText(/^Signing secret/).fill('whsec_abc')
  await screen.getByRole('combobox', { name: /Also sends/ }).click()
  await screen.getByRole('option', { name: 'complaint' }).click()
  await screen.getByText('Hook URL').click() // closes the list
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      { ...smtp, preset: 'generic', params: { secret: 'whsec_abc', reports: ['complaint'] } },
    ])
})

test('a value off its format is shown on its field and nothing is sent', async () => {
  const bodies: unknown[] = []
  worker.use(...list([smtp]), handleSitePresetsList({ body: PRESETS }), updates(bodies))
  const screen = await render()
  await openInbound(screen)

  await choosePreset(screen, 'acme-relay')
  await screen.getByLabelText(/^Retries/).fill('1')
  await screen.getByLabelText(/^Relay address/).fill('not an address')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByLabelText(/^Relay address/))
    .toHaveAccessibleDescription(/must match format "ipv4"/)
  expect(bodies).toEqual([])
})

test("the server's refusal of a param lands on its field", async () => {
  worker.use(
    ...list([smtp]),
    handleSitePresetsList({ body: PRESETS }),
    handleSiteIntegrationsUpdate(() =>
      problem(400, { errors: { 'params.user': ['the user name is taken'] } }),
    ),
  )
  const screen = await render()
  await openInbound(screen)

  await choosePreset(screen, 'postmark')
  await screen.getByLabelText(/^Basic auth user name/).fill('hooks')
  await screen.getByLabelText(/^Basic auth password/).fill('pw')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByLabelText(/^Basic auth user name/))
    .toHaveAccessibleDescription(/the user name is taken/)
})

test("the server's refusal of the params as a whole shows in their form", async () => {
  worker.use(
    ...list([smtp]),
    handleSitePresetsList({ body: PRESETS }),
    handleSiteIntegrationsUpdate(() =>
      problem(400, { errors: { params: ['the params do not match the Preset'] } }),
    ),
  )
  const screen = await render()
  await openInbound(screen)

  await choosePreset(screen, 'generic')
  await screen.getByLabelText(/^Signing secret/).fill('whsec_abc')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByRole('dialog').getByText('the params do not match the Preset'))
    .toBeVisible()
})

// A refusal of the Preset and of a param shows each under its field, and no toast repeats them.
test('a refusal of the Preset and of a param shows each on its field and no toast', async () => {
  worker.use(
    ...list([smtp]),
    handleSitePresetsList({ body: PRESETS }),
    handleSiteIntegrationsUpdate(() =>
      problem(400, {
        errors: {
          preset: ['the Preset is not offered here'],
          'params.user': ['the user name is taken'],
        },
      }),
    ),
  )
  const screen = await render()
  await openInbound(screen)
  await choosePreset(screen, 'postmark')
  await screen.getByLabelText(/^Basic auth user name/).fill('hooks')
  await screen.getByLabelText(/^Basic auth password/).fill('pw')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Preset' }))
    .toHaveAccessibleDescription(/the Preset is not offered here/)
  await expect
    .element(screen.getByLabelText(/^Basic auth user name/))
    .toHaveAccessibleDescription(/the user name is taken/)
  await expect
    .element(screen.getByText('Failed to save the inbound settings'))
    .not.toBeInTheDocument()
})

test('a refusal of the params goes once they change, or the Preset does', async () => {
  worker.use(
    ...list([smtp]),
    handleSitePresetsList({ body: PRESETS }),
    handleSiteIntegrationsUpdate(() =>
      problem(400, {
        errors: {
          params: ['the params do not match the Preset'],
          'params.user': ['the user name is taken'],
        },
      }),
    ),
  )
  const screen = await render()
  await openInbound(screen)
  await choosePreset(screen, 'postmark')
  await screen.getByLabelText(/^Basic auth user name/).fill('hooks')
  await screen.getByLabelText(/^Basic auth password/).fill('pw')
  await screen.getByRole('button', { name: 'Save' }).click()
  const whole = screen.getByRole('dialog').getByText('the params do not match the Preset')
  await expect.element(whole).toBeVisible()

  await screen.getByLabelText(/^Basic auth user name/).fill('relay')

  await expect.element(whole).not.toBeInTheDocument()
  await expect
    .element(screen.getByLabelText(/^Basic auth user name/))
    .not.toHaveAccessibleDescription(/the user name is taken/)

  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.element(whole).toBeVisible()
  await choosePreset(screen, 'generic')

  await expect.element(whole).not.toBeInTheDocument()
})

test('a saved secret shows blank, a blank keeps it and a new value starts a rotation', async () => {
  const stored = { ...withPreset, secretsRetiring: [] }
  const bodies: unknown[] = []
  worker.use(...list([stored]), handleSitePresetsList({ body: PRESETS }), updates(bodies))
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
  await expect.poll(() => bodies).toEqual([stored, { ...stored, params: { secret: 'whsec_new' } }])
})

test('retires the old secrets of a rotating Preset', async () => {
  const bodies: unknown[] = []
  worker.use(
    ...list([withPreset]),
    handleSitePresetsList({ body: [generic] }),
    handleSiteIntegrationsUpdate(recording(bodies, { ...withPreset, secretsRetiring: [] })),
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
    handleSitePresetsList({ body: [generic] }),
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
  worker.use(...list([withPreset]), handleSitePresetsList({ body: PRESETS }))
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
  preset: 'telegram',
  params: {},
  secretsSet: ['secret'],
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

test("a Telegram bot's inbound settings offer no Preset", async () => {
  worker.use(...list([telegramBot]))
  const screen = await render()

  await openInbound(screen)

  await expect.element(screen.getByText('https://app.test/hooks/omik_one')).toBeInTheDocument()
  await expect.element(screen.getByRole('combobox', { name: 'Preset' })).not.toBeInTheDocument()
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
  preset: 'twilio',
  params: {},
  secretsSet: ['auth_token'],
  hookUrl: 'https://app.test/hooks/omik_sms',
}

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
        params: { auth_token: 'authtoken' },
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
        params: { auth_token: '' },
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

test("a Twilio account's blank signing Auth Token beside an API key is shown under its field", async () => {
  worker.use(
    ...list([smtp]),
    handleSiteIntegrationsCreate(() =>
      problem(400, {
        errors: { 'params.auth_token': ['an Auth Token is required beside an API key'] },
      }),
    ),
  )
  const screen = await render()

  const dialog = await connect(screen, 'Twilio', async (form) => {
    await form.getByLabelText(/^Account SID/).fill('AC-test-account')
    await form.getByLabelText(/^API key SID/).fill('SK-test-key')
    await form.getByLabelText(/^API key secret/).fill('keysecret')
    await form.getByLabelText(/^Send from/).fill('+15017250604')
  })

  await expect
    .element(dialog.getByText('an Auth Token is required beside an API key'))
    .toBeVisible()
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

test("a Twilio account's inbound settings rotate its Auth Token with no Preset to choose", async () => {
  worker.use(
    ...list([twilioAccount]),
    handleSitePresetsList({
      body: [
        {
          name: 'twilio',
          description: "Twilio's callbacks",
          paramsSchema: {
            type: 'object',
            required: ['auth_token'],
            properties: { auth_token: { type: 'string', title: 'Auth Token', writeOnly: true } },
          },
        },
      ],
    }),
  )
  const screen = await render()

  await openInbound(screen)

  await expect.element(screen.getByText('https://app.test/hooks/omik_sms')).toBeInTheDocument()
  await expect.element(screen.getByRole('combobox', { name: 'Preset' })).not.toBeInTheDocument()
  await expect.element(screen.getByLabelText(/^Auth Token/)).toBeInTheDocument()
})
