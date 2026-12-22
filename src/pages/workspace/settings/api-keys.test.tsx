import { http } from 'msw'
import { expect, test } from 'vitest'

import type { SiteUpdateTokenInput } from '../../../generated/site-orval/models.ts'
import { getSitePersonalTokensListMockHandler } from '../../../generated/site-orval/site-personal-tokens/site-personal-tokens.msw.ts'
import { getSiteTokensListMockHandler } from '../../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import { getSiteTokensUpdateUrl } from '../../../generated/site-orval/site-tokens/site-tokens.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../../test/payloads.ts'
import { recording } from '../../../test/recording.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { ApiKeysPage } from './api-keys.tsx'

const workspace = workspacePayload({
  postalAddress: null,
  permissions: ['tokens:manage' as const],
})

test('renames an API key from its row menu', async () => {
  const token = {
    id: testId(7),
    name: 'CI',
    prefix: 'omk_ab12',
    scopes: ['contacts:read' as const],
    createdAt: '2026-01-01T00:00:00Z',
    lastUsedAt: null,
    expiresAt: null,
    revokedAt: null,
  }
  const renamed: unknown[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteTokensListMockHandler([token]),
    getSitePersonalTokensListMockHandler([]),
    http.put<{ workspaceId: string; tokenId: string }, SiteUpdateTokenInput>(
      getSiteTokensUpdateUrl(':workspaceId', ':tokenId'),
      recording(renamed, { ...token, name: 'Deploys' }),
    ),
  )

  const { screen } = await renderWithRouter(
    <ApiKeysPage />,
    routeMount(apiKeysRoute, { workspaceId: '101' }),
  )

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Rename' }).click()
  await screen.getByLabelText(/^Token name/).fill('Deploys')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => renamed).toEqual([{ name: 'Deploys' }])
})
