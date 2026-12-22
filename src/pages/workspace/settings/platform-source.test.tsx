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
import { getSiteConnectionsCatalogMockHandler } from '../../../generated/site-orval/site-connections/site-connections.msw.ts'
import { getSiteEventSourcesListMockHandler } from '../../../generated/site-orval/site-event-sources/site-event-sources.msw.ts'
import {
  getSiteEventSourcesListUrl,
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
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as newInputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/new.tsx'
import { Route as inputRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform_.inputs.$inputId.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import {
  FORWARDED_DATA_SOURCE,
  testId,
  TIMESTAMPS,
  workspace,
  siteProvider,
} from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { requestGate } from '../../../test/requestGate.ts'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { NewPlatformInputModal } from './NewPlatformInputModal.tsx'
import { PlatformInputPage, PlatformSourcePage } from './platform-source.tsx'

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
    categories: ['eventSources'],
    dataSource: FORWARDED_DATA_SOURCE,
    accountSchema: '',
    maturity: 'stable',
    setup: 'eventSource',
    canAddEventSourceInput: true,
    eventSourceSetup: 'eventSource',
    eventSourcePaths: {
      delivery: `/sources/${providerId}`,
      testAuth: `/sources/${providerId}/test-auth`,
      testDelivery: `/sources/${providerId}/test`,
    },
  })
}

const renderPlatform = async (platform: string, inputId?: string) => {
  const overview = { route: Route, ui: <PlatformSourcePage /> }
  const input = { route: inputRoute, ui: <PlatformInputPage /> }
  const [entry, destination] = inputId ? [input, overview] : [overview, input]
  return renderWithRouter(entry.ui, {
    ...routeMount(entry.route, { workspaceId: '101', platform, ...(inputId && { inputId }) }),
    destinations: [destination, { route: newInputRoute, ui: <NewPlatformInputModal /> }],
  })
}

beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['event_sources:manage'] })]),
    getSiteAttentionGetMockHandler({ items: [] }),
    getSiteConnectionsCatalogMockHandler([
      sourceEntry('segment', 'Segment', 'https://getsphericon.com/docs/integrations/segment'),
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

const disconnected: SiteEventSourceResource = { ...segment, keyPrefix: null, keyIssuedAt: null }

test('names the first connection and sees its Key only in the creation dialog', async () => {
  let listed: SiteEventSourceResource[] = []
  const writes: unknown[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json(listed),
    ),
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
  await screen.getByRole('link', { name: 'Add connection' }).click()

  const add = screen.getByRole('dialog', { name: 'Add connection' })
  await add.getByRole('textbox', { name: 'Input name' }).fill('Cancelled')
  await add.getByRole('button', { name: 'Cancel' }).click()
  expect(writes).toEqual([])

  await screen.getByRole('link', { name: 'Add connection' }).click()
  await add.getByRole('button', { name: 'Add connection' }).click()
  await expect.element(add.getByRole('textbox', { name: 'Input name' })).toBeInvalid()
  expect(writes).toEqual([])
  await add.getByRole('textbox', { name: 'Input name' }).fill('Website')
  await add.getByRole('button', { name: 'Add connection' }).click()
  await expect
    .element(add.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_abcdefghij12_secret')
  expect(writes).toEqual([{ name: 'Website', serverOnly: false }])
  await add.getByRole('button', { name: 'Close' }).click()
  await expect.element(screen.getByRole('button', { name: 'Website' })).toBeVisible()
  await expect.element(screen.getByText('Connected', { exact: true })).toBeInTheDocument()
  await screen.getByRole('link', { name: 'Add connection' }).click()
  await expect
    .element(add.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()
  await add.getByRole('button', { name: 'Cancel' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: 'URL to paste into the platform' }))
    .toHaveValue(`${window.location.origin}/sources/segment`)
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
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json([listed]),
    ),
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
  await screen
    .getByRole('dialog', { name: 'Revoke access to this input?' })
    .getByRole('textbox', { name: /Type Default/ })
    .fill('Default')
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Revoke access to this input?' })
    .getByRole('button', { name: 'Revoke access' })
    .click()

  await expect.element(screen.getByRole('button', { name: 'Issue a Key' })).toBeInTheDocument()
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
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json([listed]),
    ),
    http.put<{ workspaceId: string; inputId: string }, SiteUpdateEventSourceInput>(
      getSiteEventSourcesUpdateUrl(':workspaceId', ':inputId'),
      async ({ request }) => {
        sent = await request.json()
        listed = { ...segment, serverOnly: true }
        return HttpResponse.json({ resource: listed, key: 'omes_klmnopqrst34_fresh' })
      },
    ),
  )

  const { screen } = await renderPlatform('segment', segment.inputId)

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
  await screen
    .getByRole('dialog', { name: 'Declare this input server-only?' })
    .getByRole('textbox', { name: /Type Default/ })
    .fill('Default')
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Declare this input server-only?' })
    .getByRole('button', { name: 'Declare server-only' })
    .click()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_klmnopqrst34_fresh')

  await expect.element(toggle).toBeChecked()
  expect(sent).toEqual({ name: 'Default', serverOnly: true })
  await expectAccessible()
})

