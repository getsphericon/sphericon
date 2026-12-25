import { expect, test } from 'vitest'

import { getSitePersonalTokensListMockHandler } from '../../../generated/site-orval/site-personal-tokens/site-personal-tokens.msw.ts'
import { getSiteTokensListMockHandler } from '../../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as backendRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/backend.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { docsLink } from '../../../utils/docs.ts'
import { ApiKeysPage } from './api-keys.tsx'
import { BackendSourcePage } from './backend-source.tsx'

const mount = {
  ...routeMount(backendRoute, { workspaceId: '101' }),
  destinations: [{ route: apiKeysRoute, ui: <ApiKeysPage /> }],
}

const SDKS = [
  { tab: 'Node', docs: 'sdk-node', call: 'eventsCreate' },
  { tab: 'Go', docs: 'sdk-go', call: 'EventsCreate' },
  { tab: 'Java', docs: 'sdk-java', call: 'client.events().post(body)' },
  { tab: 'C#', docs: 'sdk-csharp', call: 'client.Events.PostAsync' },
  { tab: 'Python', docs: 'sdk-python', call: 'client.events.post' },
  { tab: 'PHP', docs: 'sdk-php', call: '->events()->post($body)' },
  { tab: 'Ruby', docs: 'sdk-ruby', call: 'client.events.post(body)' },
] as const

test('a Member can read the scope and find API access above the SDK tabs', async () => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ role: 'member' })]),
    getSitePersonalTokensListMockHandler([]),
    getSiteTokensListMockHandler([]),
  )
  const { screen } = await renderWithRouter(<BackendSourcePage />, mount)

  await expect.element(screen.getByRole('heading', { name: 'Backend', level: 1 })).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Authentication' })).toBeVisible()
  await expect.element(screen.getByText('events:write', { exact: true })).toBeVisible()
  await Promise.all(
    SDKS.map(async ({ tab }) =>
      expect.element(screen.getByRole('tab', { name: tab })).toBeVisible(),
    ),
  )
  await expectAccessible()
  await screen.getByRole('link', { name: 'API access' }).click()
  await expect.element(screen.getByRole('heading', { name: 'API access' })).toBeVisible()
})

test.each(SDKS)('the $tab tab sends the setup event to this instance with the SDK', async (sdk) => {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ apiUrl: 'https://crm.example.com/api' })]),
  )
  const { screen } = await renderWithRouter(<BackendSourcePage />, mount)

  await screen.getByRole('tab', { name: sdk.tab }).click()
  const panel = screen.getByRole('tabpanel', { name: sdk.tab })
  await expect.element(panel.getByText(sdk.call, { exact: false }).first()).toBeVisible()
  await expect.element(panel.getByText(/setup\.test/).first()).toBeVisible()
  await expect.element(panel.getByText(/test-user/).first()).toBeVisible()
  await expect.element(panel).toMatchTextContent('https://crm.example.com/api')
  await expect
    .element(panel.getByRole('link', { name: `${sdk.tab} SDK documentation` }))
    .toHaveAttribute('href', docsLink(sdk.docs))
})
