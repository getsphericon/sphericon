import { http } from 'msw'
import { expect, test } from 'vitest'

import type { SiteContactImport } from '../../generated/site-orval/models.ts'
import { getSiteContactImportsGetMockHandler } from '../../generated/site-orval/site-contact-imports/site-contact-imports.msw.ts'
import { getSiteContactImportsCreateReportLinkUrl } from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, TIMESTAMPS, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ContactImportPage } from './importPage.tsx'

// An import that ended: it wrote what its counts say, recorded refusals and reported a row.
const ENDED = contactImport({
  progressState: 'done',
  header: ['email', 'status'],
  rows: 3,
  malformedRows: 1,
  mapping: { columns: [{ kind: 'key', key: 'email' }, { kind: 'ignore' }] },
  counts: { processed: 3, created: 2, refused: 1, optedOut: 1, suppressed: 1 },
  reportRows: 1,
  startedAt: TIMESTAMPS.createdAt,
  endedAt: TIMESTAMPS.updatedAt,
})

async function renderImport(imp: SiteContactImport) {
  worker.use(getSiteContactImportsGetMockHandler(imp))
  return renderWithRouter(
    <ContactImportPage />,
    routeMount(importPageRoute, { workspaceId: '101', importId: testId(7) }),
  )
}

// An ended import says what it wrote and recorded; a report whose link is refused says so.
test('an ended import shows its counts, and a report link refused says why', async () => {
  worker.use(
    http.post<{ workspaceId: string; importId: string }>(
      getSiteContactImportsCreateReportLinkUrl(':workspaceId', ':importId'),
      () => siteRefusal(404, { fields: {}, form: 'The report is gone.' }),
    ),
  )
  const { screen } = await renderImport(ENDED)

  await expect
    .element(screen.getByText('2 created, 0 updated, 1 refused, 0 values dropped'))
    .toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByText('1 opt-outs and 1 suppressions recorded')).toBeVisible()
  await expect.element(screen.getByText(/1 row was refused/)).toBeVisible()
  await screen.getByRole('button', { name: 'Download refused rows' }).click()

  await expect.element(screen.getByText('Could not download the report')).toBeVisible()
  await expect.element(screen.getByText('The report is gone.')).toBeVisible()
})

// A cancelled import says so and that what it wrote stays; with nothing reported, no download.
test('a cancelled import says what stays, and offers no report it does not have', async () => {
  const { screen } = await renderImport({
    ...ENDED,
    progressState: 'cancelled',
    malformedRows: 0,
    reportRows: 0,
    counts: { ...ENDED.counts, optedOut: 0, suppressed: 0 },
  })

  await expect
    .element(screen.getByText('The import was cancelled. The contacts it wrote stay.'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('button', { name: 'Download refused rows' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText(/opt-outs and/)).not.toBeInTheDocument()
})

// A running import with no rows shows an empty progress, never a division by zero.
test('a running import of no rows shows its progress', async () => {
  const { screen } = await renderImport({
    ...ENDED,
    progressState: 'running',
    rows: 0,
    endedAt: null,
    counts: { ...ENDED.counts, processed: 0 },
  })

  await expect.element(screen.getByText('0 of 0 rows read')).toBeVisible()
})
