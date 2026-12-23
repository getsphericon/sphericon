import { expect, test } from 'vitest'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import type { SiteIntegrationResource } from '../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogMockHandler } from '../../generated/site-orval/site-connections/site-connections.msw.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { genericSender, madeUpProvider } from '../../test/sendingProviders.ts'
import { worker } from '../../test/worker.ts'
import { ProviderIssueStatus, ProviderIssuesModal } from './ProviderIssues.tsx'

const WORKSPACE = '1'

function sender(hold: SiteIntegrationResource['connectionHold']) {
  return genericSender(
    1,
    { providerId: madeUpProvider.providerId, address: 'news@example.com' },
    { connectionHold: hold },
  )
}

async function renderIssues(record: SiteIntegrationResource) {
  worker.use(getSiteConnectionsCatalogMockHandler([madeUpProvider]))
  const { screen } = await renderWithRouter(
    <QueryBoundary fallback={null} errorTitle="Failed to load">
      <ProviderIssueStatus workspaceId={WORKSPACE} record={record} onOpen={() => undefined} />
      <ProviderIssuesModal
        workspaceId={WORKSPACE}
        record={record}
        canManage={false}
        onClose={() => undefined}
      />
    </QueryBoundary>,
  )
  return screen
}

test('a sender of a Provider with no Connection says so and links to the Provider', async () => {
  const screen = await renderIssues(sender('no_connection'))

  await expect.element(screen.getByRole('button', { name: 'No connection' })).toBeVisible()
  await expect
    .element(screen.getByText(/has no connection, and its provider is not a built-in one/))
    .toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open the provider' })).toBeVisible()
})

test('a sender held by its Connection gives the reason the provider stopped it', async () => {
  const screen = await renderIssues(sender('provider_stopped'))

  await expect.element(screen.getByRole('button', { name: 'Held by its connection' })).toBeVisible()
  await expect
    .element(screen.getByText(/Your email provider has stopped sending from the connection/))
    .toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Open the connection' })).toBeVisible()
})
