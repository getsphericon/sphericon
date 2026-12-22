import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  Permission,
  SiteApiTokenResource,
  SiteCreateTokenInput,
} from '../../generated/site-orval/models.ts'
import { getSitePersonalTokensListMockHandler } from '../../generated/site-orval/site-personal-tokens/site-personal-tokens.msw.ts'
import {
  getSiteTokensListMockHandler,
  getSiteTokensCreateMockHandler,
} from '../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import {
  getSiteTokensCreateUrl,
  getSiteTokensListUrl,
  getSiteTokensDeleteUrl,
} from '../../generated/site-orval/site-tokens/site-tokens.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as apiKeysRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as newTokenRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys/api-tokens/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId, workspace } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NewApiTokenModal } from './ApiKeysSection.tsx'
import { ApiKeysPage } from './settings/api-keys.tsx'

const LIST = '/workspaces/101/settings/api-keys'
const NEW = `${LIST}/api-tokens/new`

async function renderTokens(permissions: Permission[] = ['tokens:manage'], initialPath = LIST) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions })]),
    getSitePersonalTokensListMockHandler([]),
  )
  return renderWithRouter(<ApiKeysPage />, {
    ...routeMount(apiKeysRoute, { workspaceId: '101' }),
    initialPath,
    destinations: [{ route: newTokenRoute, ui: <NewApiTokenModal /> }],
  })
}

test('creates a token and reveals the one-time secret', async () => {
  const token = {
    id: testId(2),
    name: 'CI',
    prefix: 'newprefix',
    scopes: ['contacts:read'],
    createdAt: '2026-06-01T00:00:00Z',
  }
  let listed: (typeof token)[] = []
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateTokenInput>(
      getSiteTokensCreateUrl(':workspaceId'),
      () => {
        listed = [token]
        return HttpResponse.json(
          { token: 'omtk_newprefix_supersecret', resource: token },
          { status: 201 },
        )
      },
    ),
    // GET list: empty before creation, the created token after.
    http.get<{ workspaceId: string }>(getSiteTokensListUrl(':workspaceId'), () =>
      HttpResponse.json(listed),
    ),
  )

  const { screen } = await renderTokens()

  await screen.getByRole('link', { name: 'Add API token' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('CI')
  await dialog.getByRole('button', { name: 'Create token' }).click()

  // The full secret is shown once.
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this token now/ }))
    .toHaveValue('omtk_newprefix_supersecret')
  await expectAccessible()
})

test('a plain member who is forbidden to create a token sees why', async () => {
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateTokenInput>(
      getSiteTokensCreateUrl(':workspaceId'),
      () =>
        siteRefusal(403, {
          fields: {},
          form: 'your role in this workspace does not allow managing API tokens',
        }),
    ),
    getSiteTokensListMockHandler([]),
  )

  const { screen } = await renderTokens()

  await screen.getByRole('link', { name: 'Add API token' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('CI')
  await dialog.getByRole('button', { name: 'Create token' }).click()

  await expect
    .element(screen.getByText('your role in this workspace does not allow managing API tokens'))
    .toBeInTheDocument()
})

// A refusal of the scopes shows under the scope list, not as a toast: the form keeps it.
test('a refused scope shows its message under the scopes', async () => {
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateTokenInput>(
      getSiteTokensCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { scopes: 'unknown scope contacts:launch' } }),
    ),
    getSiteTokensListMockHandler([]),
  )

  const { screen } = await renderTokens()

  await screen.getByRole('link', { name: 'Add API token' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('CI')
  await dialog.getByRole('button', { name: 'Create token' }).click()

  await expect.element(dialog.getByText('unknown scope contacts:launch')).toBeVisible()
  await expect.element(screen.getByText('Failed to create token')).not.toBeInTheDocument()
})

const REVOKE_FAILED = 'Failed to revoke token'

const token: SiteApiTokenResource = {
  lastUsedAt: null,
  expiresAt: null,
  revokedAt: null,
  id: testId(2),
  name: 'CI',
  prefix: 'newprefix',
  scopes: ['contacts:read'],
  createdAt: '2026-06-01T00:00:00Z',
}

const listTokens = (items: SiteApiTokenResource[]) => getSiteTokensListMockHandler(items)