test('says when the platform last delivered, and that a connected one never has', async () => {
  worker.use(
    getSiteEventSourcesListMockHandler([
      { ...disconnected, lastDeliveredAt: '2026-01-01T00:00:00Z' },
      { ...segment, id: testId(8), platform: 'rudderstack' },
    ]),
  )

  const delivered = await renderPlatform('segment', segment.inputId)
  await expect
    .element(
      delivered.screen
        .getByRole('dialog', { name: 'Default' })
        .getByText(/^Last delivered .* ago$/),
    )
    .toBeVisible()
  await delivered.screen.unmount()

  const { screen } = await renderPlatform('rudderstack', segment.inputId)
  await expect
    .element(screen.getByRole('dialog', { name: 'Default' }).getByText('Waiting for events'))
    .toBeVisible()
})

test('names the platform once, with the instructions of a discovered Event source', async () => {
  worker.use(
    getSiteEventSourcesListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...sourceEntry('example-cdp', 'Example CDP', ''),
        setupInstructions: 'Set the destination to the URL below.',
      },
    ]),
  )

  const { screen } = await renderPlatform('example-cdp')

  await expect.element(screen.getByRole('heading', { name: 'Example CDP', level: 1 })).toBeVisible()
  await expect.element(screen.getByText('Example CDP', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Set the destination to the URL below.')).toBeVisible()
  await expect.element(screen.getByText('No connections')).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add connection' })).toBeVisible()
  await expectAccessible()
})

