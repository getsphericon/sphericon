import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  SiteProviderCatalogEntry,
  SiteEventSourceResource,
  SiteCreateEventSourceInput,
  SiteUpdateEventSourceInput,
} from '../../../generated/site-orval/models.ts'
import { getSiteAttentionGetMockHandler } from '../../../generated/site-orval/site-attention/site-attention.msw.ts'
import {
  getSiteConnectionsCatalogMockHandler,
  getSiteConnectionsListMockHandler,
} from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import {
  getSiteEventSourcesAddInputUrl,
  getSiteEventSourcesRevokeKeysUrl,
  getSiteEventSourcesUpdateUrl,
  getSiteEventSourcesCreateKeyRotationUrl,
  getSiteEventSourcesRetireKeyUrl,
  getSiteEventSourcesDisableUrl,
  getSiteEventSourcesEnableUrl,
  getSiteEventSourcesArchiveUrl,
  getSiteEventSourcesUnarchiveUrl,
  getSiteEventSourcesCreateKeyUrl,
} from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId.tsx'
import { Route as inputRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId/inputs/$inputId.tsx'
import { Route as newInputRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId/inputs/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  FORWARDED_DATA_SOURCE,
  testId,
  TIMESTAMPS,
  workspace,
  siteProvider,
} from '../../../test/payloads.ts'
import type { Screen } from '../../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount, routePath } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { NewPlatformInputModal } from './NewPlatformInputModal.tsx'
import { PlatformInputModal, PlatformSourcePage } from './platform-source.tsx'

function sourceEntry(
  providerId: string,
  displayName: string,
  documentationUrl: string,
): SiteProviderCatalogEntry {
  return siteProvider({
    providerId,
    logoHash: '',
    displayName,
    documentationUrl,
    description: '',
    categories: [],
    dataSource: FORWARDED_DATA_SOURCE,
    takesConnections: false,
    accountSchema: '',
    maturity: 'stable',
    setup: 'eventSource',
    canAddEventSourceInput: true,
    eventSourceSetup: 'eventSource',
    eventSourceUrls: {
      delivery: `https://ingest.sphericon.test/sources/${providerId}`,
      testAuth: `https://ingest.sphericon.test/sources/${providerId}/test-auth`,
      testDelivery: `https://ingest.sphericon.test/sources/${providerId}/test`,
    },
  })
}

const segmentEntry = (changed: Partial<SiteProviderCatalogEntry> = {}) => ({
  ...sourceEntry('segment', 'Segment', 'https://getsphericon.com/docs/integrations/segment'),
  ...changed,
})

// Types the input's name into a confirmation and confirms it, checking the dialog on the way.
async function confirmTyped(screen: Screen, title: string, confirm: string) {
  const dialog = screen.getByRole('dialog', { name: title })
  await dialog.getByRole('textbox', { name: /Type Default/ }).fill('Default')
  await expectAccessible()
  await dialog.getByRole('button', { name: confirm }).click()
}

const SEGMENT = { workspaceId: '101', providerId: 'segment' }
const PLATFORM = routePath(Route, SEGMENT)
const NEW_INPUT = routePath(newInputRoute, SEGMENT)

// The platform's page with its dialogs of an input as its child routes.
const renderPlatform = async (platform: string, inputId?: string) =>
  renderWithRouter(<PlatformSourcePage />, {
    ...routeMount(Route, { workspaceId: '101', providerId: platform }),
    destinations: [
      { route: inputRoute, ui: <PlatformInputModal /> },
      { route: newInputRoute, ui: <NewPlatformInputModal /> },
    ],
    ...(inputId && {
      initialPath: routePath(inputRoute, { workspaceId: '101', providerId: platform, inputId }),
    }),
  })

beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['event_sources:manage'] })]),
    getSiteAttentionGetMockHandler({ items: [] }),
    getSiteConnectionsListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([
      segmentEntry(),
      sourceEntry(
        'rudderstack',
        'RudderStack',
        'https://getsphericon.com/docs/integrations/rudderstack',
      ),
    ]),
  )
})

