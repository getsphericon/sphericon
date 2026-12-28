import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteOrganizationDeletion,
  SiteOrganizationResource,
  SiteUpdateOrganizationInput,
} from '../../generated/site-orval/models.ts'
import { getSiteOrganizationsPreviewDeletionMockHandler } from '../../generated/site-orval/site-organizations/site-organizations.msw.ts'
import {
  getSiteOrganizationsDeleteUrl,
  getSiteOrganizationsGetUrl,
  getSiteOrganizationsUpdateUrl,
} from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { getSiteUserGetMeMockHandler } from '../../generated/site-orval/site-user/site-user.msw.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { siteUser } from '../../test/payloads.ts'
import { appShell, renderApp } from '../../test/renderWithRouter.tsx'
import { settingOf } from '../../test/settings.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'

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

test('renames the organization on the revision it read, and shows the new name', async () => {
  const sent: SiteUpdateOrganizationInput[] = []
  worker.use(
    http.put<never, SiteUpdateOrganizationInput>(
      getSiteOrganizationsUpdateUrl(':organizationId'),
      async ({ request }) => {
        const body = await request.json()
        sent.push(body)
        stored = { ...stored, name: body.name, revision: stored.revision + 1 }
        return HttpResponse.json(stored)
      },
    ),
  )
  const { screen } = await renderApp(GENERAL)
  await expect.element(settingOf(screen, 'Organization name')).toHaveTextContent('Acme Group')
  await expectAccessible()

  await screen.getByRole('button', { name: 'Edit organization name' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox', { name: 'Organization name' }).fill('Acme Holding')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(settingOf(screen, 'Organization name')).toHaveTextContent('Acme Holding')
  // The sidebar is the navigation with the way back to the Workspaces.
  await expect
    .element(
      screen.getByRole('navigation').filter({ hasText: 'Dashboard' }).getByText('Acme Holding'),
    )
    .toBeVisible()
  expect(sent).toMatchObject([{ name: 'Acme Holding', revision: 1 }])
})

test('a refused rename says why and keeps the dialog', async () => {
  worker.use(
    http.put(getSiteOrganizationsUpdateUrl(':organizationId'), () =>
      siteRefusal(409, { fields: {}, form: 'the organization changed since it was read' }),
    ),
  )
  const { screen } = await renderApp(GENERAL)
  await screen.getByRole('button', { name: 'Edit organization name' }).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox', { name: 'Organization name' }).fill('Acme Holding')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('the organization changed since it was read')).toBeVisible()
  await expect.element(dialog).toBeVisible()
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
  return { screen, dialog: screen.getByRole('dialog') }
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
  const { screen, dialog } = await startDeletion()
  await expect.element(dialog.getByText(/can no longer be restored: Acme Labs\./)).toBeVisible()
  await expectAccessible()

  const confirm = dialog.getByRole('button', { name: 'Delete organization' })
  await dialog.getByRole('textbox').fill('Acme')
  await expect.element(confirm).toBeDisabled()
  await dialog.getByRole('textbox').fill('Acme Group')
  await confirm.click()

  await expect.element(screen.getByText('Organization deleted')).toBeVisible()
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
