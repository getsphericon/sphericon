import { Outlet } from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { getSiteContactImportsCreateUrl } from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as importRoute } from '../../routes/workspaces/$workspaceId/contacts/imports/new.tsx'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, testId, workspace } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { NewContactImportModal } from './importUpload.tsx'

const UPLOADED = contactImport({ mapping: { tag: 'Imported 2026-11-27' } })

beforeEach(() => {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:import'] })]))
})

const UPLOAD = routeMount(importRoute, { workspaceId: '101' })

// The upload's dialog at its address, over the list of Contacts filtered by a country.
async function renderUpload() {
  return renderWithRouter(<Outlet />, {
    ...routeMount(contactsRoute, { workspaceId: '101' }),
    initialPath: withSearch(UPLOAD, { country: '["FR"]' }).initialPath,
    destinations: [{ route: importRoute, ui: <NewContactImportModal /> }],
  })
}

test('a Member without the permission reads why a file cannot be imported', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]))
  const { screen } = await renderUpload()

  await expect.element(screen.getByText(/You do not have permission to add this/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Upload' })).not.toBeInTheDocument()
  await expectAccessible()
})

// The critical path of an import: the file the Member picks is sent whole as the request's
// text/csv body, and the import's page then opens to map it.
test('uploads the chosen file as text/csv and opens its import', async () => {
  const sent: { type: string | null; body: string }[] = []
  worker.use(
    http.post<{ workspaceId: string }, Blob>(
      getSiteContactImportsCreateUrl(':workspaceId'),
      async ({ request }) => {
        sent.push({ type: request.headers.get('Content-Type'), body: await request.text() })
        return HttpResponse.json(UPLOADED)
      },
    ),
  )
  const { screen, router } = await renderUpload()
  const file = new File(['email\nann@example.com\n'], 'contacts.csv', { type: 'text/csv' })

  // Mantine's FileInput is a button over a hidden file input, which takes the file.
  await expect.element(screen.getByRole('button', { name: 'Upload' })).toBeVisible()
  const input = screen.container.querySelector('input[type="file"]')
  expect(input).not.toBeNull()
  await userEvent.upload(input ?? document.body, file)
  await screen.getByRole('button', { name: 'Upload' }).click()

  await expect.poll(() => sent).toEqual([{ type: 'text/csv', body: 'email\nann@example.com\n' }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(importPageRoute, { workspaceId: '101', importId: testId(7) }).initialPath)
})

// The import is linked from nowhere else, so its dialog stays until the page of the import opens.
test('the dialog does not close while the file is being sent', async () => {
  const gate = requestGate()
  worker.use(
    http.post<{ workspaceId: string }, Blob>(
      getSiteContactImportsCreateUrl(':workspaceId'),
      async () => {
        await gate.hold()
        return HttpResponse.json(UPLOADED)
      },
    ),
  )
  const { screen, router } = await renderUpload()
  const dialog = screen.getByRole('dialog', { name: 'Import contacts' })
  await expect.element(dialog.getByRole('button', { name: 'Upload' })).toBeVisible()
  const input = screen.container.querySelector('input[type="file"]')
  await userEvent.upload(
    input ?? document.body,
    new File(['email\nann@example.com\n'], 'contacts.csv', { type: 'text/csv' }),
  )
  await dialog.getByRole('button', { name: 'Upload' }).click()
  await gate.received

  await userEvent.keyboard('{Escape}')
  await expect.element(dialog).toBeVisible()
  expect(router.state.location.pathname).toBe(UPLOAD.initialPath)

  gate.release()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(importPageRoute, { workspaceId: '101', importId: testId(7) }).initialPath)
})
