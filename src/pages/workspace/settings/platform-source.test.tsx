import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteAttentionGet,
  handleSiteConnectionsCatalog,
  handleSiteEventSourcesIssueKey,
  handleSiteEventSourcesList,
  handleSiteEventSourcesRevokeKey,
  handleSiteEventSourcesUpdate,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type {
  SiteProviderCatalogEntry,
  SiteEventSourceResource,
} from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, TIMESTAMPS, workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { docsLink } from '../../../utils/docs.ts'
import { PlatformSourcePage } from './platform-source.tsx'

function sourceEntry(
  providerId: string,
  displayName: string,
  documentationUrl: string,
): SiteProviderCatalogEntry {
  return {
    providerId,
    logoHash: '',
    displayName,
    documentationUrl,
    description: '',
    categories: ['eventSources'],
    capabilities: ['eventSource'],
    accountSchema: '',
    smsSendSchema: '',
    maturity: 'stable',
    setup: 'eventSource',
    eventSourceAvailable: true,
  }
}

const renderPlatform = async (platform: string) =>
  renderWithRouter(<PlatformSourcePage />, routeMount(Route, { workspaceId: '101', platform }))

beforeEach(() => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions: ['event_sources:manage'] })] }),
    handleSiteAttentionGet({ body: { items: [] } }),
    handleSiteConnectionsCatalog({
      body: [
        sourceEntry('segment', 'Segment', docsLink('integration-segment')),
        sourceEntry('rudderstack', 'RudderStack', docsLink('integration-rudderstack')),
      ],
    }),
  )
})

const segment: SiteEventSourceResource = {
  id: testId(7),
  platform: 'segment',
  keyPrefix: 'abcdefghij12',
  keyIssuedAt: TIMESTAMPS.createdAt,
  serverOnly: false,
  lastDeliveredAt: null,
  createdAt: TIMESTAMPS.createdAt,
}

const disconnected: SiteEventSourceResource = { ...segment, keyPrefix: null, keyIssuedAt: null }

test('connects Segment and shows its URL and Key once', async () => {
  let listed: SiteEventSourceResource[] = []
  worker.use(
    handleSiteEventSourcesList(() => HttpResponse.json(listed)),
    handleSiteEventSourcesIssueKey(() => {
      listed = [segment]
      return HttpResponse.json(
        { key: 'omes_abcdefghij12_secret', resource: segment },
        { status: 201 },
      )
    }),
  )

  const { screen } = await renderPlatform('segment')

  await expect
    .element(screen.getByRole('link', { name: 'How to set up the webhook in Segment' }))
    .toHaveAttribute('href', docsLink('integration-segment'))
  await expect.element(screen.getByText('Connected', { exact: true })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Connect Segment' }).click()

  await expect.element(screen.getByText('Connected', { exact: true })).toBeInTheDocument()

  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_abcdefghij12_secret')
  await expect
    .element(screen.getByRole('textbox', { name: 'URL to paste into the platform' }))
    .toHaveValue(`${window.location.origin}/sources/segment`)
  await expect.element(screen.getByText('Key starting omes_abcdefghij12')).toBeInTheDocument()
  await expectAccessible()
})

test('the Key is not shown again on a fresh load', async () => {
  worker.use(handleSiteEventSourcesList({ body: [segment] }))

  const { screen } = await renderPlatform('segment')

  await expect.element(screen.getByText('Key starting omes_abcdefghij12')).toBeInTheDocument()
  await expect.element(screen.getByText(/^Copy this Key now/)).not.toBeInTheDocument()
})

test('regenerating asks first and then shows the new Key', async () => {
  worker.use(
    handleSiteEventSourcesList({ body: [segment] }),
    handleSiteEventSourcesIssueKey(() =>
      HttpResponse.json(
        { key: 'omes_klmnopqrst34_fresh', resource: { ...segment, keyPrefix: 'klmnopqrst34' } },
        { status: 201 },
      ),
    ),
  )

  const { screen } = await renderPlatform('segment')

  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Regenerate Key' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Regenerate Key' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this Key now/ }))
    .toHaveValue('omes_klmnopqrst34_fresh')
})

