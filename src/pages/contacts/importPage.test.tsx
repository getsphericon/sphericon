import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteContactImportsGetUrl,
  getSiteContactImportsCancelUrl,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, TIMESTAMPS, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ContactImportPage } from './importPage.tsx'

const RUNNING = contactImport({
  progressState: 'running',
  rows: 2500,
  counts: { processed: 1000, created: 999, refused: 1 },
  reportRows: 1,
  startedAt: TIMESTAMPS.createdAt,
})

async function renderImport() {
  return renderWithRouter(
    <ContactImportPage />,
    routeMount(importPageRoute, { workspaceId: '101', importId: testId(7) }),
  )
}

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
  const { screen } = await renderImport()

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
  const { screen } = await renderImport()

  await expect.element(screen.getByText(/The import failed after several tries/)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Download refused rows' })).toBeVisible()
})
