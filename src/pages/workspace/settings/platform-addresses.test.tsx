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
  getSiteConnectionsGetMockHandler,
  getSiteConnectionsGetReceptionMockHandler,
  getSiteConnectionsListBusinessEventDeliveriesMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteDataSourcesListMockHandler } from '../../../generated/site-orval/site-data-sources/site-data-sources.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { attentionItem, page, siteProvider, testId, TIMESTAMPS } from '../../../test/payloads.ts'
import { appShell, renderApp } from '../../../test/renderWithRouter.tsx'
import { connection } from '../../../test/sendingProviders.ts'
import { worker } from '../../../test/worker.ts'

// The addresses of an input and of a Connection over their platform's page, in the whole app: what
// focuses the page on a change of address is the app's.

const PLATFORM = '/workspaces/101/settings/data-sources/platforms/fixture-commerce'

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

// A second platform, whose records the first one's addresses must not open.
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
  enabled: true,
  archivedAt: null,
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
    getSiteEventSourcesListMockHandler([
      input,
      { ...input, platform: other.providerId, inputId: testId(71), inputName: 'Desk input' },
    ]),
    getSiteConnectionsListMockHandler([store, elsewhere]),
    getSiteConnectionsGetMockHandler(store),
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

test.each([
  { record: 'an input', name: 'Default', path: `${PLATFORM}/inputs/${input.inputId}` },
  { record: 'a Connection', name: 'Back office', path: `${PLATFORM}/connections/${store.id}` },
])(
  'the row of $record opens its address, and closing gives the focus back to the row',
  async ({ name, path }) => {
    const { screen, router } = await renderApp(PLATFORM)
    const row = screen.getByRole('link', { name, exact: true })
    await expect.element(row).toHaveAttribute('href', path)
    row.element().focus()
    await userEvent.keyboard('{Enter}')
    const dialog = screen.getByRole('dialog', { name })
    await expect.element(dialog).toBeVisible()
    await expect.poll(() => dialog.element().contains(document.activeElement)).toBe(true)
    expect(router.state.location.pathname).toBe(path)

    await userEvent.keyboard('{Escape}')

    await expect.element(dialog).not.toBeInTheDocument()
    expect(router.state.location.pathname).toBe(PLATFORM)
    await expect.element(row).toHaveFocus()
  },
)

test.each([
  { record: 'an input', name: 'Default', path: `${PLATFORM}/inputs/${input.inputId}` },
  { record: 'a Connection', name: 'Back office', path: `${PLATFORM}/connections/${store.id}` },
])('the address of $record opens its dialog on a fresh load', async ({ name, path }) => {
  const { screen, router } = await renderApp(path)
  const dialog = screen.getByRole('dialog', { name })
  await expect.element(dialog).toBeVisible()
  await expectAccessible()

  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(dialog).not.toBeInTheDocument()
  expect(router.state.location.href).toBe(PLATFORM)
  await expect.element(screen.getByRole('link', { name, exact: true })).toHaveFocus()
})

test.each([
  { link: 'Open the connection', name: 'Back office', path: `${PLATFORM}/connections/${store.id}` },
  { link: 'Open event sources', name: 'Default', path: `${PLATFORM}/inputs/${input.inputId}` },
])('Needs attention opens the dialog of $name', async ({ link, name, path }) => {
  const { screen, router } = await renderApp('/workspaces/101/attention')
  await openItem(screen.getByRole('button', { name: new RegExp(name) }))
  await screen.getByRole('link', { name: link }).click()

  await expect.element(screen.getByRole('dialog', { name })).toBeVisible()
  expect(router.state.location.pathname).toBe(path)
})

test.each([
  { address: `inputs/${testId(99)}`, notice: 'This Event source is unavailable.' },
  { address: `inputs/${testId(71)}`, notice: 'This Event source is unavailable.' },
  { address: 'inputs/abc', notice: 'This Event source is unavailable.' },
  { address: `connections/${testId(99)}`, notice: 'This connection is unavailable' },
  { address: `connections/${elsewhere.id}`, notice: 'This connection is unavailable' },
  { address: 'connections/abc', notice: 'This connection is unavailable' },
])('$address is not found on this platform', async ({ address, notice }) => {
  const { screen } = await renderApp(`${PLATFORM}/${address}`)

  const dialog = screen.getByRole('dialog', { name: 'Connection settings' })
  await expect.element(dialog.getByText(notice)).toBeVisible()
  await expect.element(screen.getByRole('dialog', { name: 'Desk input' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('dialog', { name: 'Help desk' })).not.toBeInTheDocument()
})
