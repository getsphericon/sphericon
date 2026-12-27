import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteContactImportsGetMockHandler,
  getSiteContactImportsPreviewMockHandler,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.msw.ts'
import {
  getSiteContactImportsGetUrl,
  getSiteContactImportsCancelUrl,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { importPreview, renderImportPage } from '../../test/contactImportPage.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, page, TIMESTAMPS } from '../../test/payloads.ts'
import { worker } from '../../test/worker.ts'

const RUNNING = contactImport({
  progressState: 'running',
  rows: 2500,
  counts: { processed: 1000, created: 999, refused: 1 },
  reportRows: 1,
  startedAt: TIMESTAMPS.createdAt,
})

// A running import shows how far its job has read and stops on a confirmed Cancel, the page then
// saying it stops after the rows it is writing.
test('cancels a running import after a confirmation', async () => {
  let imp = RUNNING
  worker.use(
    http.get<{ workspaceId: string; importId: string }>(
      getSiteContactImportsGetUrl(':workspaceId', ':importId'),
      () => HttpResponse.json(imp),
    ),
    http.post<{ workspaceId: string; importId: string }>(
      getSiteContactImportsCancelUrl(':workspaceId', ':importId'),
      () => {
        imp = { ...RUNNING, cancelRequestedAt: TIMESTAMPS.updatedAt }
        return HttpResponse.json(imp)
      },
    ),
  )
  const { screen } = await renderImportPage()

  await expect.element(screen.getByText('1000 of 2500 rows read')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Cancel import' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Cancel import' }).click()

  await expect.element(screen.getByText('Stopping after the rows it is writing…')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Cancel import' })).toBeDisabled()
})

// An import whose job's tries were spent says it failed, keeps what it wrote and offers its report.
test('shows a failed import with its report', async () => {
  worker.use(
    http.get<{ workspaceId: string; importId: string }>(
      getSiteContactImportsGetUrl(':workspaceId', ':importId'),
      () =>
        HttpResponse.json({ ...RUNNING, progressState: 'failed', endedAt: TIMESTAMPS.updatedAt }),
    ),
  )
  const { screen } = await renderImportPage()

  await expect.element(screen.getByText(/The import failed after several tries/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Download refused rows' })).toBeVisible()
})

// A previewed row whose address looks like a typo of a big mailbox domain asks whether the
// suggested address was meant, beside the warning of a disposable or role address (ADR 0238).
test('suggests the likely address of a previewed row with a typo', async () => {
  const imp = contactImport({ progressState: 'ready', rows: 2, header: ['email'] })
  worker.use(
    getSiteContactImportsGetMockHandler(imp),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteContactImportsPreviewMockHandler(
      importPreview({
        totalRows: 2,
        rows: [
          {
            row: 1,
            cells: ['ann@gmial.com'],
            refusal: null,
            dropped: [],
            warnings: ['disposable_email', 'email_typo'],
            suggestedEmail: 'ann@gmail.com',
          },
          {
            row: 2,
            cells: ['bob@hotmail.con'],
            refusal: null,
            dropped: [],
            warnings: ['email_typo'],
            suggestedEmail: 'bob@hotmail.com',
          },
        ],
      }),
    ),
  )
  const { screen } = await renderImportPage()

  const flagged = screen.getByRole('row', { name: /ann@gmial\.com/ })
  await expect.element(flagged.getByText('Did you mean ann@gmail.com?')).toBeVisible()
  await expect
    .element(flagged.getByText('The address looks like a disposable or a role address'))
    .toBeVisible()
  const typoOnly = screen.getByRole('row', { name: /bob@hotmail\.con/ })
  await expect.element(typoOnly.getByText('Did you mean bob@hotmail.com?')).toBeVisible()
  await expect
    .element(typoOnly.getByText('The address looks like a disposable or a role address'))
    .not.toBeInTheDocument()
})
