import { Button } from '@mantine/core'
import type { ComponentProps } from 'react'
import { expect, test } from 'vitest'

import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { ContactProfileLink } from './ContactProfileLink.tsx'
import { DataTable } from './DataTable.tsx'
import type { RowExpansion } from './DataTable.tsx'

const LIVE = 'Live'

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

// A table of rows about Contacts: the name links to the Contact, the note is plain text.
async function renderTable(expand?: RowExpansion<Row>) {
  return renderWithRouter(
    <DataTable<Row>
      data={rows}
      getRowId={(row) => row.id}
      {...(expand && { expand })}
      columns={[
        {
          accessorKey: 'name',
          header: 'Name',
          cell: ({ row: { original: row } }) => (
            <ContactProfileLink workspaceId="101" contactId={row.contactId}>
              {row.name}
            </ContactProfileLink>
          ),
        },
        { accessorKey: 'note', header: 'Note' },
      ]}
    />,
  )
}

test('the name of a row is a link to its target', async () => {
  const { screen } = await renderTable()

  await expect
    .element(screen.getByRole('link', { name: 'Ada' }))
    .toHaveAttribute('href', '/workspaces/101/contacts/c1')
})

test('a click on the row but on its link opens nothing', async () => {
  const { screen, router } = await renderTable()

  await screen.getByRole('cell', { name: 'has a Contact' }).click()

  expect(router.state.location.pathname).toBe('/workspaces/101')
})

test('a row whose target is gone has no link', async () => {
  const { screen } = await renderTable()

  await expect
    .element(screen.getByRole('row', { name: /Nobody/ }).getByRole('link'))
    .not.toBeInTheDocument()
})

// Rows whose details open under them: only a row with a Contact has any.
const toDetails: RowExpansion<Row> = {
  canExpand: (record) => record.contactId !== null,
  content: (record) => `Details of ${record.name}`,
}

test('the chevron of an expandable row opens its details under it, and a second click closes them', async () => {
  const { screen } = await renderTable(toDetails)

  await screen.getByRole('button', { name: 'Expand row' }).click()
  await expect.element(screen.getByText('Details of Ada')).toBeVisible()
  await screen.getByRole('button', { name: 'Collapse row' }).click()

  await expect.element(screen.getByText('Details of Ada')).not.toBeInTheDocument()
})

test('a click on an expandable row but on its chevron does not open it', async () => {
  const { screen } = await renderTable(toDetails)

  await screen.getByRole('cell', { name: 'has a Contact' }).click()

  await expect.element(screen.getByText('Details of Ada')).not.toBeInTheDocument()
})

test('a row without details has no chevron', async () => {
  const { screen } = await renderTable(toDetails)

  await expect
    .element(screen.getByRole('row', { name: /Nobody/ }).getByRole('button'))
    .not.toBeInTheDocument()
})

// A table with a toolbar: which of search and Refresh it shows is the page's choice, and the page
// may put its own switches in the toolbar.
async function renderToolbar(props: Partial<ComponentProps<typeof DataTable<Row>>>) {
  return renderWithRouter(
    <DataTable<Row>
      data={rows}
      columns={[{ accessorKey: 'name', header: 'Name' }]}
      emptyState="Nothing here"
      {...props}
    />,
  )
}

test('a table can show Refresh without search', async () => {
  const { screen } = await renderToolbar({ refreshQueryKey: ['rows'], search: false })

  await expect.element(screen.getByRole('button', { name: 'Refresh' })).toBeInTheDocument()
  await expect.element(screen.getByRole('textbox')).not.toBeInTheDocument()
})

test('a table can show search without Refresh', async () => {
  const { screen } = await renderToolbar({ search: true })

  await expect.element(screen.getByRole('textbox')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refresh' })).not.toBeInTheDocument()
})

test('a page puts its own switches in the toolbar', async () => {
  const { screen } = await renderToolbar({
    refreshQueryKey: ['rows'],
    switches: <Button>{LIVE}</Button>,
  })

  await expect.element(screen.getByRole('button', { name: LIVE })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Refresh' })).toBeInTheDocument()
})

test('a search that matches nothing shows the no-match state, and Clear brings the rows back', async () => {
  const { screen } = await renderToolbar({ search: true })

  await screen.getByRole('textbox').fill('zzz')
  await expect.element(screen.getByText('No matching records')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Clear filter' }).click()

  await expect.element(screen.getByText('Ada')).toBeInTheDocument()
})
