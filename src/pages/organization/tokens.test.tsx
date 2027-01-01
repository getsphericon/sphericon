import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteCreateOrganizationTokenInput,
  SiteOrganizationAgentConnectionResource,
  SiteOrganizationTokenResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationAgentConnectionsListUrl,
  getSiteOrganizationAgentConnectionsRevokeUrl,
  getSiteOrganizationTokensCreateUrl,
  getSiteOrganizationTokensListUrl,
  getSiteOrganizationTokensRevokeUrl,
} from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { Route as tokensRoute } from '../../routes/organizations/$organizationId/tokens.tsx'
import { Route as newRoute } from '../../routes/organizations/$organizationId/tokens/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteUser } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { NewOrganizationTokenModal, OrganizationTokensPage } from './tokens.tsx'

const TOKENS = {
  ...routeMount(tokensRoute, { organizationId: '10' }),
  destinations: [{ route: newRoute, ui: <NewOrganizationTokenModal /> }],
}

const provisioning: SiteOrganizationTokenResource = {
  id: '7',
  name: 'provisioning',
  prefix: 'omot_abcdef',
  scopes: ['workspaces:read'],
  lastUsedAt: null,
  expiresAt: null,
  revokedAt: null,
  createdAt: '2026-01-01T00:00:00Z',
}

let stored: SiteOrganizationTokenResource[]

const assistant: SiteOrganizationAgentConnectionResource = {
  id: '9',
  name: 'Assistant',
  userId: '1',
  userName: 'Ann',
  userEmail: 'ann@example.com',
  createdAt: '2026-01-01T00:00:00Z',
}

let connected: SiteOrganizationAgentConnectionResource[]

beforeEach(() => {
  stored = [provisioning]
  connected = []
  worker.use(
    getSiteUserGetMeMockHandler(
      siteUser({
        organizations: [
          {
            id: '10',
            name: 'Acme Group',
            role: 'owner',
            accountLinkAvailable: false,
            deletionAvailable: false,
          },
        ],
      }),
    ),
    http.get(getSiteOrganizationTokensListUrl(':organizationId'), () => HttpResponse.json(stored)),
    http.get(getSiteOrganizationAgentConnectionsListUrl(':organizationId'), () =>
      HttpResponse.json(connected),
    ),
  )
})

test('makes a token with its scopes and shows the secret once', async () => {
  const sent: SiteCreateOrganizationTokenInput[] = []
  worker.use(
    http.post<never, SiteCreateOrganizationTokenInput>(
      getSiteOrganizationTokensCreateUrl(':organizationId'),
      async ({ request }) => {
        sent.push(await request.json())
        const made = { ...provisioning, id: '8', name: 'deploy' }
        stored = [...stored, made]
        return HttpResponse.json({ token: 'omot_secret', resource: made }, { status: 201 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<OrganizationTokensPage />, TOKENS)
  await expect.element(screen.getByRole('cell', { name: 'provisioning' })).toBeVisible()
  await expect.element(screen.getByRole('textbox', { name: 'Organization ID' })).toHaveValue('10')
  await expectAccessible()

  await screen.getByRole('link', { name: 'Add token' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox', { name: 'Token name' }).fill('deploy')
  // Each resource has its own `write`: the first is the workspaces'.
  await dialog.getByRole('checkbox', { name: 'write' }).first().click()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Create token' }).click()

  await expect.element(dialog.getByRole('textbox')).toHaveValue('omot_secret')
  await expectAccessible()
  expect(sent).toEqual([{ name: 'deploy', scopes: ['workspaces:write'], expiresAt: null }])
})

test('revokes a token once its name is typed', async () => {
  worker.use(
    http.delete(getSiteOrganizationTokensRevokeUrl(':organizationId', ':tokenId'), () => {
      stored = [{ ...provisioning, revokedAt: '2026-02-01T00:00:00Z' }]
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen } = await renderWithRouter(<OrganizationTokensPage />, TOKENS)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox').fill('provisioning')
  await dialog.getByRole('button', { name: 'Revoke' }).click()

  await expect.element(screen.getByText('Revoked')).toBeVisible()
})

test('disconnects a connected agent once its name is typed', async () => {
  connected = [assistant]
  worker.use(
    http.delete(
      getSiteOrganizationAgentConnectionsRevokeUrl(':organizationId', ':agentConnectionId'),
      () => {
        connected = []
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderWithRouter(<OrganizationTokensPage />, TOKENS)
  await expect.element(screen.getByRole('cell', { name: 'Ann (ann@example.com)' })).toBeVisible()
  await expectAccessible()

  // The tokens' rows come first.
  await screen.getByRole('button', { name: 'More actions' }).last().click()
  await screen.getByRole('menuitem', { name: 'Disconnect' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox').fill('Assistant')
  await dialog.getByRole('button', { name: 'Disconnect' }).click()

  await expect.element(screen.getByText('No agents are connected')).toBeVisible()
})
