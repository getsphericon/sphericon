import { http } from 'msw'
import { expect, test, vi } from 'vitest'

import type { SiteContactCsvExportInput } from '../generated/site-orval/models.ts'
import { getSiteContactCsvExportsCreateUrl } from '../generated/site-orval/site-contacts/site-contacts.ts'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { siteRefusal } from '../test/siteRefusal.ts'
import { worker } from '../test/worker.ts'
import { ContactCsvExportModal } from './ContactCsvExportModal.tsx'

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
  await expectAccessible()
  await screen.getByRole('checkbox', { name: 'Photo', exact: true }).click()
  await screen.getByRole('button', { name: 'Export', exact: true }).click()

  await expect.poll(() => sent[0]?.segmentId).toBe(testId(42))
  expect(sent[0]?.columns).not.toContain('avatar')
  await expect
    .element(screen.getByText('your role in this workspace does not allow exporting contacts'))
    .toBeVisible()
})
