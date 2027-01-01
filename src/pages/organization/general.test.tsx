import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteOrganizationDeletion,
  SiteOrganizationResource,
} from '../../generated/site-orval/models.ts'
import { getSiteOrganizationsPreviewDeletionMockHandler } from '../../generated/site-orval/site-organizations/site-organizations.msw.ts'
import {
  getSiteOrganizationsDeleteUrl,
  getSiteOrganizationsGetUrl,
} from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteUser } from '../../test/payloads.ts'
import { appShell, renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { settingOf } from '../../test/settings.ts'
import { worker } from '../../test/worker.ts'
import { DeleteOrganization } from './DeleteOrganization.tsx'

const GENERAL = '/organizations/10/general'

const owner = (name: string, deletionAvailable = false) =>
  siteUser({
    organizations: [
      { id: '10', name, role: 'owner', accountLinkAvailable: false, deletionAvailable },
    ],
  })

// The server keeps the name, which the User's own answer lists too.
let stored: SiteOrganizationResource

beforeEach(() => {
  stored = { id: '10', name: 'Acme Group', revision: 1 }
  worker.use(
    ...appShell(),
    http.get(getSiteOrganizationsGetUrl(':organizationId'), () => HttpResponse.json(stored)),
    getSiteUserGetMeMockHandler(() => owner(stored.name)),
  )
})

test('the pages of an organization the user has no role in are not found', async () => {
  worker.use(getSiteUserGetMeMockHandler(siteUser()))
  const { screen } = await renderApp(GENERAL)

  await expect.element(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

function deletable(standing: Partial<SiteOrganizationDeletion> = {}) {
  worker.use(
    getSiteUserGetMeMockHandler(() => owner(stored.name, true)),
    getSiteOrganizationsPreviewDeletionMockHandler({
      liveWorkspaces: [],
      deletedWorkspaces: [],
      blocks: [],
      ...standing,
    }),
  )
}

async function startDeletion() {
  const { screen } = await renderApp(GENERAL)
  await screen.getByRole('button', { name: 'Delete organization' }).click()
  return { dialog: screen.getByRole('dialog') }
}

test('an installation that keeps its organization shows no deletion', async () => {
  const { screen } = await renderApp(GENERAL)
  await expect.element(settingOf(screen, 'Organization name')).toHaveTextContent('Acme Group')

  await expect
    .element(screen.getByRole('button', { name: 'Delete organization' }))
    .not.toBeInTheDocument()
})

test('deletes the organization once its name is typed, naming the workspaces it erases', async () => {
  const deleted: string[] = []
  deletable({ deletedWorkspaces: [{ id: '3', name: 'Acme Labs' }] })
  worker.use(
    http.delete(getSiteOrganizationsDeleteUrl(':organizationId'), ({ params }) => {
      deleted.push(String(params['organizationId']))
      return new HttpResponse(null, { status: 204 })
    }),
  )
  // Alone in the test: a deletion leaves for the home, whose reads are not this test's.
  const { screen, router } = await renderWithRouter(
    <DeleteOrganization organizationId="10" name="Acme Group" />,
  )
  await screen.getByRole('button', { name: 'Delete organization' }).click()
  const dialog = screen.getByRole('dialog')
  await expect.element(dialog.getByText(/can no longer be restored: Acme Labs\./)).toBeVisible()
  await expectAccessible()

  const confirm = dialog.getByRole('button', { name: 'Delete organization' })
  await dialog.getByRole('textbox').fill('Acme')
  await expect.element(confirm).toBeDisabled()
  await dialog.getByRole('textbox').fill('Acme Group')
  await confirm.click()

  await expect.element(screen.getByText('Organization deleted')).toBeVisible()
  await expect.poll(() => router.state.location.pathname).toBe('/')
  expect(deleted).toEqual(['10'])
})

test('names the live workspaces in the way and offers no deletion', async () => {
  deletable({ liveWorkspaces: [{ id: '2', name: 'Acme Shop' }] })
  const { dialog } = await startDeletion()

  await expect.element(dialog.getByText('Delete these workspaces first: Acme Shop.')).toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('shows a deletion block with its link and offers no deletion', async () => {
  deletable({
    blocks: [{ message: 'Settle the account first.', actionUrl: 'https://account.example.test' }],
  })
  const { dialog } = await startDeletion()

  await expect.element(dialog.getByText('Settle the account first.')).toBeVisible()
  await expect
    .element(dialog.getByRole('link', { name: 'Resolve' }))
    .toHaveAttribute('href', 'https://account.example.test')
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
})
