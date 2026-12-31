import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { page as browser, userEvent } from 'vitest/browser'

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
import { routeMount } from '../../../test/routeMount.ts'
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

const PLATFORM = '/workspaces/101/settings/integrations/segment'

// The platform's page with its dialogs of an input as its child routes.
const renderPlatform = async (platform: string, inputId?: string) =>
  renderWithRouter(<PlatformSourcePage />, {
    ...routeMount(Route, { workspaceId: '101', providerId: platform }),
    destinations: [
      { route: inputRoute, ui: <PlatformInputModal /> },
      { route: newInputRoute, ui: <NewPlatformInputModal /> },
    ],
    ...(inputId && {
      initialPath: `/workspaces/101/settings/integrations/${platform}/inputs/${inputId}`,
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

  await expect
    .element(screen.getByRole('link', { name: 'How to set up the webhook in Segment' }))
    .toHaveAttribute('href', 'https://getsphericon.com/docs/integrations/segment')
  await expect.element(screen.getByText('Connected', { exact: true })).not.toBeInTheDocument()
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
  await expect.element(screen.getByText('Connected', { exact: true })).toBeInTheDocument()
  await screen.getByRole('link', { name: 'Add input' }).click()
  await expect
    .element(add.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()
  await add.getByRole('button', { name: 'Cancel' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: 'URL to paste into the platform' }))
    .toHaveValue('https://ingest.sphericon.test/sources/segment')
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expectAccessible()
})

test('the Key is not shown again on a fresh load', async () => {
  worker.use(getSiteEventSourcesListMockHandler([segment]))

  const { screen } = await renderPlatform('segment', segment.inputId)

  await expect.element(screen.getByText('Key starting omes_abcdefghij12')).toBeInTheDocument()
  await expect.element(screen.getByText(/^Copy this Key now/)).not.toBeInTheDocument()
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
  await expect
    .element(
      screen.getByText(
        /Connect only server-side sources .* browser calls could overwrite Contacts/,
      ),
    )
    .toBeInTheDocument()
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

  await expect.element(screen.getByRole('heading', { name: 'Segment', level: 1 })).toBeVisible()
  await expect.element(screen.getByRole('dialog', { name: 'Default' })).toBeVisible()
  await expect
    .element(screen.getByRole('dialog', { name: 'Default' }).getByText('Waiting for events'))
    .toBeVisible()
  await expect.element(screen.getByText('Key has not been used')).toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Source actions' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByText('Browser or mixed sources can send to this input'))
    .toBeVisible()
})

test('a Member opening a manual-only platform directly can read how to authorize a sender', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteConnectionsCatalogMockHandler([segmentEntry({ canAddEventSourceInput: false })]),
    getSiteEventSourcesListMockHandler([]),
  )

  const { screen } = await renderPlatform('segment')

  await expect.element(screen.getByRole('heading', { name: 'Segment', level: 1 })).toBeVisible()
  await expect
    .element(screen.getByText('An Owner or Admin can issue an Event source Key.'))
    .toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('Authorization: Bearer <key>')).toBeVisible()
  await expect
    .element(screen.getByText(/^An identify verifies an email address only through an input/))
    .toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'URL to paste into the platform' }))
    .toHaveValue('https://ingest.sphericon.test/sources/segment')
  await expect
    .element(screen.getByRole('tab', { name: 'Catalog destination' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Add input' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a platform that requires an upgrade still shows its setup guide', async () => {
  worker.use(
    getSiteEventSourcesListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...sourceEntry('new-platform', 'New Platform', ''),
        setup: 'upgradeRequired',
        eventSourceSetup: 'upgradeRequired',
        canAddEventSourceInput: false,
        setupInstructions: 'Add an event forwarding destination.',
      },
    ]),
  )

  const { screen } = await renderPlatform('new-platform')
  await expect
    .element(screen.getByText('This provider requires a newer version of Sphericon.'))
    .toBeVisible()
  await expect.element(screen.getByText('Add an event forwarding destination.')).toBeVisible()
})