test('disconnecting asks first, revokes the Key and keeps the Event source and its declaration', async () => {
  let listed: SiteEventSourceResource = { ...segment, serverOnly: true }
  let revoked = false
  worker.use(
    handleSiteEventSourcesList(() => HttpResponse.json([listed])),
    handleSiteEventSourcesRevokeKey(() => {
      revoked = true
      listed = { ...disconnected, serverOnly: true }
      return new HttpResponse(null, { status: 204 })
    }),
  )

  const { screen } = await renderPlatform('segment')

  await screen.getByRole('button', { name: 'Source actions' }).click()
  await screen.getByRole('menuitem', { name: 'Disconnect' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Disconnect' }).click()

  await expect.element(screen.getByRole('button', { name: 'Connect Segment' })).toBeInTheDocument()
  expect(revoked).toBe(true)
  await expect.element(screen.getByText('Connected', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText(/^Key starting/)).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('switch', { name: /^Only server-side sources are connected/ }))
    .toBeChecked()
})

test('declares the Event source server-only and says what it means', async () => {
  let sent: unknown
  let listed = segment
  worker.use(
    handleSiteEventSourcesList(() => HttpResponse.json([listed])),
    handleSiteEventSourcesUpdate(async ({ request }) => {
      sent = await request.json()
      listed = { ...segment, serverOnly: true }
      return HttpResponse.json(listed)
    }),
  )

  const { screen } = await renderPlatform('segment')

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

  await expect.element(toggle).toBeChecked()
  expect(sent).toEqual({ serverOnly: true })
  await expectAccessible()
})

test('says when the platform last delivered, and that a connected one never has', async () => {
  worker.use(
    handleSiteEventSourcesList({
      body: [
        { ...disconnected, lastDeliveredAt: '2026-01-01T00:00:00Z' },
        { ...segment, id: testId(8), platform: 'rudderstack' },
      ],
    }),
  )

  const delivered = await renderPlatform('segment')
  await expect.element(delivered.screen.getByText(/^Last delivered .* ago$/)).toBeVisible()
  await delivered.screen.unmount()

  const { screen } = await renderPlatform('rudderstack')
  await expect.element(screen.getByText('Nothing delivered yet')).toBeVisible()
})

test('names the platform once, with the instructions of a discovered Event source', async () => {
  worker.use(
    handleSiteEventSourcesList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [
        {
          ...sourceEntry('example-cdp', 'Example CDP', ''),
          setupInstructions: 'Set the destination to the URL below.',
        },
      ],
    }),
  )

  const { screen } = await renderPlatform('example-cdp')

  await expect.element(screen.getByRole('heading', { name: 'Example CDP', level: 1 })).toBeVisible()
  await expect.element(screen.getByText('Example CDP', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Set the destination to the URL below.')).toBeVisible()
  await expect.element(screen.getByText('Not connected', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Connect Example CDP' })).toBeVisible()
  await expectAccessible()
})

test('a Member without the permission is told who manages the source', async () => {
  worker.use(handleSiteWorkspacesList({ body: [workspace({ permissions: [] })] }))

  const { screen } = await renderPlatform('segment')

  await expect.element(screen.getByRole('heading', { name: 'Segment', level: 1 })).toBeVisible()
  await expect
    .element(screen.getByText('An Owner or Admin can manage Event sources.'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Connect Segment' }))
    .not.toBeInTheDocument()
})

test('an unavailable executor preserves a connected Event source and its controls', async () => {
  worker.use(
    handleSiteEventSourcesList({
      body: [{ ...segment, serverOnly: true, lastDeliveredAt: TIMESTAMPS.createdAt }],
    }),
    handleSiteConnectionsCatalog({
      body: [
        {
          ...sourceEntry('segment', 'Segment', docsLink('integration-segment')),
          setup: 'executorUnavailable',
          eventSourceAvailable: false,
        },
      ],
    }),
  )

  const { screen } = await renderPlatform('segment')

  await expect.element(screen.getByText('Unavailable', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Connected', { exact: true })).not.toBeInTheDocument()
  await expect.element(screen.getByText('Key starting omes_abcdefghij12')).toBeVisible()
  await expect.element(screen.getByText(/^Last delivered .* ago$/)).toBeVisible()
  await expect
    .element(screen.getByRole('textbox', { name: 'URL to paste into the platform' }))
    .toHaveValue(`${window.location.origin}/sources/segment`)
  await expect
    .element(screen.getByRole('switch', { name: /^Only server-side sources are connected/ }))
    .toBeChecked()
  await screen.getByRole('button', { name: 'Source actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Disconnect' })).toBeEnabled()
  await expect.element(screen.getByRole('menuitem', { name: 'Regenerate Key' })).toBeEnabled()
})