test('a Member can inspect Default and activity without access to controls', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...sourceEntry('segment', 'Segment', 'https://getsphericon.com/docs/integrations/segment'),
        canAddEventSourceInput: false,
      },
    ]),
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
  await screen.getByRole('menuitem', { name: 'Connection settings' }).click()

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
    getSiteConnectionsCatalogMockHandler([
      {
        ...sourceEntry('segment', 'Segment', 'https://getsphericon.com/docs/integrations/segment'),
        canAddEventSourceInput: false,
      },
    ]),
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
    .element(screen.getByRole('textbox', { name: 'URL to paste into the platform' }))
    .toHaveValue(`${window.location.origin}/sources/segment`)
  await expect
    .element(screen.getByRole('tab', { name: 'Catalog destination' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Add connection' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('changing the guide keeps the open platform and activity', async () => {
  worker.use(
    getSiteEventSourcesListMockHandler([{ ...segment, lastDeliveredAt: TIMESTAMPS.createdAt }]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...sourceEntry('segment', 'Segment', ''),
        setupSections: [
          { title: 'Manual webhook', body: 'Create a webhook with the URL above.' },
          {
            title: 'Catalog destination',
            body: 'Select the compatible destination and provide the same URL and Key.',
          },
        ],
      },
    ]),
  )

  const { screen } = await renderPlatform('segment')

  await expect.element(screen.getByText('Create a webhook with the URL above.')).toBeVisible()
  await screen.getByRole('tab', { name: 'Catalog destination' }).click()
  await expect
    .element(
      screen.getByText('Select the compatible destination and provide the same URL and Key.'),
    )
    .toBeVisible()
  await expect
    .element(screen.getByText(/keep the same input and forward the original message IDs/i))
    .toBeVisible()
  await expect.element(screen.getByText(/^Last delivered .* ago$/)).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'Test delivery URL' }))
    .toHaveValue(`${window.location.origin}/sources/segment/test`)
  await expect
    .element(screen.getByRole('textbox', { name: 'Test authentication URL' }))
    .toHaveValue(`${window.location.origin}/sources/segment/test-auth`)
  await expect
    .element(screen.getByText('A sample sent to the live URL is processed as a live delivery.'))
    .toBeVisible()
  await screen.getByRole('tab', { name: 'Manual webhook' }).click()
  await expect.element(screen.getByText('Create a webhook with the URL above.')).toBeVisible()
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
      {
        ...sourceEntry('segment', 'Segment', 'https://getsphericon.com/docs/integrations/segment'),
        setup: 'executorUnavailable',
        eventSourceSetup: 'executorUnavailable',
        canAddEventSourceInput: false,
      },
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
    .toHaveValue(`${window.location.origin}/sources/segment`)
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
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json(listed),
    ),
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

  await screen.getByRole('link', { name: 'Add connection' }).click()
  const add = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(add.getByRole('textbox', { name: 'Input name' })).toBeVisible()
  await expectAccessible()
  await add.getByRole('textbox', { name: 'Input name' }).fill('Backend')
  await add.getByRole('switch', { name: /^Only server-side sources are connected/ }).click()
  await add.getByRole('button', { name: 'Add connection' }).click()
  await expect
    .element(add.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_backendkey12_secret')
  await expectAccessible()
  await add.getByRole('button', { name: 'Close' }).click()
  await screen.getByRole('button', { name: 'Backend' }).click()
  await expect.element(screen.getByText('Key starting omes_backendkey12')).toBeVisible()
  await expect
    .element(screen.getByRole('switch', { name: /^Only server-side sources are connected/ }))
    .toBeChecked()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Website', includeHidden: true }))
    .toBeVisible()
})

test('rotates a Key, shows its secret once, retires its predecessor and can revoke access', async () => {
  const replacement = { ...segment, keyPrefix: 'klmnopqrst34' }
  const archivedSibling = {
    ...disconnected,
    inputId: testId(71),
    inputName: 'Archived backend',
    archivedAt: TIMESTAMPS.createdAt,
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
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json([archivedSibling, listed]),
    ),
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
  await screen.getByRole('button', { name: 'Archived backend' }).click()
  await expect.element(screen.getByRole('button', { name: 'Restore input' })).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()
  await screen
    .getByRole('dialog', { name: 'Archived backend' })
    .getByRole('button', { name: 'Close' })
    .click()
  await screen.getByRole('switch', { name: 'Archived inputs' }).click()
  await screen.getByRole('button', { name: 'Default' }).click()
  await expect.element(screen.getByText('Key starting omes_klmnopqrst34')).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()

  await router.navigate({ to: Route.to, params: { workspaceId: '101', platform: 'rudderstack' } })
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
  await screen
    .getByRole('dialog', { name: 'Retire the previous Key?' })
    .getByRole('textbox', { name: /Type Default/ })
    .fill('Default')
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Retire the previous Key?' })
    .getByRole('button', { name: 'Retire previous Key' })
    .click()
  await expect
    .element(screen.getByText('Previous Key starting omes_abcdefghij12'))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText('Key starting omes_klmnopqrst34')).toBeVisible()

  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke access' }).click()
  await screen
    .getByRole('dialog', { name: 'Revoke access to this input?' })
    .getByRole('textbox', { name: /Type Default/ })
    .fill('Default')
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Revoke access to this input?' })
    .getByRole('button', { name: 'Revoke access' })
    .click()
  await expect.element(screen.getByRole('button', { name: 'Issue a Key' })).toBeVisible()
})