test('an unavailable executor preserves a connected Event source and its controls', async () => {
  worker.use(
    getSiteEventSourcesListMockHandler([
      { ...segment, serverOnly: true, lastDeliveredAt: TIMESTAMPS.createdAt },
    ]),
    getSiteConnectionsCatalogMockHandler([
      segmentEntry({
        setup: 'executorUnavailable',
        eventSourceSetup: 'executorUnavailable',
        canAddEventSourceInput: false,
      }),
    ]),
  )

  const { screen } = await renderPlatform('segment', segment.inputId)

  await expect
    .element(
      screen.getByRole('dialog', { name: 'Default' }).getByText('Unavailable', { exact: true }),
    )
    .toBeVisible()
  await expect.element(screen.getByText('Connected', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Key starting omes_abcdefghij12')).toBeVisible()
  await expect
    .element(screen.getByRole('dialog', { name: 'Default' }).getByText(/^Last delivered .* ago$/))
    .toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'URL to paste into the platform' }))
    .toHaveValue('https://ingest.sphericon.test/sources/segment')
  await expect
    .element(screen.getByRole('switch', { name: /^Only server-side sources are connected/ }))
    .toBeChecked()
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Revoke access' })).toBeEnabled()
})

test('adds and renames inputs on one platform page', async () => {
  const backend = {
    ...segment,
    inputId: testId(71),
    inputName: 'Backend',
    keyPrefix: 'backendkey12',
  }
  let listed = [segment]
  worker.use(
    getSiteEventSourcesListMockHandler(() => listed),
    http.put<{ workspaceId: string; inputId: string }, SiteUpdateEventSourceInput>(
      getSiteEventSourcesUpdateUrl(':workspaceId', ':inputId'),
      async ({ request }) => {
        const { name } = await request.json()
        const renamed = { ...segment, inputName: name }
        listed = [renamed]
        return HttpResponse.json({ resource: renamed })
      },
    ),
    http.post<{ workspaceId: string; platform: string }, SiteCreateEventSourceInput>(
      getSiteEventSourcesAddInputUrl(':workspaceId', ':platform'),
      async ({ request }) => {
        const { name, serverOnly = false } = await request.json()
        const created = { ...backend, inputName: name, serverOnly }
        listed = [...listed, created]
        return HttpResponse.json(
          { key: 'omes_backendkey12_secret', resource: created },
          { status: 201 },
        )
      },
    ),
  )
  const { screen } = await renderPlatform('segment', segment.inputId)
  await screen.getByRole('button', { name: 'Rename input' }).click()
  const rename = screen.getByRole('dialog', { name: 'Rename input' })
  await expect.element(rename.getByRole('textbox', { name: 'Input name' })).toHaveValue('Default')
  await expectAccessible()
  await rename.getByRole('textbox', { name: 'Input name' }).fill('Website')
  await rename.getByRole('button', { name: 'Rename input' }).click()
  await expect.element(screen.getByRole('dialog', { name: 'Website' })).toBeVisible()
  await screen
    .getByRole('dialog', { name: 'Website' })
    .getByRole('button', { name: 'Close' })
    .click()

  await screen.getByRole('link', { name: 'Add input' }).click()
  const add = screen.getByRole('dialog', { name: 'Add input' })
  await expect.element(add.getByRole('textbox', { name: 'Input name' })).toBeVisible()
  await expectAccessible()
  await add.getByRole('textbox', { name: 'Input name' }).fill('Backend')
  await add.getByRole('checkbox', { name: /^Only server-side sources are connected/ }).click()
  await add.getByRole('button', { name: 'Add input' }).click()
  const issued = screen.getByRole('dialog', { name: 'Backend' })
  await expect
    .element(issued.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_backendkey12_secret')
  await expectAccessible()
  await issued.getByRole('button', { name: 'Close' }).click()
  await screen.getByRole('link', { name: 'Backend' }).click()
  await expect.element(screen.getByText('Key starting omes_backendkey12')).toBeVisible()
  await expect
    .element(screen.getByRole('switch', { name: /^Only server-side sources are connected/ }))
    .toBeChecked()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: 'Website', includeHidden: true }))
    .toBeVisible()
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
  await expect.element(screen.getByText(/^Previous Key expires in /)).toBeVisible()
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
  await expect.element(dialog.getByText(/the platform may discard them/)).toBeVisible()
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

