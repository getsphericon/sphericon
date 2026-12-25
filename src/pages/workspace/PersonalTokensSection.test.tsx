import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  SitePersonalTokenResource,
  SiteWorkspaceResource,
  SiteCreatePersonalTokenInput,
} from '../../generated/site-orval/models.ts'
import { getSitePasskeysListMockHandler } from '../../generated/site-orval/site-passkeys/site-passkeys.msw.ts'
import {
  getSitePersonalTokensListMockHandler,
  getSitePersonalTokensGrantableScopesMockHandler,
} from '../../generated/site-orval/site-personal-tokens/site-personal-tokens.msw.ts'
import {
  getSitePersonalTokensListUrl,
  getSitePersonalTokensCreateUrl,
  getSitePersonalTokensDeleteUrl,
} from '../../generated/site-orval/site-personal-tokens/site-personal-tokens.ts'
import { getSiteTokensListMockHandler } from '../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import { getSiteUserCredentialsDeleteUrl } from '../../generated/site-orval/site-user-credentials/site-user-credentials.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as apiKeysRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as newTokenRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys/personal-tokens/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NewPersonalTokenModal } from './PersonalTokensSection.tsx'
import { ApiKeysPage } from './settings/api-keys.tsx'

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
  role: 'member',
  permissions: [],
})

const LIST = '/workspaces/101/settings/api-keys'
const NEW = `${LIST}/personal-tokens/new`

async function renderTokens(initialPath = LIST) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteTokensListMockHandler([]),
    getSitePasskeysListMockHandler({
      items: [],
      available: true,
      passwordSet: true,
      identityProofFresh: false,
    }),
  )
  return renderWithRouter(<ApiKeysPage />, {
    ...routeMount(apiKeysRoute, { workspaceId: '101' }),
    initialPath,
    destinations: [{ route: newTokenRoute, ui: <NewPersonalTokenModal /> }],
  })
}

const token: SitePersonalTokenResource = {
  expiresAt: null,
  id: testId(9),
  name: 'Import script',
  prefix: 'omk_pt12',
  scopes: ['contacts:read'],
  userId: testId(3),
  userName: 'Mary',
  userEmail: 'mary@acme.test',
  createdAt: '2026-06-01T00:00:00Z',
}

// The stubs below stand in for the server: the list answers what was minted or revoked since, so
// each test reads the outcome off the page.

test('mints a token with only the scopes the role may grant, reveals its secret once and lists it', async () => {
  let listed: SitePersonalTokenResource[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSitePersonalTokensListUrl(':workspaceId'), () =>
      HttpResponse.json(listed),
    ),
    getSitePersonalTokensGrantableScopesMockHandler(['contacts:read', 'contacts:write']),
    http.post<{ workspaceId: string }, SiteCreatePersonalTokenInput>(
      getSitePersonalTokensCreateUrl(':workspaceId'),
      async ({ request }) => {
        const input = await request.json()
        const minted = { ...token, name: input.name, scopes: input.scopes }
        listed = [minted]
        return HttpResponse.json(
          { token: 'omtk_pt12_supersecret', resource: minted },
          { status: 201 },
        )
      },
    ),
  )

  const { screen } = await renderTokens()

  await expect.element(screen.getByText('No personal tokens')).toBeInTheDocument()
  await screen.getByRole('link', { name: 'Add personal token' }).first().click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('Nightly sync')
  await dialog.getByRole('checkbox', { name: 'read' }).click()
  await expect.element(dialog.getByRole('checkbox', { name: 'webhooks' })).not.toBeInTheDocument()
  await expectAccessible()
  await dialog.getByLabelText(/^Current password/).fill('secret-password')
  await dialog.getByRole('button', { name: 'Create personal token' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this token now/ }))
    .toHaveValue('omtk_pt12_supersecret')
  await expectAccessible()
  await expect.element(screen.getByRole('cell', { name: 'Nightly sync' })).toBeInTheDocument()
  await expect.element(screen.getByText('1 scope')).toBeInTheDocument()
})