test('revokes a token after confirmation', async () => {
  let revoked = false
  worker.use(
    listTokens([token]),
    http.delete<{ workspaceId: string; tokenId: string }>(
      getSiteTokensDeleteUrl(':workspaceId', ':tokenId'),
      () => {
        revoked = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderTokens()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke' }).click()
  await expect.element(screen.getByText('Revoke token?')).toBeInTheDocument()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByRole('button', { name: 'Delete' })).toBeDisabled()
  await expectAccessible()
  await dialog.getByLabelText('Type CI to confirm').fill('CI')
  await dialog.getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => revoked).toBe(true)
})

test('a revoked token is marked as revoked and offers no revoke button', async () => {
  worker.use(listTokens([{ ...token, revokedAt: '2026-06-02T00:00:00Z' }]))
  const { screen } = await renderTokens()

  await expect.element(screen.getByText('Revoked')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Revoke' })).not.toBeInTheDocument()
})

test('a failed revoke shows the error toast', async () => {
  worker.use(
    listTokens([token]),
    http.delete<{ workspaceId: string; tokenId: string }>(
      getSiteTokensDeleteUrl(':workspaceId', ':tokenId'),
      () => siteRefusal(500, { fields: {}, form: 'boom' }),
    ),
  )
  const { screen } = await renderTokens()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Type CI to confirm').fill('CI')
  await dialog.getByRole('button', { name: 'Delete' }).click()

  await expect.element(screen.getByText(REVOKE_FAILED)).toBeInTheDocument()
})

test('Add leads to the address of a new API token, and closing returns to the page', async () => {
  worker.use(listTokens([]))
  const { screen, router } = await renderTokens()

  const add = screen.getByRole('link', { name: 'Add API token' })
  await expect.element(add).toHaveAttribute('href', NEW)
  await add.click()
  const dialog = screen.getByRole('dialog', { name: 'Create token' })
  await expect.element(dialog).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)

  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
})

test('the address opens an empty form of a new API token', async () => {
  worker.use(listTokens([]))
  const { screen } = await renderTokens(['tokens:manage'], NEW)

  const dialog = screen.getByRole('dialog', { name: 'Create token' })
  await expect.element(dialog.getByLabelText(/^Token name/)).toHaveValue('')
  await expectAccessible()
})

test('tells a member without the permission so at the address of a new API token', async () => {
  worker.use(listTokens([]))
  const { screen } = await renderTokens([], NEW)

  const dialog = screen.getByRole('dialog', { name: 'Create token' })
  await expect
    .element(dialog.getByText('An Owner or Admin of this Workspace can give it', { exact: false }))
    .toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
})

test('keeps the secret out of the address and the history, and Back does not return to it', async () => {
  worker.use(
    listTokens([]),
    getSiteTokensCreateMockHandler({ token: 'omtk_secret_value', resource: token }),
  )
  const { screen, router } = await renderTokens()

  await screen.getByRole('link', { name: 'Add API token' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('CI')
  await dialog.getByRole('button', { name: 'Create token' }).click()
  const secret = screen.getByRole('textbox', { name: /^Copy this token now/ })
  await expect.element(secret).toHaveValue('omtk_secret_value')
  expect(router.state.location.href).toBe(NEW)
  expect(JSON.stringify(router.state.location.state)).not.toContain('omtk_secret_value')

  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect.element(secret).not.toBeInTheDocument()
  router.history.back()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

test('the empty list offers Add API token at its address, under the header one', async () => {
  worker.use(listTokens([]))
  const { screen } = await renderTokens()
  await expect.element(screen.getByText('No API tokens yet')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add API token' })
  await expect.element(links.last()).toHaveAttribute('href', NEW)
  expect(links.first().element()).not.toBe(links.last().element())
})

test('the empty list offers no Add to who has none in the header', async () => {
  worker.use(listTokens([]))
  const { screen } = await renderTokens([])
  await expect.element(screen.getByText('No API tokens yet')).toBeVisible()

  await expect.element(screen.getByRole('link', { name: 'Add API token' })).not.toBeInTheDocument()
})

test('the dialog stays open while the write is pending, so the secret is not lost', async () => {
  worker.use(listTokens([]))
  const gate = requestGate()
  worker.use(
    http.post(getSiteTokensCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json({ token: 'omtk_secret_value', resource: token }, { status: 201 })
    }),
  )
  const { screen, router } = await renderTokens(['tokens:manage'], NEW)
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('CI')
  await dialog.getByRole('button', { name: 'Create token' }).click()
  await gate.received

  await userEvent.keyboard('{Escape}')

  await expect.element(dialog.getByRole('button', { name: 'Close' })).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(NEW)
  gate.release()
  await expect
    .element(dialog.getByRole('textbox', { name: /^Copy this token now/ }))
    .toHaveValue('omtk_secret_value')
})
