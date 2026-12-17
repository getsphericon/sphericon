import { expect, test } from 'vitest'

import {
  handleSiteConnectionsCatalog,
  handleSiteEventSourcesList,
  handleSiteWorkspacesGet,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import { Route as sourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking/sources.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { EventSourcesPage } from './event-sources.tsx'

const SOURCES_ROUTE = routeMount(sourcesRoute, { workspaceId: '101' })

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
})

function serveWorkspace(served: SiteWorkspaceResource = workspace) {
  worker.use(
    handleSiteWorkspacesList({ body: [served] }),
    handleSiteWorkspacesGet({ body: served }),
  )
}

test('the customer data platforms are offered with event_sources:manage', async () => {
  serveWorkspace({ ...workspace, permissions: ['event_sources:manage'] })
  worker.use(
    handleSiteEventSourcesList({ body: [] }),
    handleSiteConnectionsCatalog({
      body: [
        {
          providerId: 'example-cdp',
          logoHash: '',
          displayName: 'Example CDP',
          description: '',
          documentationUrl: '',
          maturity: 'stable',
          categories: ['eventSources'],
          capabilities: ['eventSource'],
          setup: 'eventSource',
          accountSchema: '',
          smsSendSchema: '',
        },
      ],
    }),
  )

  const { screen } = await renderWithRouter(<EventSourcesPage />, SOURCES_ROUTE)

  await expect
    .element(screen.getByRole('heading', { name: 'Customer data platforms' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('button', { name: 'Connect Example CDP' }))
    .toBeInTheDocument()
  await expectAccessible()
})

test('a member sees the SDKs and not the customer data platforms', async () => {
  serveWorkspace({ ...workspace, permissions: [] })

  const { screen } = await renderWithRouter(<EventSourcesPage />, SOURCES_ROUTE)

  await expect
    .element(screen.getByRole('heading', { name: 'Send events from your code' }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Python' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('heading', { name: 'Customer data platforms' }))
    .not.toBeInTheDocument()
})
