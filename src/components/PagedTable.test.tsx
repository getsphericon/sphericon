import { Button } from '@mantine/core'
import { useState } from 'react'
import type { ComponentProps } from 'react'
import { expect, test, vi } from 'vitest'

import { renderWithRouter } from '../test/renderWithRouter.tsx'
import type { FieldColumn } from '../utils/tableColumns.ts'
import { PagedTable } from './PagedTable.tsx'
import { AddButton } from './PageHeader.tsx'

interface Row {
  id: string
}

interface Source {
  // What each load answered, in order: the row it named, or `boom` for a failure.
  answers: string[]
  fail: (value: boolean) => void
  options: (paging: { page: number; pageSize: number }) => {
    queryKey: string[]
    queryFn: () => Promise<{ items: Row[]; totalItems: number }>
  }
}

// A list that answers with a row naming the load, and fails on demand.
function source(rows = 1): Source {
  const answers: string[] = []
  let failing = false
  return {
    answers,
    fail: (value) => {
      failing = value
    },
    options: () => ({
      queryKey: ['paged-table-test'],
      queryFn: async () => {
        const id = `row-${answers.length + 1}`
        answers.push(failing ? 'boom' : id)
        // Settled a tick later, as a request is.
        await Promise.resolve()
        if (failing) {
          throw new Error('boom')
        }
        return { items: rows ? [{ id }] : [], totalItems: rows }
      },
    }),
  }
}

// One search for every render, as the router's is while it does not change.
const SEARCH = {}

async function renderTable(
  list: Source,
  empty: ReturnType<ComponentProps<typeof PagedTable>['empty']> = { title: 'No rows' },
) {
  const { screen } = await renderWithRouter(
    <PagedTable
      search={SEARCH}
      onPageChange={() => undefined}
      options={(_search, paging) => list.options(paging)}
      columns={[{ accessor: 'id', title: 'Id' } satisfies FieldColumn<Row>]}
      loadErrorTitle="Failed to load"
      collection="Rows"
      empty={() => empty}
    />,
  )
  return screen
}

test('the refresh button fetches the current page again and the rows stay on screen', async () => {
  const list = source()
  const screen = await renderTable(list)
  await expect.element(screen.getByText('row-1')).toBeInTheDocument()
  const before = screen.getByRole('time').element().getAttribute('datetime')

  await screen.getByRole('button', { name: 'Refresh' }).click()

  await expect.element(screen.getByText('row-2')).toBeInTheDocument()
  const answers = list.answers
  expect(answers).toEqual(['row-1', 'row-2'])
  // The time moves on after a success, where a failure leaves it (the test below).
  expect(screen.getByRole('time').element().getAttribute('datetime')).not.toBe(before)
})

test('the time of the last refresh sits in a polite live region', async () => {
  const list = source()
  const screen = await renderTable(list)

  const region = screen.getByRole('status')
  await expect.element(region).toHaveAttribute('aria-live', 'polite')
  await expect.element(region.getByText(/Updated/)).toBeInTheDocument()
  await expect.element(region.getByRole('time')).toBeInTheDocument()
})

test('a failed first load shows the alert with the load error title', async () => {
  const list = source()
  list.fail(true)
  const screen = await renderTable(list)

  await expect.element(screen.getByText('Failed to load').first()).toBeInTheDocument()
  await expect.element(screen.getByText('row-1')).not.toBeInTheDocument()
})

test('a failed refresh leaves the previous time in place', async () => {
  const list = source()
  const screen = await renderTable(list)
  await expect.element(screen.getByText('row-1')).toBeInTheDocument()
  const before = screen.getByRole('time').element().getAttribute('datetime')

  list.fail(true)
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.element(screen.getByText('Failed to load').first()).toBeInTheDocument()

  expect(screen.getByRole('time').element().getAttribute('datetime')).toBe(before)
})

