import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SitePersonalTokenResource,
  SiteWorkspaceResource,
  SiteCreatePersonalTokenInput,
} from '../../generated/site-orval/models.ts'
import {
  getSitePersonalTokensListMockHandler,
  getSitePersonalTokensGrantableScopesMockHandler,
} from '../../generated/site-orval/site-personal-tokens/site-personal-tokens.msw.ts'
import {
  getSitePersonalTokensListUrl,
  getSitePersonalTokensCreateUrl,
  getSitePersonalTokensDeleteUrl,
} from '../../generated/site-orval/site-personal-tokens/site-personal-tokens.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { PersonalTokensSection } from './PersonalTokensSection.tsx'

const workspace: SiteWorkspaceResource = workspacePayload({
  postalAddress: null,
  role: 'member',
})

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

test('lists the personal tokens with whom each belongs to', async () => {
  worker.use(getSitePersonalTokensListMockHandler([token]))

  const { screen } = await renderWithRouter(<PersonalTokensSection workspace={workspace} />)

  await expect.element(screen.getByText('Import script')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Mary (mary@acme.test)')).toBeInTheDocument()
})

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

  const { screen } = await renderWithRouter(<PersonalTokensSection workspace={workspace} />)

  await expect.element(screen.getByText('No personal tokens')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Add personal token' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('Nightly sync')
  await dialog.getByRole('checkbox', { name: 'read' }).click()
  await expect.element(dialog.getByRole('checkbox', { name: 'webhooks' })).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Create personal token' }).click()

  await expect
    .element(screen.getByRole('textbox', { name: /^Copy this token now/ }))
    .toHaveValue('omtk_pt12_supersecret')
  await expectAccessible()
  await expect.element(screen.getByRole('cell', { name: 'Nightly sync' })).toBeInTheDocument()
  await expect.element(screen.getByText('1 scope')).toBeInTheDocument()
})

test('mints a token that lasts the days chosen', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSitePersonalTokensListMockHandler([]),
    getSitePersonalTokensGrantableScopesMockHandler(['contacts:read']),
    http.post<{ workspaceId: string }, SiteCreatePersonalTokenInput>(
      getSitePersonalTokensCreateUrl(':workspaceId'),
      recording(bodies, { token: 'omtk_pt12_supersecret', resource: token }, 201),
    ),
  )

  const { screen } = await renderWithRouter(<PersonalTokensSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'Add personal token' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('Nightly sync')
  await dialog.getByRole('combobox', { name: 'Expires' }).click()
  await screen.getByRole('option', { name: 'In 90 days' }).click()
  await dialog.getByRole('button', { name: 'Create personal token' }).click()

  await expect.poll(() => bodies).toEqual([{ name: 'Nightly sync', scopes: [], lifetimeDays: 90 }])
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

  const { screen } = await renderWithRouter(<PersonalTokensSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'Add personal token' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Token name/).fill('Nightly sync')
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

  const { screen } = await renderWithRouter(<PersonalTokensSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'Revoke Import script' }).click()
  await expect.element(screen.getByText('Revoke this personal token?')).toBeInTheDocument()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Type Import script to confirm').fill('Import script')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Revoke' }).click()

  await expect.element(screen.getByText('No personal tokens')).toBeInTheDocument()
  await expect.element(screen.getByText('Import script')).not.toBeInTheDocument()
})
