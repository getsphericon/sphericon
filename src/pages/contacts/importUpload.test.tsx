import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { handleSiteContactImportsUpload } from '../../generated/site/msw.gen.ts'
import { Route as importRoute } from '../../routes/workspaces/$workspaceId/contacts/import.tsx'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts/imports/$importId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ContactImportUploadPage } from './importUpload.tsx'

const UPLOADED = contactImport({ mapping: { tag: 'Imported 2026-11-27' } })

// The critical path of an import: the file the Member picks is sent whole as the request's
// text/csv body, and the page then opens the import to map it.
test('uploads the chosen file as text/csv and opens its import', async () => {
  const sent: { type: string | null; body: string }[] = []
  worker.use(
    handleSiteContactImportsUpload(async ({ request }) => {
      sent.push({ type: request.headers.get('Content-Type'), body: await request.text() })
      return HttpResponse.json(UPLOADED)
    }),
  )
  const { screen, router } = await renderWithRouter(
    <ContactImportUploadPage />,
    routeMount(importRoute, { workspaceId: 'TestWs01' }),
  )
  const file = new File(['email\nann@example.com\n'], 'contacts.csv', { type: 'text/csv' })

  // Mantine's FileInput is a button over a hidden file input, which takes the file.
  const input = screen.container.querySelector('input[type="file"]')
  expect(input).not.toBeNull()
  await userEvent.upload(input ?? document.body, file)
  await screen.getByRole('button', { name: 'Upload' }).click()

  await expect.poll(() => sent).toEqual([{ type: 'text/csv', body: 'email\nann@example.com\n' }])
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(importPageRoute, { workspaceId: 'TestWs01', importId: testId(7) }).initialPath)
})

// Nothing is sent before a file is chosen; a file the server refuses says why.
test('uploads nothing without a file, and says why a file is refused', async () => {
  worker.use(
    handleSiteContactImportsUpload(() => problem(422, { detail: 'The file is not UTF-8.' })),
  )
  const { screen } = await renderWithRouter(
    <ContactImportUploadPage />,
    routeMount(importRoute, { workspaceId: 'TestWs01' }),
  )

  await expect.element(screen.getByRole('button', { name: 'Upload' })).toBeDisabled()
  await expectAccessible()
  const input = screen.container.querySelector('input[type="file"]')
  await userEvent.upload(
    input ?? document.body,
    new File(['\xff'], 'contacts.csv', { type: 'text/csv' }),
  )
  await screen.getByRole('button', { name: 'Upload' }).click()

  await expect.element(screen.getByText('Could not upload the file')).toBeVisible()
  await expect.element(screen.getByText('The file is not UTF-8.')).toBeVisible()
})
