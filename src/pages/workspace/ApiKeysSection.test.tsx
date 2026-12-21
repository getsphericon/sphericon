import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteApiTokenResource,
  SiteCreateTokenInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteTokensListMockHandler,
  getSiteTokensCreateMockHandler,
} from '../../generated/site-orval/site-tokens/site-tokens.msw.ts'
import {
  getSiteTokensCreateUrl,
  getSiteTokensListUrl,
  getSiteTokensDeleteUrl,
} from '../../generated/site-orval/site-tokens/site-tokens.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ApiKeysSection } from './ApiKeysSection.tsx'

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

  const { screen } = await renderWithRouter(<ApiKeysSection workspaceId="101" canManage />)

  await screen.getByRole('button', { name: 'Add API token' }).click()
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

  const { screen } = await renderWithRouter(<ApiKeysSection workspaceId="101" canManage />)

  await screen.getByRole('button', { name: 'Add API token' }).click()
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

  const { screen } = await renderWithRouter(<ApiKeysSection workspaceId="101" canManage />)

  await screen.getByRole('button', { name: 'Add API token' }).click()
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
  const { screen } = await renderWithRouter(<ApiKeysSection workspaceId="101" canManage />)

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
  const { screen } = await renderWithRouter(<ApiKeysSection workspaceId="101" canManage />)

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
  const { screen } = await renderWithRouter(<ApiKeysSection workspaceId="101" canManage />)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Revoke' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Type CI to confirm').fill('CI')
  await dialog.getByRole('button', { name: 'Delete' }).click()

  await expect.element(screen.getByText(REVOKE_FAILED)).toBeInTheDocument()
})

test('closing the modal drops the one-time secret', async () => {
  worker.use(
    listTokens([]),
    getSiteTokensCreateMockHandler({ token: 'omtk_secret_value', resource: token }),
  )
  const { screen } = await renderWithRouter(<ApiKeysSection workspaceId="101" canManage />)

  await screen.getByRole('button', { name: 'Add API token' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('CI')
  await dialog.getByRole('button', { name: 'Create token' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this token now/ }))
    .toHaveValue('omtk_secret_value')

  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this token now/ }))
    .not.toBeInTheDocument()
})