// The row leaves the page as it was; the dialog stays open under the Key, and is closed too.
async function leaveInput(screen: Screen, place: 'row' | 'dialog') {
  if (place === 'dialog') {
    await screen
      .getByRole('dialog', { name: 'Default' })
      .getByRole('button', { name: 'Close' })
      .click()
  }
}

test.each(['row', 'dialog'] as const)(
  'a Key issued from the %s is not shown again once closed',
  async (place) => {
    let listed = disconnected
    worker.use(
      getSiteEventSourcesListMockHandler(() => [listed]),
      http.post(getSiteEventSourcesCreateKeyUrl(':workspaceId', ':inputId'), () => {
        listed = segment
        return HttpResponse.json(
          { resource: listed, key: 'omes_abcdefghij12_secret' },
          { status: 201 },
        )
      }),
    )
    const { screen } = await renderPlatform('segment')
    await issueFrom(screen, place)
    const secret = screen.getByRole('textbox', { name: /^Copy this Key now/ })
    await expect.element(secret).toBeVisible()

    // A click reaches the Key's dialog, so it lies over the input's.
    await screen
      .getByRole('dialog')
      .filter({ hasText: 'Copy this Key now' })
      .getByRole('button', { name: 'Close' })
      .click()
    await expect.element(secret).not.toBeInTheDocument()
    await leaveInput(screen, place)
    await screen.getByRole('link', { name: 'Default' }).click()

    await expect.element(screen.getByText('Key starting omes_abcdefghij12')).toBeVisible()
    await expect.element(secret).not.toBeInTheDocument()
  },
)

test('a Member sees no action of an archived input', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteEventSourcesListMockHandler([{ ...disconnected, state: 'archived' }]),
  )
  const { screen } = await renderPlatform('segment')
  await screen.getByRole('switch', { name: 'Archived inputs' }).click()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.poll(() => menuItems(screen)).toEqual(['Live Events', 'Input settings'])
  await screen.getByRole('menuitem', { name: 'Input settings' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Default' })
  await expect.element(dialog.getByText('Archived', { exact: true })).toBeVisible()
  await expect
    .element(dialog.getByRole('button', { name: 'Source actions' }))
    .not.toBeInTheDocument()
  await expect.element(dialog.getByRole('button', { name: 'Rename input' })).not.toBeInTheDocument()
})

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
  await expect
    .element(screen.getByRole('dialog', { name: 'Default' }).getByText(/^Last delivered/))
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
  await expect
    .element(screen.getByRole('dialog', { name: 'Default' }).getByText(/^Last delivered/))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Issue a Key' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_klmnopqrst34_fresh')
  await expectAccessible()
})

test('opens table rows with keyboard and pointer and keeps the setup guide in place', async () => {
  const backend = {
    ...segment,
    inputId: testId(71),
    inputName: 'Backend',
    state: 'disabled' as const,
  }
  worker.use(getSiteEventSourcesListMockHandler([segment, backend]))
  const { screen } = await renderPlatform('segment')

  const guide = screen.getByRole('heading', { name: 'Authentication' })
  await expect.element(screen.getByText('Last activity', { exact: true })).toBeVisible()
  await expect.element(guide).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  const first = screen.getByRole('link', { name: 'Default' })
  first.element().focus()
  await userEvent.keyboard('{Enter}')
  const firstDialog = screen.getByRole('dialog', { name: 'Default' })
  await expect.element(firstDialog.getByText('Key starting omes_abcdefghij12')).toBeVisible()
  await expectAccessible()
  await userEvent.keyboard('{Escape}')
  await expect.element(firstDialog).not.toBeInTheDocument()
  await expect.element(guide).toBeVisible()

  await screen.getByText('Disabled', { exact: true }).click()
  const secondDialog = screen.getByRole('dialog', { name: 'Backend' })
  await expect.element(secondDialog).toBeVisible()
  await secondDialog.getByRole('button', { name: 'Close' }).click()
  await expect.element(secondDialog).not.toBeInTheDocument()
  await expect.element(guide).toBeVisible()
})

