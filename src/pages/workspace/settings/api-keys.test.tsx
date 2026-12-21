import { expect, test } from 'vitest'

import {
  handleSiteMembershipsList,
  handleSitePersonalTokensList,
  handleSiteUserGetMe,
  handleSiteTokensList,
  handleSiteTokensUpdate,
  handleSiteWorkspacesList,
} from '../../../generated/site/msw.gen.ts'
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

test('shows the API tokens of the workspace and the personal tokens, each saying whose they are', async () => {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteTokensList({ body: [] }),
    handleSitePersonalTokensList({ body: [] }),
    handleSiteUserGetMe({
      body: {
        id: testId(10),
        name: 'Ann',
        email: 'ann@acme.com',
        emailVerified: true,
        timezone: null,
        regionalFormat: null,
        signupSurveyDue: false,
        createdAt: '2026-01-01T00:00:00Z',
      },
    }),
    handleSiteMembershipsList({
      body: [
        {
          id: testId(1),
          userId: testId(10),
          email: 'ann@acme.com',
          name: 'Ann',
          role: 'owner',
          source: 'creator',
          deactivatedAt: null,
          hasJoinLink: false,
          createdAt: '2026-01-01T00:00:00Z',
        },
      ],
    }),
  )

  const { screen } = await renderWithRouter(
    <ApiKeysPage />,
    routeMount(apiKeysRoute, { workspaceId: '101' }),
  )

  await expect
    .element(screen.getByRole('heading', { name: 'API access', level: 1 }))
    .toBeInTheDocument()
  await expectAccessible()
  // Two sections of equal weight, each with its header, its Add, and whose its tokens are and when
  // they end (ADR 0220).
  await expect
    .element(screen.getByRole('heading', { name: 'API tokens', level: 4 }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add API token' })).toBeInTheDocument()
  await expect.element(screen.getByText(/^The workspace's tokens/)).toBeVisible()
  await expect
    .element(screen.getByRole('heading', { name: 'Personal tokens', level: 4 }))
    .toBeInTheDocument()
  await expect.element(screen.getByText(/^Each member's own tokens/)).toBeVisible()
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
    handleSiteWorkspacesList({ body: [workspace] }),
    handleSiteTokensList({ body: [token] }),
    handleSitePersonalTokensList({ body: [] }),
    handleSiteTokensUpdate(recording(renamed, { ...token, name: 'Deploys' })),
  )

  const { screen } = await renderWithRouter(
    <ApiKeysPage />,
    routeMount(apiKeysRoute, { workspaceId: '101' }),
  )

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Rename' }).click()
  await screen.getByLabelText(/^Token name/).fill('Deploys')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => renamed).toEqual([{ name: 'Deploys' }])
})