test('disables and enables one connection from its row and preserves its Key', async () => {
  const backend = { ...segment, inputId: testId(71), inputName: 'Backend' }
  let listed = backend
  let disabledInput: string | undefined
  worker.use(
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json([segment, listed]),
    ),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesDisableUrl(':workspaceId', ':inputId'),
      ({ params }) => {
        disabledInput = params.inputId
        listed = { ...listed, enabled: false }
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesEnableUrl(':workspaceId', ':inputId'),
      ({ params }) => {
        expect(params.inputId).toBe(backend.inputId)
        listed = { ...listed, enabled: true }
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderPlatform('segment')
  const row = screen.getByRole('row', { name: /Backend/ })
  const sibling = screen.getByRole('row', { name: /Default/ })
  const actions = row.getByRole('button', { name: 'More actions' })
  const dialog = screen.getByRole('dialog', { name: 'Disable intake for this input?' })

  await expect.element(actions).toBeVisible()
  actions.element().focus()
  await userEvent.keyboard('{Enter}')
  await screen.getByRole('menuitem', { name: 'Disable intake' }).click()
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

test('archives and restores the same input and then issues a fresh Key', async () => {
  let listed = { ...segment, lastDeliveredAt: TIMESTAMPS.createdAt }
  worker.use(
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json([listed]),
    ),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesArchiveUrl(':workspaceId', ':inputId'),
      () => {
        listed = { ...listed, archivedAt: TIMESTAMPS.createdAt, keyPrefix: null, keyIssuedAt: null }
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.post<{ workspaceId: string; inputId: string }>(
      getSiteEventSourcesUnarchiveUrl(':workspaceId', ':inputId'),
      () => {
        listed = { ...listed, archivedAt: null }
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
  await screen
    .getByRole('dialog', { name: 'Archive this input?' })
    .getByRole('textbox', { name: /Type Default/ })
    .fill('Default')
  await expectAccessible()
  await screen
    .getByRole('dialog', { name: 'Archive this input?' })
    .getByRole('button', { name: 'Archive input' })
    .click()

  await expect.element(row).not.toBeInTheDocument()
  await screen.getByRole('switch', { name: 'Archived inputs' }).click()
  await row.getByRole('button', { name: 'Default' }).click()
  await expect
    .element(screen.getByRole('dialog', { name: 'Default' }).getByText('Archived', { exact: true }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('dialog', { name: 'Default' }).getByText(/^Last delivered/))
    .toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Issue a Key' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Restore input' }).click()
  await expect
    .element(
      screen.getByRole('dialog', { name: 'Default' }).getByText('Not connected', { exact: true }),
    )
    .toBeVisible()
  await expect.element(screen.getByRole('dialog', { name: 'Default' })).toBeVisible()
  await expect
    .element(screen.getByRole('dialog', { name: 'Default' }).getByText(/^Last delivered/))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Issue a Key' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_klmnopqrst34_fresh')
  await expectAccessible()
})

test('opens table rows with keyboard and pointer and keeps the setup guide in place', async () => {
  const backend = { ...segment, inputId: testId(71), inputName: 'Backend', enabled: false }
  worker.use(getSiteEventSourcesListMockHandler([segment, backend]))
  const { screen } = await renderPlatform('segment')

  const guide = screen.getByRole('heading', { name: 'Authentication' })
  await expect.element(screen.getByText('Last activity', { exact: true })).toBeVisible()
  await expect.element(guide).toBeVisible()
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  const first = screen.getByRole('button', { name: 'Default' })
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
  await screen.getByRole('button', { name: 'Backend' }).click()

  const settings = screen.getByRole('dialog', { name: 'Backend' })
  await expect
    .element(settings.getByText('Use a Key issued for Backend in the Authorization header.'))
    .toBeVisible()
  await expect
    .element(settings.getByRole('textbox', { name: 'Test authentication URL' }))
    .toHaveValue(`${window.location.origin}/sources/segment/test-auth`)
  await expect
    .element(settings.getByRole('textbox', { name: 'Test delivery URL' }))
    .toHaveValue(`${window.location.origin}/sources/segment/test`)
  await expect.element(settings.getByText('Key starting omes_klmnopqrst34')).toBeVisible()
  await expect
    .element(settings.getByRole('textbox', { name: /^Copy this Key now/ }))
    .not.toBeInTheDocument()
})

test.each([testId(99), testId(71)])(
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
    await expect.element(screen.getByRole('dialog', { name: 'Connection settings' })).toBeVisible()
    expect(writes).toEqual([])
  },
)

const PLATFORM = '/workspaces/101/settings/data-sources/platforms/segment'

const renderNewInput = async () =>
  renderWithRouter(<PlatformSourcePage />, {
    ...routeMount(Route, { workspaceId: '101', platform: 'segment' }),
    destinations: [{ route: newInputRoute, ui: <NewPlatformInputModal /> }],
    initialPath: `${PLATFORM}/inputs/new`,
  })

test('the address of a new input opens it over the platform, and closing returns', async () => {
  worker.use(getSiteEventSourcesListMockHandler([segment]))

  const { screen, router } = await renderNewInput()

  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByRole('textbox', { name: 'Input name' })).toHaveFocus()
  await expect.element(screen.getByText('Default')).toBeInTheDocument()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(PLATFORM)
  await expect
    .element(screen.getByRole('link', { name: 'Add connection' }))
    .toHaveAttribute('href', `${PLATFORM}/inputs/new`)
})

test('Back after the new Key is closed does not return to the sent form', async () => {
  let listed: SiteEventSourceResource[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteEventSourcesListUrl(':workspaceId'), () =>
      HttpResponse.json(listed),
    ),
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
  await screen.getByRole('link', { name: 'Add connection' }).click()
  expect(router.state.location.pathname).toBe(`${PLATFORM}/inputs/new`)
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await dialog.getByRole('textbox', { name: 'Input name' }).fill('Default')
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await expect.element(dialog.getByRole('textbox', { name: /^Copy this Key now/ })).toBeVisible()
  expect(router.state.location.href).not.toContain('secret')

  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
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

  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByText(/You do not have permission to add this/)).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('the dialog of a new input stays open while its write is pending', async () => {
  const gate = requestGate()
  worker.use(
    getSiteEventSourcesListMockHandler([]),
    http.post<{ workspaceId: string; platform: string }, SiteCreateEventSourceInput>(
      getSiteEventSourcesAddInputUrl(':workspaceId', ':platform'),
      async () => {
        await gate.hold()
        return HttpResponse.json(
          { key: 'omes_abcdefghij12_secret', resource: segment },
          { status: 201 },
        )
      },
    ),
  )
  const { screen, router } = await renderNewInput()
  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await dialog.getByRole('textbox', { name: 'Input name' }).fill('Default')
  await dialog.getByRole('button', { name: 'Add connection' }).click()
  await gate.received

  await userEvent.keyboard('{Escape}')

  await expect.element(dialog.getByRole('button', { name: 'Close' })).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(`${PLATFORM}/inputs/new`)
  gate.release()
  await expect.element(dialog.getByRole('textbox', { name: /^Copy this Key now/ })).toBeVisible()
})

test('a platform that takes no input says so in the dialog', async () => {
  worker.use(
    getSiteEventSourcesListMockHandler([]),
    getSiteConnectionsCatalogMockHandler([
      {
        ...sourceEntry('segment', 'Segment', 'https://example.com/segment'),
        canAddEventSourceInput: false,
        eventSourceSetup: 'guideOnly',
      },
    ]),
  )
  const { screen } = await renderNewInput()

  const dialog = screen.getByRole('dialog', { name: 'Add connection' })
  await expect.element(dialog.getByText('This Event source is unavailable.')).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
})