const segment: SiteEventSourceResource = {
  id: testId(7),
  platform: 'segment',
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

const disconnected: SiteEventSourceResource = { ...segment, keyPrefix: null, keyIssuedAt: null }

test('names the first connection and sees its Key only once, after the creation dialog', async () => {
  let listed: SiteEventSourceResource[] = []
  const writes: unknown[] = []
  worker.use(
    getSiteEventSourcesListMockHandler(() => listed),
    http.post<{ workspaceId: string; platform: string }, SiteCreateEventSourceInput>(
      getSiteEventSourcesAddInputUrl(':workspaceId', ':platform'),
      async ({ request }) => {
        const body = await request.json()
        writes.push(body)
        const website = { ...segment, inputName: body.name }
        listed = [website]
        return HttpResponse.json(
          { key: 'omes_abcdefghij12_secret', resource: website },
          { status: 201 },
        )
      },
    ),
  )

  const { screen } = await renderPlatform('segment')

  await screen.getByRole('link', { name: 'Add input' }).click()

  const add = screen.getByRole('dialog', { name: 'Add input' })
  await add.getByRole('textbox', { name: 'Input name' }).fill('Cancelled')
  await add.getByRole('button', { name: 'Cancel' }).click()
  await screen.getByRole('button', { name: 'Leave' }).click()
  expect(writes).toEqual([])

  await screen.getByRole('link', { name: 'Add input' }).click()
  await add.getByRole('button', { name: 'Add input' }).click()
  await expect.element(add.getByRole('textbox', { name: 'Input name' })).toBeInvalid()
  expect(writes).toEqual([])
  await add.getByRole('textbox', { name: 'Input name' }).fill('Website')
  await add.getByRole('button', { name: 'Add input' }).click()
  const issued = screen.getByRole('dialog', { name: 'Website' })
  await expect
    .element(issued.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_abcdefghij12_secret')
  await expect.element(add).not.toBeInTheDocument()
  // The navigation that closed the dialog of the new input leaves the focus with the Key.
  await expect.poll(() => issued.element().contains(document.activeElement)).toBe(true)
  expect(writes).toEqual([{ name: 'Website', serverOnly: false }])
  await issued.getByRole('button', { name: 'Close' }).click()
  await expect.element(screen.getByRole('link', { name: 'Website' })).toBeVisible()
  await screen.getByRole('link', { name: 'Add input' }).click()
  await expect
    .element(add.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()
  await add.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expectAccessible()
})

test('revoking access during overlap keeps the Event source and its declaration', async () => {
  let listed: SiteEventSourceResource = {
    ...segment,
    serverOnly: true,
    previousKey: {
      id: testId(72),
      prefix: 'klmnopqrst34',
      issuedAt: TIMESTAMPS.createdAt,
      expiresAt: new Date(Date.now() + 60 * 60 * 1000).toISOString(),
      lastUsedAt: null,
    },
  }
  let revoked = false
  worker.use(
    getSiteEventSourcesListMockHandler(() => [listed]),
    http.delete<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesRevokeKeysUrl(':workspaceId', ':inputId'),
      () => {
        revoked = true
        listed = { ...disconnected, serverOnly: true }
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderPlatform('segment', segment.inputId)

  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke access' }).click()
  await confirmTyped(screen, 'Revoke input access', 'Revoke access')

  await screen.getByRole('button', { name: 'Source actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Issue a Key' })).toBeInTheDocument()
  expect(revoked).toBe(true)
  await expect.element(screen.getByText('Connected', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText(/^Key starting/)).not.toBeInTheDocument()
  await expect.element(screen.getByText(/^Previous Key starting/)).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('switch', { name: /^Only server-side sources are connected/ }))
    .toBeChecked()
})

test('confirms elevation and shows its replacement Key once', async () => {
  let sent: unknown
  let listed = segment
  worker.use(
    getSiteEventSourcesListMockHandler(() => [listed]),
    http.put<{ workspaceId: string; inputId: string }, SiteUpdateEventSourceInput>(
      getSiteEventSourcesUpdateUrl(':workspaceId', ':inputId'),
      async ({ request }) => {
        sent = await request.json()
        listed = { ...segment, serverOnly: true }
        return HttpResponse.json({ resource: listed, key: 'omes_klmnopqrst34_fresh' })
      },
    ),
  )

  const { screen, queryClient } = await renderPlatform('segment', segment.inputId)

  const toggle = screen.getByRole('switch', { name: /^Only server-side sources are connected/ })
  await expect.element(toggle).not.toBeChecked()
  await toggle.click()
  await confirmTyped(screen, 'Declare input server-only', 'Declare server-only')
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_klmnopqrst34_fresh')

  await expect.element(toggle).toBeChecked()
  expect(sent).toEqual({ name: 'Default', serverOnly: true })
  await expect
    .poll(() =>
      JSON.stringify(
        queryClient
          .getMutationCache()
          .getAll()
          .map((mutation) => mutation.state.data),
      ),
    )
    .not.toContain('_fresh')
  await expectAccessible()
})

test('a Member can inspect Default and activity without access to controls', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteConnectionsCatalogMockHandler([segmentEntry({ canAddEventSourceInput: false })]),
    getSiteEventSourcesListMockHandler([segment]),
  )

  const { screen } = await renderPlatform('segment')
  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Edit' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Disable intake' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('menuitem', { name: 'Rotate Key' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Archive input' }))
    .not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Input settings' }).click()

  await expect.element(screen.getByRole('dialog', { name: 'Default' })).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Source actions' }))
    .not.toBeInTheDocument()
})

test('rotates a Key, shows its secret once, retires its predecessor and can revoke access', async () => {
  const replacement = { ...segment, keyPrefix: 'klmnopqrst34' }
  const archivedSibling = {
    ...disconnected,
    inputId: testId(71),
    inputName: 'Archived backend',
    state: 'archived' as const,
  }
  const previousKey = {
    id: testId(72),
    prefix: 'abcdefghij12',
    issuedAt: TIMESTAMPS.createdAt,
    expiresAt: new Date(Date.now() + 60 * 60 * 1000).toISOString(),
    lastUsedAt: TIMESTAMPS.createdAt,
  }
  let listed = segment
  worker.use(
    getSiteEventSourcesListMockHandler(() => [archivedSibling, listed]),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesCreateKeyRotationUrl(':workspaceId', ':inputId'),
      () => {
        listed = { ...replacement, previousKey }
        return HttpResponse.json(
          { key: 'omes_klmnopqrst34_fresh', resource: listed },
          { status: 201 },
        )
      },
    ),
    http.delete<{ workspaceId: string; inputId: string; keyId: string }>(
      getSiteEventSourcesRetireKeyUrl(':workspaceId', ':inputId', ':keyId'),
      () => {
        listed = replacement
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.delete<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesRevokeKeysUrl(':workspaceId', ':inputId'),
      () => {
        listed = disconnected
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen, router } = await renderPlatform('segment')
  const actions = screen
    .getByRole('row', { name: /Default/ })
    .getByRole('button', { name: 'More actions' })
  await actions.click()
  await screen.getByRole('menuitem', { name: 'Rotate Key' }).click()
  const secret = screen.getByRole('dialog', { name: 'Default' })
  await expect
    .element(secret.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_klmnopqrst34_fresh')
  await expectAccessible()
  await secret.getByRole('button', { name: 'Close' }).click()
  await actions.click()
  await expect.element(screen.getByRole('menuitem', { name: 'Rotate Key' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Edit' }).click()
  await expect.element(screen.getByText('Previous Key starting omes_abcdefghij12')).toBeVisible()

  await expect.element(screen.getByText('Archived inputs', { exact: true })).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Default' })
    .getByRole('button', { name: 'Close' })
    .click()
  await screen.getByRole('switch', { name: 'Archived inputs' }).click()
  await screen.getByRole('link', { name: 'Archived backend' }).click()
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Restore input' })).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()
  await screen
    .getByRole('dialog', { name: 'Archived backend' })
    .getByRole('button', { name: 'Close' })
    .click()
  await screen.getByRole('switch', { name: 'Archived inputs' }).click()
  await screen.getByRole('link', { name: 'Default' }).click()
  await expect.element(screen.getByText('Key starting omes_klmnopqrst34')).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()

  await router.navigate({ to: Route.to, params: { workspaceId: '101', providerId: 'rudderstack' } })
  await expect.element(screen.getByRole('heading', { name: 'RudderStack' })).toBeVisible()
  await expect.element(screen.getByText(/^Copy this Key now/)).not.toBeInTheDocument()
  router.history.back()
  await expect.element(screen.getByText('Key starting omes_klmnopqrst34')).toBeVisible()
  await expect.element(screen.getByText('Previous Key starting omes_abcdefghij12')).toBeVisible()
  await expect.element(screen.getByText(/^Copy this Key now/)).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Rotate Key' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Retire previous Key' }).click()
  await confirmTyped(screen, 'Retire previous Key', 'Retire previous Key')
  await expect
    .element(screen.getByText('Previous Key starting omes_abcdefghij12'))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText('Key starting omes_klmnopqrst34')).toBeVisible()

  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke access' }).click()
  await confirmTyped(screen, 'Revoke input access', 'Revoke access')
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Issue a Key' })).toBeVisible()
})

test('disables and enables one connection from its row and preserves its Key', async () => {
  const backend = { ...segment, inputId: testId(71), inputName: 'Backend' }
  let listed: SiteEventSourceResource = backend
  let disabledInput: string | undefined
  worker.use(
    getSiteEventSourcesListMockHandler(() => [segment, listed]),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesDisableUrl(':workspaceId', ':inputId'),
      ({ params }) => {
        disabledInput = params.inputId
        listed = { ...listed, state: 'disabled' }
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesEnableUrl(':workspaceId', ':inputId'),
      ({ params }) => {
        expect(params.inputId).toBe(backend.inputId)
        listed = { ...listed, state: 'active' }
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderPlatform('segment')
  const row = screen.getByRole('row', { name: /Backend/ })
  const sibling = screen.getByRole('row', { name: /Default/ })
  const actions = row.getByRole('button', { name: 'More actions' })
  const dialog = screen.getByRole('dialog', { name: 'Disable input intake' })

  await expect.element(actions).toBeVisible()
  actions.element().focus()
  await userEvent.keyboard('{Enter}')
  await screen.getByRole('menuitem', { name: 'Disable intake' }).click()
  await expect.element(dialog.getByText('Backend', { exact: true })).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(row.getByText('Connected', { exact: true })).toBeVisible()
  expect(disabledInput).toBeUndefined()

  await actions.click()
  await screen.getByRole('menuitem', { name: 'Disable intake' }).click()
  await dialog.getByRole('button', { name: 'Disable intake' }).click()
  await expect.element(row.getByText('Disabled', { exact: true })).toBeVisible()
  await expect.element(sibling.getByText('Connected', { exact: true })).toBeVisible()
  expect(disabledInput).toBe(backend.inputId)

  await actions.click()
  await screen.getByRole('menuitem', { name: 'Edit' }).click()
  const settings = screen.getByRole('dialog', { name: 'Backend' })
  await expect.element(settings.getByText('Key starting omes_abcdefghij12')).toBeVisible()
  await settings.getByRole('button', { name: 'Close' }).click()
  await actions.click()
  await screen.getByRole('menuitem', { name: 'Enable intake' }).click()
  await expect.element(row.getByText('Connected', { exact: true })).toBeVisible()
  await expectAccessible()
})

const overlap = {
  id: testId(72),
  prefix: 'klmnopqrst34',
  issuedAt: TIMESTAMPS.createdAt,
  expiresAt: new Date(Date.now() + 60 * 60 * 1000).toISOString(),
  lastUsedAt: null,
}

const menuItems = (screen: Screen) =>
  screen
    .getByRole('menuitem')
    .elements()
    .map((item) => item.textContent)

test.each<{ input: string; listed: SiteEventSourceResource; actions: string[] }>([
  {
    input: 'taking deliveries with a Key',
    listed: segment,
    actions: ['Rotate Key', 'Disable intake', 'Revoke access', 'Archive input'],
  },
  {
    input: 'in the middle of a rotation',
    listed: { ...segment, previousKey: overlap },
    actions: ['Retire previous Key', 'Disable intake', 'Revoke access', 'Archive input'],
  },
  {
    input: 'refusing deliveries with a Key',
    listed: { ...segment, state: 'disabled' },
    actions: ['Rotate Key', 'Enable intake', 'Revoke access', 'Archive input'],
  },
  {
    input: 'taking deliveries without a Key',
    listed: disconnected,
    actions: ['Issue a Key', 'Disable intake', 'Archive input'],
  },
  {
    input: 'refusing deliveries without a Key',
    listed: { ...disconnected, state: 'disabled' },
    actions: ['Issue a Key', 'Enable intake', 'Archive input'],
  },
  {
    input: 'out of use',
    listed: { ...disconnected, state: 'archived' },
    actions: ['Restore input'],
  },
])(
  'the row menu and the dialog of an input $input offer the same actions',
  async ({ listed, actions }) => {
    worker.use(getSiteEventSourcesListMockHandler([listed]))
    const { screen } = await renderPlatform('segment')
    await showList(screen, listed)

    await screen.getByRole('button', { name: 'More actions' }).click()
    await expect.poll(() => menuItems(screen)).toEqual(['Live Events', 'Edit', ...actions])
    await screen.getByRole('menuitem', { name: 'Edit' }).click()
    await screen.getByRole('button', { name: 'Source actions' }).click()

    await expect.poll(() => menuItems(screen)).toEqual(actions)
  },
)

// An archived input is listed only behind its switch.
async function showList(screen: Screen, listed: SiteEventSourceResource) {
  if (listed.state === 'archived') {
    await screen.getByRole('switch', { name: 'Archived inputs' }).click()
  }
}

async function issueFrom(screen: Screen, place: 'row' | 'dialog') {
  if (place === 'row') {
    await screen.getByRole('button', { name: 'More actions' }).click()
  } else {
    await screen.getByRole('link', { name: 'Default' }).click()
    await screen.getByRole('button', { name: 'Source actions' }).click()
  }
  await screen.getByRole('menuitem', { name: 'Issue a Key' }).click()
}

const withdrawals: { withdrawal: string; change: Partial<SiteEventSourceResource> }[] = [
  { withdrawal: 'its input is archived', change: { state: 'archived' } },
  { withdrawal: 'its access is revoked', change: {} },
]

test.each(
  withdrawals.flatMap((withdrawal) =>
    (['row', 'dialog'] as const).map((place) => ({ ...withdrawal, place })),
  ),
)(
  'a Key issued from the $place is shown once, and goes when $withdrawal elsewhere',
  async ({ place, change }) => {
    let listed = disconnected
    worker.use(
      getSiteEventSourcesListMockHandler(() => [listed]),
      http.post(getSiteEventSourcesCreateKeyUrl(':workspaceId', ':inputId'), () => {
        listed = { ...segment, keyPrefix: 'klmnopqrst34' }
        return HttpResponse.json(
          { resource: listed, key: 'omes_klmnopqrst34_secret' },
          { status: 201 },
        )
      }),
    )
    const { screen, router, queryClient } = await renderPlatform('segment')

    await issueFrom(screen, place)
    const secret = screen.getByRole('textbox', { name: /^Copy this Key now/ })
    await expect.element(secret).toHaveValue('omes_klmnopqrst34_secret')
    // In the page's state alone, once the client has dropped the answered mutation: it does so a tick
    // after the menu that sent it is gone.
    await expect
      .poll(() =>
        JSON.stringify([
          queryClient
            .getQueryCache()
            .getAll()
            .map((query) => query.state.data),
          queryClient
            .getMutationCache()
            .getAll()
            .map((mutation) => mutation.state.data),
          router.state.location.href,
          router.history.location.state,
          localStorage,
          sessionStorage,
        ]),
      )
      .not.toContain('_secret')

    listed = { ...listed, ...change, keyPrefix: null, keyIssuedAt: null }
    await queryClient.invalidateQueries()

    await expect.element(secret).not.toBeInTheDocument()
  },
)

test('archives and restores the same input and then issues a fresh Key', async () => {
  let listed: SiteEventSourceResource = { ...segment, lastDeliveredAt: TIMESTAMPS.createdAt }
  worker.use(
    getSiteEventSourcesListMockHandler(() => [listed]),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesArchiveUrl(':workspaceId', ':inputId'),
      () => {
        listed = { ...listed, state: 'archived', keyPrefix: null, keyIssuedAt: null }
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesUnarchiveUrl(':workspaceId', ':inputId'),
      () => {
        listed = { ...listed, state: 'active' }
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesCreateKeyUrl(':workspaceId', ':inputId'),
      () => {
        listed = { ...listed, keyPrefix: 'klmnopqrst34', keyIssuedAt: TIMESTAMPS.createdAt }
        return HttpResponse.json(
          { resource: listed, key: 'omes_klmnopqrst34_fresh' },
          { status: 201 },
        )
      },
    ),
  )

  const { screen } = await renderPlatform('segment')
  const row = screen.getByRole('row', { name: /Default/ })
  await row.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Archive input' }).click()
  await confirmTyped(screen, 'Archive input', 'Archive input')

  await expect.element(row).not.toBeInTheDocument()
  await screen.getByRole('switch', { name: 'Archived inputs' }).click()
  await row.getByRole('link', { name: 'Default' }).click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Default' }).getByText('Archived', { exact: true }))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Issue a Key' }))
    .not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Restore input' }).click()
  await expect
    .element(
      screen.getByRole('dialog', { name: 'Default' }).getByText('Not connected', { exact: true }),
    )
    .toBeVisible()
  await expect.element(screen.getByRole('dialog', { name: 'Default' })).toBeVisible()
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Issue a Key' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_klmnopqrst34_fresh')
  await expectAccessible()
})

test.each([testId(99), testId(71), 'abc'])(
  'an unknown or wrong-platform input %s cannot change another input',
  async (inputId) => {
    const writes: string[] = []
    function recordWrite(params: { inputId: string }) {
      writes.push(params.inputId)
      return new HttpResponse(null, { status: 500 })
    }
    worker.use(
      getSiteEventSourcesListMockHandler([
        segment,
        { ...segment, platform: 'rudderstack', inputId: testId(71) },
      ]),
      http.post<{ workspaceId: string; inputId: string }>(
        getSiteEventSourcesCreateKeyRotationUrl(':workspaceId', ':inputId'),
        ({ params }) => recordWrite(params),
      ),
      http.post<{ workspaceId: string; inputId: string }>(
        getSiteEventSourcesEnableUrl(':workspaceId', ':inputId'),
        ({ params }) => recordWrite(params),
      ),
      http.post<{ workspaceId: string; inputId: string }>(
        getSiteEventSourcesDisableUrl(':workspaceId', ':inputId'),
        ({ params }) => recordWrite(params),
      ),
    )
    const { screen } = await renderPlatform('segment', inputId)

    await expect.element(screen.getByText('This Event source is unavailable.')).toBeVisible()
    await expect
      .element(screen.getByRole('button', { name: 'Source actions' }))
      .not.toBeInTheDocument()
    await expect.element(screen.getByRole('dialog', { name: 'Input settings' })).toBeVisible()
    expect(writes).toEqual([])
  },
)

const renderNewInput = async () =>
  renderWithRouter(<PlatformSourcePage />, {
    ...routeMount(Route, SEGMENT),
    destinations: [{ route: newInputRoute, ui: <NewPlatformInputModal /> }],
    initialPath: NEW_INPUT,
  })

test('Back after the new Key is closed does not return to the sent form', async () => {
  let listed: SiteEventSourceResource[] = []
  worker.use(
    getSiteEventSourcesListMockHandler(() => listed),
    http.post<{ workspaceId: string; platform: string }, SiteCreateEventSourceInput>(
      getSiteEventSourcesAddInputUrl(':workspaceId', ':platform'),
      () => {
        listed = [segment]
        return HttpResponse.json(
          { key: 'omes_abcdefghij12_secret', resource: segment },
          { status: 201 },
        )
      },
    ),
  )
  const { screen, router } = await renderPlatform('segment')
  await screen.getByRole('link', { name: 'Add input' }).click()
  expect(router.state.location.pathname).toBe(NEW_INPUT)
  const dialog = screen.getByRole('dialog', { name: 'Add input' })
  await dialog.getByRole('textbox', { name: 'Input name' }).fill('Default')
  await dialog.getByRole('button', { name: 'Add input' }).click()
  const issued = screen.getByRole('dialog', { name: 'Default' })
  await expect.element(issued.getByRole('textbox', { name: /^Copy this Key now/ })).toBeVisible()
  expect(router.state.location.href).not.toContain('secret')

  await issued.getByRole('button', { name: 'Close' }).click()
  await expect.element(issued).not.toBeInTheDocument()
  router.history.back()

  await expect.poll(() => router.state.location.pathname).toBe(PLATFORM)
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('the dialog of a new input stays open while its write is pending', async () => {
  const gate = requestGate()
  let listed: SiteEventSourceResource[] = []
  worker.use(
    getSiteEventSourcesListMockHandler(() => listed),
    http.post<{ workspaceId: string; platform: string }, SiteCreateEventSourceInput>(
      getSiteEventSourcesAddInputUrl(':workspaceId', ':platform'),
      async () => {
        await gate.hold()
        listed = [segment]
        return HttpResponse.json(
          { key: 'omes_abcdefghij12_secret', resource: segment },
          { status: 201 },
        )
      },
    ),
  )
  const { screen, router } = await renderNewInput()
  const dialog = screen.getByRole('dialog', { name: 'Add input' })
  await dialog.getByRole('textbox', { name: 'Input name' }).fill('Default')
  await dialog.getByRole('button', { name: 'Add input' }).click()
  await gate.received

  await userEvent.keyboard('{Escape}')

  await expect.element(dialog.getByRole('button', { name: 'Close' })).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(NEW_INPUT)
  gate.release()
  const issued = screen.getByRole('dialog', { name: 'Default' })
  await expect.element(issued.getByRole('textbox', { name: /^Copy this Key now/ })).toBeVisible()
})

test('the Key of a new input is shown while the list has not been read since', async () => {
  worker.use(
    getSiteEventSourcesListMockHandler([]),
    http.post<{ workspaceId: string; platform: string }, SiteCreateEventSourceInput>(
      getSiteEventSourcesAddInputUrl(':workspaceId', ':platform'),
      () =>
        HttpResponse.json({ key: 'omes_abcdefghij12_secret', resource: segment }, { status: 201 }),
    ),
  )
  const { screen } = await renderNewInput()
  const dialog = screen.getByRole('dialog', { name: 'Add input' })
  await dialog.getByRole('textbox', { name: 'Input name' }).fill('Default')
  await dialog.getByRole('button', { name: 'Add input' }).click()

  await expect
    .element(
      screen.getByRole('dialog', { name: 'Default' }).getByRole('textbox', {
        name: /^Copy this Key now/,
      }),
    )
    .toHaveValue('omes_abcdefghij12_secret')
})
