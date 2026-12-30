import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'
import type { Locator } from 'vitest/browser'

import type {
  SiteEventSourceResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'
import { getSiteAttentionGetMockHandler } from '../../../generated/site-orval/site-attention/site-attention.msw.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsGetReceptionMockHandler,
  getSiteConnectionsListBusinessEventDeliveriesMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteConnectionsGetUrl } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import { getSiteIntegrationsListMockHandler } from '../../../generated/site-orval/site-integrations/site-integrations.msw.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { attentionItem, page, siteProvider, testId, TIMESTAMPS } from '../../../test/payloads.ts'
import { appShell, renderApp } from '../../../test/renderWithRouter.tsx'
import { connection } from '../../../test/sendingProviders.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'

// The addresses under a service: an input is a dialog over its page and a Connection a page of its
// own. In the whole app: what focuses the page on a change of address is the app's.

const PLATFORM = '/workspaces/101/settings/integrations/fixture-commerce'

const provider: SiteProviderCatalogEntry = siteProvider({
  providerId: 'fixture-commerce',
  displayName: 'Fixture Commerce',
  setupKind: 'accountSchema',
  dataSource: {
    receiveEvents: { mode: 'direct', accountConsentForms: false, settingsSchema: '' },
    subscriptionTopics: [],
    importStreams: [],
  },
  eventSourceSetup: 'eventSource',
})

// A second platform, whose Connection the first one's address must not open.
const other: SiteProviderCatalogEntry = {
  ...provider,
  providerId: 'fixture-desk',
  displayName: 'Fixture Desk',
}

const input: SiteEventSourceResource = {
  id: testId(7),
  platform: provider.providerId,
  inputId: testId(70),
  inputName: 'Default',
  state: 'active',
  keyLastUsedAt: null,
  keyExpiresAt: null,
  keyPrefix: 'abcdefghij12',
  keyIssuedAt: TIMESTAMPS.createdAt,
  serverOnly: false,
  lastDeliveredAt: null,
  createdAt: TIMESTAMPS.createdAt,
}

const store = connection(8, provider.providerId, { name: 'Back office' })
const elsewhere = connection(9, other.providerId, { name: 'Help desk' })

// Opens an item of Needs attention: the first one of the list is open already.
async function openItem(item: Locator) {
  await expect.element(item).toBeVisible()
  if (item.element().getAttribute('aria-expanded') === 'false') {
    await item.click()
  }
}

beforeEach(() => {
  worker.use(
    ...appShell(),
    getSiteAttentionGetMockHandler({
      items: [
        attentionItem({ kind: 'eventSourceQuiet', severity: 'degraded' }, input.inputId),
        attentionItem(
          { kind: 'connectionSettingsUnusable', severity: 'blocked' },
          store.id,
          store.name,
        ),
      ].map((item) =>
        item.subject?.type === 'eventSource'
          ? { ...item, subject: { ...item.subject, platform: provider.providerId } }
          : item,
      ),
    }),
    getSiteConnectionsCatalogMockHandler([provider, other]),
    getSiteEventSourcesListMockHandler([input]),
    getSiteConnectionsListMockHandler([store, elsewhere]),
    getSiteIntegrationsListMockHandler([]),
    http.get<{ connectionId: string }>(
      getSiteConnectionsGetUrl(':workspaceId', ':connectionId'),
      ({ params }) => {
        const found = [store, elsewhere].find(({ id }) => id === params.connectionId)
        return found ? HttpResponse.json(found) : siteRefusal(404)
      },
    ),
    getSiteConnectionsGetReceptionMockHandler({
      address: null,
      configured: false,
      settings: {},
      consentQuestions: {},
    }),
    getSiteDataSourcesListMockHandler([]),
    // The route preloads the deliveries of the address it is at.
    getSiteConnectionsListBusinessEventDeliveriesMockHandler(page([])),
  )
})

const INPUT = `${PLATFORM}/inputs/${input.inputId}`
const CONNECTION = `${PLATFORM}/connections/${store.id}`

test('the row of an input opens its dialog, and closing gives the focus back to the row', async () => {
  const { screen, router } = await renderApp(PLATFORM)
  const row = screen.getByRole('link', { name: 'Default', exact: true })
  await expect.element(row).toHaveAttribute('href', INPUT)
  row.element().focus()
  await userEvent.keyboard('{Enter}')
  const dialog = screen.getByRole('dialog', { name: 'Default' })
  await expect.element(dialog).toBeVisible()
  await expect.poll(() => dialog.element().contains(document.activeElement)).toBe(true)
  await expect.poll(() => router.state.location.pathname).toBe(INPUT)

  await userEvent.keyboard('{Escape}')

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.poll(() => router.state.location.pathname).toBe(PLATFORM)
  await expect.element(row).toHaveFocus()
})

test('the address of an input opens its dialog on a fresh load', async () => {
  const { screen, router } = await renderApp(INPUT)
  const dialog = screen.getByRole('dialog', { name: 'Default' })
  await expect.element(dialog).toBeVisible()
  await expectAccessible()

  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  await expect.poll(() => router.state.location.href).toBe(PLATFORM)
  await expect.element(screen.getByRole('link', { name: 'Default', exact: true })).toHaveFocus()
})

test('the row of a Connection opens its page', async () => {
  const { screen, router } = await renderApp(PLATFORM)

  await screen.getByRole('link', { name: 'Back office', exact: true }).click()

  await expect.element(screen.getByRole('heading', { name: 'Back office' })).toBeVisible()
  await expect.poll(() => router.state.location.pathname).toBe(CONNECTION)
})

test('the address of a Connection opens its page on a fresh load', async () => {
  const { screen } = await renderApp(CONNECTION)

  await expect.element(screen.getByRole('heading', { name: 'Back office' })).toBeVisible()
  await expectAccessible()
})

test.each([
  { link: 'Open the connection', role: 'heading', name: 'Back office', path: CONNECTION },
  { link: 'Open event sources', role: 'dialog', name: 'Default', path: INPUT },
] as const)('Needs attention opens $name', async ({ link, role, name, path }) => {
  const { screen, router } = await renderApp('/workspaces/101/attention')
  await openItem(screen.getByRole('button', { name: new RegExp(name) }))
  await screen.getByRole('link', { name: link }).click()

  await expect.element(screen.getByRole(role, { name })).toBeVisible()
  await expect.poll(() => router.state.location.pathname).toBe(path)
})

// An input's own cases are its page's tests (platform-source.test.tsx).
test.each([testId(99), elsewhere.id, 'abc'])(
  'the Connection %s is not found under this service',
  async (connectionId) => {
    const { screen } = await renderApp(`${PLATFORM}/connections/${connectionId}`)

    await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
  },
)
