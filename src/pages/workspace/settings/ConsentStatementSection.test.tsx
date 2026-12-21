import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { ConsentStatementSection } from '../../../components/workspace-settings/ConsentStatementSection.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { getSiteWorkspacesCreateConsentStatementUrl } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { worker } from '../../../test/worker.ts'

const workspace = (over: Partial<SiteWorkspaceResource> = {}): SiteWorkspaceResource =>
  workspacePayload({
    id: '1',
    permissions: ['workspace:update'],
    role: 'admin',
    consentStatementRequired: true,
    ...over,
  })

test('an admin states it after a confirmation that says what is affirmed', async () => {
  const sent: string[] = []
  worker.use(
    getSiteWorkspacesListMockHandler([workspace()]),
    http.post<{ workspaceId: string }>(
      getSiteWorkspacesCreateConsentStatementUrl(':workspaceId'),
      ({ params }) => {
        sent.push(params.workspaceId)
        return HttpResponse.json({ statedAt: '2026-03-01T00:00:00Z', statedBy: null })
      },
    ),
  )

  const { screen } = await renderWithRouter(<ConsentStatementSection workspace={workspace()} />)

  await expect.element(screen.getByText(/Not stated yet/)).toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('button', { name: 'State that the list agreed' }).click()
  await expect
    .element(screen.getByText(/agreed to receive its marketing. It is stated once/))
    .toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'State' }).click()

  await expect.poll(() => sent).toEqual(['1'])
})

test('a member is told who can state it', async () => {
  const member = workspace({ permissions: [], role: 'member' })
  worker.use(getSiteWorkspacesListMockHandler([member]))

  const { screen } = await renderWithRouter(<ConsentStatementSection workspace={member} />)

  await expect.element(screen.getByText(/Only an owner or admin/)).toBeInTheDocument()
  await expect.element(screen.getByRole('button')).not.toBeInTheDocument()
})

test('a stated Workspace shows who stated it and when, and offers nothing', async () => {
  const stated = workspace({
    consentStatementRequired: false,
    consentStatement: { statedAt: '2026-03-01T10:00:00Z', statedBy: 'owner@acme.test' },
  })
  worker.use(getSiteWorkspacesListMockHandler([stated]))

  const { screen } = await renderWithRouter(<ConsentStatementSection workspace={stated} />)

  await expect.element(screen.getByText(/Stated by owner@acme.test on/)).toBeInTheDocument()
  await expect.element(screen.getByRole('button')).not.toBeInTheDocument()
})
