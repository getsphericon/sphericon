import { http } from 'msw'
import { useState } from 'react'
import { expect, test, vi } from 'vitest'
import { userEvent } from 'vitest/browser'

import type { SiteContactCsvExportInput } from '../generated/site-orval/models.ts'
import { getSiteContactCsvExportsCreateUrl } from '../generated/site-orval/site-contacts/site-contacts.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { siteRefusal } from '../test/siteRefusal.ts'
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
    http.post<{ workspaceId: string }, SiteContactCsvExportInput>(
      getSiteContactCsvExportsCreateUrl(':workspaceId'),
      async ({ request }) => {
        sent.push(await request.json())
        return siteRefusal(403, {
          fields: {},
          form: 'your role in this workspace does not allow exporting contacts',
        })
      },
    ),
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

// The columns are the form's: none chosen is the schema's error under them, and nothing is sent.
test('says under the columns that one is needed when none is chosen, and sends nothing', async () => {
  const sent: SiteContactCsvExportInput[] = []
  worker.use(
    http.post<{ workspaceId: string }, SiteContactCsvExportInput>(
      getSiteContactCsvExportsCreateUrl(':workspaceId'),
      async ({ request }) => {
        sent.push(await request.json())
        return siteRefusal(403, { fields: {}, form: 'not allowed' })
      },
    ),
  )
  const screen = await renderWithProviders(
    <ContactCsvExportModal workspaceId="101" opened onClose={vi.fn<() => void>()} />,
  )

  for (const box of screen.getByRole('checkbox', { checked: true }).elements()) {
    // oxlint-disable-next-line eslint/no-await-in-loop -- each click reads the group as the one before left it
    await userEvent.click(box)
  }
  await screen.getByRole('button', { name: 'Export', exact: true }).click()

  await expect.element(screen.getByText('This field is required')).toBeVisible()
  expect(sent).toEqual([])
})

// A refusal of the columns shows under them.
test('shows a refusal of the columns under them', async () => {
  worker.use(
    http.post<{ workspaceId: string }, SiteContactCsvExportInput>(
      getSiteContactCsvExportsCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { columns: 'choose at least one column to export' } }),
    ),
  )
  const screen = await renderWithProviders(
    <ContactCsvExportModal workspaceId="101" opened onClose={vi.fn<() => void>()} />,
  )

  await screen.getByRole('button', { name: 'Export', exact: true }).click()

  await expect.element(screen.getByText('choose at least one column to export')).toBeVisible()
})