test('mints a token that lasts a year unless other days are chosen', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSitePersonalTokensListMockHandler([]),
    getSitePersonalTokensGrantableScopesMockHandler(['contacts:read']),
    http.post<{ workspaceId: string }, SiteCreatePersonalTokenInput>(
      getSitePersonalTokensCreateUrl(':workspaceId'),
      recording(bodies, { token: 'omtk_pt12_supersecret', resource: token }, 201),
    ),
  )

  const { screen } = await renderTokens()

  await screen.getByRole('link', { name: 'Add personal token' }).first().click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('Nightly sync')
  const expires = dialog.getByRole('radiogroup', { name: 'Expires' })
  await expect.element(expires.getByRole('radio', { name: 'In 365 days' })).toBeChecked()
  await expectAccessible()
  await expires.getByRole('radio', { name: 'In 90 days' }).click()
  await dialog.getByLabelText(/^Current password/).fill('secret-password')
  await dialog.getByRole('button', { name: 'Create personal token' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      { name: 'Nightly sync', scopes: [], lifetimeDays: 90, currentPassword: 'secret-password' },
    ])
})

// A refusal of the scopes shows under the scope list, not as a toast: the form keeps it.
test('a refused scope shows its message under the scopes', async () => {
  worker.use(
    getSitePersonalTokensListMockHandler([]),
    getSitePersonalTokensGrantableScopesMockHandler(['contacts:read']),
    http.post<{ workspaceId: string }, SiteCreatePersonalTokenInput>(
      getSitePersonalTokensCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { scopes: 'unknown scope contacts:launch' } }),
    ),
  )

  const { screen } = await renderTokens()

  await screen.getByRole('link', { name: 'Add personal token' }).first().click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('Nightly sync')
  await dialog.getByLabelText(/^Current password/).fill('secret-password')
  await dialog.getByRole('button', { name: 'Create personal token' }).click()

  await expect.element(dialog.getByText('unknown scope contacts:launch')).toBeVisible()
  await expect
    .element(screen.getByText('Failed to create the personal token'))
    .not.toBeInTheDocument()
})

test('revokes a token after confirmation', async () => {
  let listed = [token]
  worker.use(
    http.get<{ workspaceId: string }>(getSitePersonalTokensListUrl(':workspaceId'), () =>
      HttpResponse.json(listed),
    ),
    http.delete<{ workspaceId: string; personalTokenId: string }>(
      getSitePersonalTokensDeleteUrl(':workspaceId', ':personalTokenId'),
      () => {
        listed = []
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderTokens()

  await expect.element(screen.getByText('Mary (mary@acme.test)')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Revoke Import script' }).click()
  await expect.element(screen.getByText('Revoke personal token')).toBeInTheDocument()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Type Import script to confirm').fill('Import script')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Revoke' }).click()

  await expect.element(screen.getByText('No personal tokens')).toBeInTheDocument()
  await expect.element(screen.getByText('Import script')).not.toBeInTheDocument()
})

test('the dialog stays open while the write is pending, so the secret is not lost', async () => {
  worker.use(
    getSitePersonalTokensListMockHandler([]),
    getSitePersonalTokensGrantableScopesMockHandler(['contacts:read']),
  )
  const gate = requestGate()
  worker.use(
    http.post(getSitePersonalTokensCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json({ token: 'omtk_secret_value', resource: token }, { status: 201 })
    }),
  )
  const { screen, router } = await renderTokens(NEW)
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('CI')
  await dialog.getByLabelText(/^Current password/).fill('secret-password')
  await dialog.getByRole('button', { name: 'Create personal token' }).click()
  await gate.received

  await userEvent.keyboard('{Escape}')

  await expect.element(dialog.getByRole('button', { name: 'Close' })).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(NEW)
  gate.release()
  await expect
    .element(dialog.getByRole('textbox', { name: /^Copy this token now/ }))
    .toHaveValue('omtk_secret_value')
})

test('revokes all tokens and connections after confirmation', async () => {
  let listed = [token]
  worker.use(
    http.get<{ workspaceId: string }>(getSitePersonalTokensListUrl(':workspaceId'), () =>
      HttpResponse.json(listed),
    ),
    http.delete(getSiteUserCredentialsDeleteUrl(), () => {
      listed = []
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen } = await renderTokens()

  await expect.element(screen.getByRole('cell', { name: 'Import script' })).toBeVisible()
  await screen.getByRole('button', { name: 'Revoke all of mine' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Revoke all of mine' }).click()

  await expect.element(screen.getByText('No personal tokens')).toBeInTheDocument()
})
