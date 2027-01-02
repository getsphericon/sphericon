import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type { Permission, SiteApiTokenResource } from '../../generated/site-orval/models.ts'
import { getSitePersonalTokensListMockHandler } from '../../generated/site-orval/site-personal-tokens/site-personal-tokens.msw.ts'
import {
  getSiteTokensListMockHandler,
  getSiteTokensCreateMockHandler,
} from '../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import {
  getSiteTokensCreateUrl,
  getSiteTokensDeleteUrl,
} from '../../generated/site-orval/site-tokens/site-tokens.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as apiKeysRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as newTokenRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys/api-tokens/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId, workspace } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, routePath } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { NewApiTokenModal } from './ApiKeysSection.tsx'
import { ApiKeysPage } from './settings/api-keys.tsx'

const LIST = routePath(apiKeysRoute, { workspaceId: '101' })
const NEW = routePath(newTokenRoute, { workspaceId: '101' })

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

// Opens the dialog from the header's link and submits it with the name CI.
async function createToken(screen: Awaited<ReturnType<typeof renderTokens>>['screen']) {
  await screen.getByRole('link', { name: 'Add API token' }).first().click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('CI')
  await dialog.getByRole('button', { name: 'Create token' }).click()
  return dialog
}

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

test('revokes a token after confirmation', async () => {
  let revoked = false
  worker.use(
    getSiteTokensListMockHandler([token]),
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
  await expect.element(screen.getByText('Revoke API token')).toBeInTheDocument()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByRole('button', { name: 'Revoke' })).toBeDisabled()
  await expectAccessible()
  await dialog.getByLabelText('Type CI to confirm').fill('CI')
  await dialog.getByRole('button', { name: 'Revoke' }).click()

  await expect.poll(() => revoked).toBe(true)
})

test('keeps the secret out of the address and the history, and Back does not return to it', async () => {
  worker.use(
    getSiteTokensListMockHandler([]),
    getSiteTokensCreateMockHandler({ token: 'omtk_secret_value', resource: token }),
  )
  const { screen, router } = await renderTokens()

  const dialog = await createToken(screen)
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

test('the dialog stays open while the write is pending, so the secret is not lost', async () => {
  worker.use(getSiteTokensListMockHandler([]))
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