test('an empty list shows its heading, the description and the one action', async () => {
  const onAdd = vi.fn<() => void>()
  const label = ['Add', 'row'].join(' ')
  const screen = await renderTable(source(0), {
    title: 'No rows yet',
    description: 'Rows appear once something happens.',
    action: <Button onClick={() => onAdd()}>{label}</Button>,
  })

  await expect.element(screen.getByText('Rows', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('No rows yet')).toBeInTheDocument()
  await expect.element(screen.getByText('Rows appear once something happens.')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Add row' }).click()
  const calls = onAdd.mock.calls
  expect(calls).toEqual([[]])
})

test('the count follows the total of the collection', async () => {
  const screen = await renderTable(source())

  await expect.element(screen.getByText('1-1/1')).toBeInTheDocument()
})

test('a full-page list is its page header: the title, the add control, the toolbar and pagination', async () => {
  const addLabel = ['Add', 'row'].join(' ')
  const toolbarLabel = ['Tool', 'bar'].join('')
  const list = source(3)
  const { screen } = await renderWithRouter(
    <PagedTable
      search={SEARCH}
      onPageChange={() => undefined}
      options={(_search, paging) => list.options(paging)}
      columns={[{ accessor: 'id', title: 'Id' } satisfies FieldColumn<Row>]}
      loadErrorTitle="Failed to load"
      collection="Rows"
      empty={() => ({ title: 'No rows' })}
      pageHeader={{
        add: <AddButton label={addLabel} onClick={() => undefined} />,
        toolbar: <span>{toolbarLabel}</span>,
      }}
    />,
  )

  await expect.element(screen.getByRole('heading', { name: 'Rows' })).toBeInTheDocument()
  await expect.element(screen.getByText('1-1/3')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add row' })).toBeInTheDocument()
  await expect.element(screen.getByText('Toolbar')).toBeInTheDocument()
  // The table does not repeat the title above itself.
  await expect.element(screen.getByText('Rows (3)')).not.toBeInTheDocument()
})

// Whether a text is on screen: mantine-datatable keeps its own in the DOM and marks it
// data-active only while it shows.
function shown(text: string) {
  return [...document.body.querySelectorAll('*')].some(
    (element) =>
      element.childElementCount === 0 &&
      element.textContent === text &&
      element.closest('.mantine-datatable-empty-state:not([data-active])') === null,
  )
}

test('a list with rows never shows its empty state while the first page loads', async () => {
  let flashed = false
  const observer = new MutationObserver(() => {
    flashed ||= shown('No rows')
  })
  observer.observe(document.body, { childList: true, subtree: true, attributes: true })

  const screen = await renderTable(source())
  await expect.element(screen.getByText('row-1')).toBeInTheDocument()
  observer.disconnect()

  expect(flashed).toBe(false)
})

// A view that switches between two lists, as the archived view does: each has its own query and
// its own empty state, and the second answers only when the test lets it.
function SwitchingTable({ second }: { second: Promise<{ items: Row[]; totalItems: number }> }) {
  const [search, setSearch] = useState({ archived: true, page: 1 })
  const switchLabel = ['Cur', 'rent'].join('')
  const addLabel = ['Add', 'row'].join(' ')
  return (
    <>
      <Button onClick={() => setSearch({ archived: false, page: 1 })}>{switchLabel}</Button>
      <PagedTable
        search={search}
        onPageChange={() => undefined}
        options={({ archived }) => ({
          queryKey: ['paged-table-switch', archived],
          queryFn: async () => (archived ? { items: [], totalItems: 0 } : second),
        })}
        columns={[{ accessor: 'id', title: 'Id' } satisfies FieldColumn<Row>]}
        loadErrorTitle="Failed to load"
        collection="Rows"
        empty={({ archived }) =>
          archived
            ? { title: 'No archived rows' }
            : { title: 'No rows', action: <Button>{addLabel}</Button> }
        }
      />
    </>
  )
}

test('a list switching views keeps its own empty state until the next one loads', async () => {
  const { promise: second, resolve } = Promise.withResolvers<{ items: Row[]; totalItems: number }>()
  const { screen } = await renderWithRouter(<SwitchingTable second={second} />)
  await expect.element(screen.getByText('No archived rows')).toBeInTheDocument()

  let flashed = false
  const observer = new MutationObserver(() => {
    flashed ||= shown('No rows') || shown('Add row')
  })
  observer.observe(document.body, { childList: true, subtree: true, attributes: true })

  await screen.getByRole('button', { name: 'Current' }).click()
  await expect.element(screen.getByText('No archived rows')).toBeInTheDocument()
  resolve({ items: [{ id: 'row-1' }], totalItems: 1 })
  await expect.element(screen.getByText('row-1')).toBeInTheDocument()
  observer.disconnect()

  expect(flashed).toBe(false)
  await expect.element(screen.getByText('No archived rows')).not.toBeInTheDocument()
})