test('shows the selected connection’s authentication and sample delivery endpoints', async () => {
  const backend = {
    ...segment,
    inputId: testId(71),
    inputName: 'Backend',
    keyPrefix: 'klmnopqrst34',
  }
  worker.use(getSiteEventSourcesListMockHandler([segment, backend]))
  const { screen } = await renderPlatform('segment')
  await screen.getByRole('link', { name: 'Backend' }).click()

  const settings = screen.getByRole('dialog', { name: 'Backend' })
  await expect
    .element(settings.getByText('Use a Key issued for Backend in the Authorization header.'))
    .toBeVisible()
  await expect
    .element(settings.getByRole('textbox', { name: 'Test authentication URL' }))
    .toHaveValue('https://ingest.sphericon.test/sources/segment/test-auth')
  await expect
    .element(settings.getByRole('textbox', { name: 'Test delivery URL' }))
    .toHaveValue('https://ingest.sphericon.test/sources/segment/test')
  await expect.element(settings.getByText('Key starting omes_klmnopqrst34')).toBeVisible()
  await expect
    .element(settings.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()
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
    ...routeMount(Route, { workspaceId: '101', providerId: 'segment' }),
    destinations: [{ route: newInputRoute, ui: <NewPlatformInputModal /> }],
    initialPath: `${PLATFORM}/inputs/new`,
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
  expect(router.state.location.pathname).toBe(`${PLATFORM}/inputs/new`)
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

test('a Member without the permission reads why an input cannot be added', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteEventSourcesListMockHandler([]),
  )

  const { screen } = await renderNewInput()

  const dialog = screen.getByRole('dialog', { name: 'Add input' })
  await expect.element(dialog.getByText(/You do not have permission to add this/)).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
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
  expect(router.state.location.pathname).toBe(`${PLATFORM}/inputs/new`)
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

test('a platform that takes no input says so in the dialog', async () => {
  worker.use(
    getSiteEventSourcesListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([
      segmentEntry({ canAddEventSourceInput: false, eventSourceSetup: 'guideOnly' }),
    ]),
  )
  const { screen } = await renderNewInput()

  const dialog = screen.getByRole('dialog', { name: 'Add input' })
  await expect.element(dialog.getByText('This Event source is unavailable.')).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
})

test("a platform's page and its dialogs are read on a phone", async () => {
  await browser.viewport(390, 844)
  worker.use(getSiteEventSourcesListMockHandler([segment]))
  const { screen } = await renderPlatform('segment')
  await expect.element(screen.getByRole('table', { name: 'Inputs' })).toBeVisible()
  await expectAccessible()

  await screen.getByRole('link', { name: 'Add input' }).click()
  const added = screen.getByRole('dialog', { name: 'Add input' })
  await expect.element(added.getByRole('textbox', { name: 'Input name' })).toBeVisible()
  await expectAccessible()
  await added.getByRole('button', { name: 'Cancel' }).click()

  await screen.getByRole('link', { name: 'Default' }).click()
  const input = screen.getByRole('dialog', { name: 'Default' })
  await expect.element(input.getByText('Key starting omes_abcdefghij12')).toBeVisible()
  await expectAccessible()
})

test('an input the platform does not have is said inside the dialog, over its list', async () => {
  worker.use(getSiteEventSourcesListMockHandler([segment]))
  const { screen } = await renderPlatform('segment', testId(99))

  await expect
    .element(screen.getByRole('dialog').getByText('This Event source is unavailable.'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('table', { name: 'Inputs', includeHidden: true }))
    .toBeInTheDocument()
})
