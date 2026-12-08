import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page } from 'vitest/browser'

import {
  handleSitePersonalTokensCreate,
  handleSitePersonalTokensDelete,
  handleSitePersonalTokensGrantableScopes,
  handleSitePersonalTokensList,
} from '../../generated/site/msw.gen.ts'
import type {
  SitePersonalTokenResource,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { zPersonalScope } from '../../generated/site/zod.gen.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId, workspace as workspacePayload } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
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
  worker.use(handleSitePersonalTokensList({ body: [token] }))

  const { screen } = await renderWithRouter(<PersonalTokensSection workspace={workspace} />)

  await expect.element(screen.getByText('Import script')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Mary (mary@acme.test)')).toBeInTheDocument()
})

test('keeps Create personal token in view when all scopes load in a short window', async () => {
  worker.use(
    handleSitePersonalTokensList({ body: [] }),
    handleSitePersonalTokensGrantableScopes({ body: zPersonalScope.options }),
  )
  await page.viewport(844, 390)
  const { screen } = await renderWithRouter(<PersonalTokensSection workspace={workspace} />)

  await screen.getByRole('button', { name: 'Add personal token' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByRole('checkbox', { name: 'contacts' })).toBeInTheDocument()
  await expect
    .element(dialog.getByRole('button', { name: 'Create personal token' }))
    .toBeInViewport({
      ratio: 1,
    })
})

// The stubs below stand in for the server: the list answers what was minted or revoked since, so
// each test reads the outcome off the page.

test('mints a token with only the scopes the role may grant, reveals its secret once and lists it', async () => {
  let listed: SitePersonalTokenResource[] = []
  worker.use(
    handleSitePersonalTokensList(() => HttpResponse.json(listed)),
    handleSitePersonalTokensGrantableScopes({ body: ['contacts:read', 'contacts:write'] }),
    handleSitePersonalTokensCreate(async ({ request }) => {
      const input = await request.json()
      const minted = { ...token, name: input.name, scopes: input.scopes }
      listed = [minted]
      return HttpResponse.json(
        { token: 'omtk_pt12_supersecret', resource: minted },
        { status: 201 },
      )
    }),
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
    handleSitePersonalTokensList({ body: [] }),
    handleSitePersonalTokensGrantableScopes({ body: ['contacts:read'] }),
    handleSitePersonalTokensCreate(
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
    handleSitePersonalTokensList({ body: [] }),
    handleSitePersonalTokensGrantableScopes({ body: ['contacts:read'] }),
    handleSitePersonalTokensCreate(() =>
      problem(422, { errors: { scopes: ['unknown scope contacts:launch'] } }),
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
    handleSitePersonalTokensList(() => HttpResponse.json(listed)),
    handleSitePersonalTokensDelete(() => {
      listed = []
      return new HttpResponse(null, { status: 204 })
    }),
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
