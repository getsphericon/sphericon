import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { getSiteContactImportsCreateUrl } from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { Route as importRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, testId, workspace } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ContactImportUploadPage } from './importUpload.tsx'

const UPLOADED = contactImport({ mapping: { tag: 'Imported 2026-11-27' } })

beforeEach(() => {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:import'] })]))
})

test('a Member without the permission reads why a file cannot be imported', async () => {
  worker.use(getSiteWorkspacesListMockHandler([workspace({ permissions: [] })]))
  const { screen } = await renderWithRouter(
    <ContactImportUploadPage />,
    routeMount(importRoute, { workspaceId: '101' }),
  )

  await expect.element(screen.getByText(/You do not have permission to add this/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Upload' })).not.toBeInTheDocument()
  await expectAccessible()
})

// The critical path of an import: the file the Member picks is sent whole as the request's
// text/csv body, and the page then opens the import to map it.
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
  const { screen, router } = await renderWithRouter(
    <ContactImportUploadPage />,
    routeMount(importRoute, { workspaceId: '101' }),
  )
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

// Upload with no file says under the input that one is needed, and sends nothing; a file the
// server refuses says why above the button: the refusal names no field.
test('uploads nothing without a file, and says why a file is refused', async () => {
  const uploaded: string[] = []
  worker.use(
    http.post<{ workspaceId: string }, Blob>(
      getSiteContactImportsCreateUrl(':workspaceId'),
      async ({ request }) => {
        uploaded.push(await request.text())
        return siteRefusal(400, { fields: {}, form: 'The file is not UTF-8.' })
      },
    ),
  )
  const { screen } = await renderWithRouter(
    <ContactImportUploadPage />,
    routeMount(importRoute, { workspaceId: '101' }),
  )

  await screen.getByRole('button', { name: 'Upload' }).click()
  await expect.element(screen.getByText('This field is required')).toBeVisible()
  expect(uploaded).toEqual([])
  await expectAccessible()
  const input = screen.container.querySelector('input[type="file"]')
  await userEvent.upload(
    input ?? document.body,
    new File(['\xff'], 'contacts.csv', { type: 'text/csv' }),
  )
  await screen.getByRole('button', { name: 'Upload' }).click()

  await expect.element(screen.getByText('Could not upload the file')).toBeVisible()
  await expect.element(screen.getByText('The file is not UTF-8.')).toBeVisible()
  expect(uploaded).toEqual(['\xff'])
})
