import { expect, test, vi } from 'vitest'

import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { contactProfile } from '../utils/contactProfile.ts'
import type { FieldColumn } from '../utils/tableColumns.ts'
import { ContactProfileLink } from './ContactProfileLink.tsx'
import { DataTable } from './DataTable.tsx'
import type { RowClick } from './DataTable.tsx'

interface Row {
  id: string
  contactId: string | null
  name: string
  note: string
}

const rows: Row[] = [
  { id: 'r1', contactId: 'c1', name: 'Ada', note: 'has a Contact' },
  { id: 'r2', contactId: null, name: 'Nobody', note: 'has none' },
]

const toContact: RowClick<Row> = { link: (row: Row) => contactProfile('101', row.contactId) }

// A table of rows about Contacts: the name links to the Contact, the note is plain text, so a click
// on the note is a click on the row itself.
async function renderTable(rowClick: RowClick<Row>) {
  return renderWithRouter(
    <DataTable
      records={rows}
      rowClick={rowClick}
      columns={[
        {
          accessor: 'name',
          render: (row) => (
            <ContactProfileLink workspaceId="101" contactId={row.contactId}>
              {row.name}
            </ContactProfileLink>
          ),
        },
        { accessor: 'note', title: 'Note' } satisfies FieldColumn<Row>,
      ]}
    />,
  )
}

test('a click anywhere on a linked row opens its target', async () => {
  const { screen, router } = await renderTable(toContact)

  await screen.getByRole('cell', { name: 'has a Contact' }).click()

  await vi.waitFor(() => expect(router.state.location.pathname).toBe('/workspaces/101/contacts/c1'))
})

test('the name of a linked row is a link to the same target', async () => {
  const { screen } = await renderTable(toContact)

  await expect
    .element(screen.getByRole('link', { name: 'Ada' }))
    .toHaveAttribute('href', '/workspaces/101/contacts/c1')
})

test('a Cmd- or Ctrl-click on a linked row opens its target in a new tab', async () => {
  const open = vi.spyOn(window, 'open').mockReturnValue(null)
  const { screen, router } = await renderTable(toContact)

  await screen.getByRole('cell', { name: 'has a Contact' }).click({ modifiers: ['ControlOrMeta'] })

  expect(open).toHaveBeenCalledWith('/workspaces/101/contacts/c1', '_blank', 'noopener')
  expect(router.state.location.pathname).toBe('/workspaces/101')
  open.mockRestore()
})

test('a row whose target is gone opens nothing and does not point', async () => {
  const { screen, router } = await renderTable(toContact)
  const row = screen.getByRole('row', { name: /Nobody/ })
  const note = row.getByRole('cell', { name: 'has none' })

  // The library's pointer comes from its stylesheet; a row with no target overrides it in place.
  await expect.element(row).toHaveStyle({ cursor: 'default' })
  await note.click()

  expect(router.state.location.pathname).toBe('/workspaces/101')
  await expect.element(row.getByRole('link')).not.toBeInTheDocument()
})

test('a row that opens a modal hands the clicked record over', async () => {
  const opened: string[] = []
  const { screen } = await renderTable({
    open: ({ record }) => {
      opened.push(record.id)
    },
  })

  await screen.getByRole('cell', { name: 'has none' }).click()

  expect(opened).toEqual(['r2'])
})

test('a table whose rows open nothing stays where it is on a click', async () => {
  const { screen, router } = await renderTable('none')
  await screen.getByRole('cell', { name: 'has a Contact' }).click()

  expect(router.state.location.pathname).toBe('/workspaces/101')
})

// Rows whose details open under them: only a row with a Contact has any.
const toDetails: RowClick<Row> = {
  expand: {
    expandable: ({ record }: { record: Row }) => record.contactId !== null,
    content: ({ record }: { record: Row }) => `Details of ${record.name}`,
  },
}

test('a click on an expandable row opens its details under it, and a second closes them', async () => {
  const { screen } = await renderTable(toDetails)
  const note = screen.getByRole('cell', { name: 'has a Contact' })

  await note.click()
  await expect.element(screen.getByText('Details of Ada')).toBeVisible()
  await note.click()

  await expect.element(screen.getByText('Details of Ada')).not.toBeInTheDocument()
})

test('a click on a control in an expandable row does not open the row', async () => {
  const { screen } = await renderTable(toDetails)

  // The name links to the Contact: the click is the link's, and the row stays closed.
  screen
    .getByRole('link', { name: 'Ada' })
    .element()
    .addEventListener('click', (event) => event.preventDefault())
  await screen.getByRole('link', { name: 'Ada' }).click()

  await expect.element(screen.getByText('Details of Ada')).not.toBeInTheDocument()
})

test('a row without details keeps the default cursor and opens nothing', async () => {
  const { screen } = await renderTable(toDetails)
  const row = screen.getByRole('row', { name: /Nobody/ })

  await expect.element(row).toHaveStyle({ cursor: 'default' })
  await row.getByRole('cell', { name: 'has none' }).click()

  await expect.element(screen.getByText('Details of Nobody')).not.toBeInTheDocument()
})
