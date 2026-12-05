import { useState } from 'react'
import { expect, test, vi } from 'vitest'

import { handleSiteContactCsvExportsCreate } from '../generated/site/msw.gen.ts'
import type { SiteContactCsvExportInput } from '../generated/site/types.gen.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { problem } from '../test/problem.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { worker } from '../test/worker.ts'
import { ContactCsvExportModal } from './ContactCsvExportModal.tsx'

// Without a Segment the export is of every Contact; Cancel closes it.
function ExportDialog() {
  const [opened, setOpened] = useState(true)
  return (
    <ContactCsvExportModal workspaceId="101" opened={opened} onClose={() => setOpened(false)} />
  )
}

test('describes the export of every contact, and Cancel closes it', async () => {
  const screen = await renderWithProviders(<ExportDialog />)

  await expect
    .element(screen.getByText('Every contact of the workspace, one row each', { exact: false }))
    .toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Cancel' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
})

// The export of a Segment's Contacts names the Segment and the columns chosen; one the Member may
// not make says which Permission it needs.
test("exports a Segment's Contacts with the columns chosen, and says when it is refused", async () => {
  const sent: SiteContactCsvExportInput[] = []
  const closed = vi.fn<() => void>()
  worker.use(
    handleSiteContactCsvExportsCreate(async ({ request }) => {
      sent.push(await request.json())
      return problem(403, {
        code: 'permission_required',
        detail: 'your role in this workspace does not allow exporting contacts',
      })
    }),
  )
  const screen = await renderWithProviders(
    <ContactCsvExportModal workspaceId="101" segmentId={testId(42)} opened onClose={closed} />,
  )

  await expect
    .element(screen.getByText('The contacts this segment matches now', { exact: false }))
    .toBeVisible()
  await screen.getByRole('checkbox', { name: 'Photo', exact: true }).click()
  await screen.getByRole('button', { name: 'Export', exact: true }).click()

  await expect.poll(() => sent[0]?.segmentId).toBe(testId(42))
  expect(sent[0]?.columns).not.toContain('avatar')
  await expect
    .element(screen.getByText('your role in this workspace does not allow exporting contacts'))
    .toBeVisible()
})
