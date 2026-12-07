import { Button } from '@mantine/core'
import type { QueryClient } from '@tanstack/react-query'
import {
  createMemoryHistory,
  createRootRouteWithContext,
  createRoute,
  createRouter,
  RouterProvider,
  useRouter,
} from '@tanstack/react-router'
import type { ComponentProps } from 'react'
import { expect, test, vi } from 'vitest'
import { z } from 'zod'

import { makeQueryClient, renderWithProviders } from '../test/renderWithProviders.tsx'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { preload } from '../utils/preload.ts'
import type { FieldColumn } from '../utils/tableColumns.ts'
import { PagedTable } from './PagedTable.tsx'
import { AddButton } from './PageHeader.tsx'

interface Row {
  id: string
}

interface RowsPage {
  items: Row[]
  page: number
  pageSize: number
  totalItems: number
}

const rowsPage = (items: Row[], totalItems = items.length): RowsPage => ({
  items,
  page: 1,
  pageSize: 10,
  totalItems,
})

interface Source {
  // What each load answered, in order: the row it named, or `boom` for a failure.
  answers: string[]
  fail: (value: boolean) => void
  options: {
    queryKey: string[]
    queryFn: () => Promise<RowsPage>
  }
}

// A list that answers with a row naming the load, and fails on demand.
function source(rows = 1): Source {
  const answers: string[] = []
  let failing = false
  // The server of the list: its state is not the query's, as a real server's is not.
  const load = async () => {
    const id = `row-${answers.length + 1}`
    answers.push(failing ? 'boom' : id)
    // Settled a tick later, as a request is.
    await Promise.resolve()
    if (failing) {
      throw new Error('boom')
    }
    return rowsPage(rows ? [{ id }] : [], rows)
  }
  return {
    answers,
    fail: (value) => {
      failing = value
    },
    options: { queryKey: ['paged-table-test'], queryFn: load },
  }
}

async function renderTable(
  list: Source,
  empty: ComponentProps<typeof PagedTable>['empty'] = { title: 'No rows' },
) {
  const { screen } = await renderWithRouter(
    <PagedTable
      rowClick="none"
      onPageChange={() => undefined}
      options={list.options}
      columns={[{ accessor: 'id', title: 'Id' } satisfies FieldColumn<Row>]}
      loadErrorTitle="Failed to load"
      collection="Rows"
      empty={empty}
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
  await expect.element(screen.getByRole('time')).not.toHaveAttribute('datetime', before)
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

  await expect.element(screen.getByText('Failed to load')).toBeInTheDocument()
  await expect.element(screen.getByText('row-1')).not.toBeInTheDocument()
})

test('a failed refresh leaves the previous time in place', async () => {
  const list = source()
  const screen = await renderTable(list)
  await expect.element(screen.getByText('row-1')).toBeInTheDocument()
  const before = screen.getByRole('time').element().getAttribute('datetime')

  list.fail(true)
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.element(screen.getByText('Failed to load')).toBeInTheDocument()

  await expect.element(screen.getByRole('time')).toHaveAttribute('datetime', before)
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

// mantine-datatable renders its empty state under the rows too, only faded out: an action in it
// would stay in the page, unseen but reached by Tab and read by a screen reader.
test('a list with rows holds no hidden empty state', async () => {
  const label = ['Add', 'row'].join(' ')
  const screen = await renderTable(source(), {
    title: 'No rows yet',
    action: <Button onClick={() => undefined}>{label}</Button>,
  })

  await expect.element(screen.getByText('row-1')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add row' })).not.toBeInTheDocument()
  await expect.element(screen.getByText('No rows yet')).not.toBeInTheDocument()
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
      rowClick="none"
      onPageChange={() => undefined}
      options={list.options}
      columns={[{ accessor: 'id', title: 'Id' } satisfies FieldColumn<Row>]}
      loadErrorTitle="Failed to load"
      collection="Rows"
      empty={{ title: 'No rows' }}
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

// A list route on a real router, as the app's are: the loader loads the list of the search and the
// page reads the same query. The archived view is empty; the live list answers when the test lets
// it.
async function renderArchivableList(live: Promise<RowsPage>) {
  const queryClient = makeQueryClient()
  // The server of the list: the live list answers when the test lets it.
  const answer = async (archived: boolean) => (archived ? rowsPage([]) : live)
  const listQuery = (archived: boolean) => ({
    queryKey: ['paged-table-archivable', String(archived)],
    queryFn: async () => answer(archived),
  })
  const currentLabel = ['Cur', 'rent'].join('')
  const addLabel = ['Add', 'row'].join(' ')
  const archivedSearch = z.object({ archived: z.boolean().optional() })
  const root = createRootRouteWithContext<{ queryClient: QueryClient }>()()
  const list = createRoute({
    getParentRoute: () => root,
    path: '/list',
    validateSearch: archivedSearch,
    loaderDeps: ({ search }) => search,
    loader: async ({ context, deps }) => {
      await preload(context.queryClient, listQuery(deps.archived ?? false))
    },
    component: function List() {
      // The app's router is the registered one, so this route's search is read through its schema.
      const { archived = false } = archivedSearch.parse(list.useSearch())
      const { history } = useRouter()
      return (
        <>
          <Button onClick={() => history.push('/list')}>{currentLabel}</Button>
          <PagedTable
            rowClick="none"
            onPageChange={() => undefined}
            options={listQuery(archived)}
            columns={[{ accessor: 'id', title: 'Id' } satisfies FieldColumn<Row>]}
            loadErrorTitle="Failed to load"
            collection="Rows"
            empty={
              archived
                ? { title: 'No archived rows' }
                : { title: 'No rows', action: <Button>{addLabel}</Button> }
            }
          />
        </>
      )
    },
  })
  const router = createRouter({
    routeTree: root.addChildren([list]),
    history: createMemoryHistory({ initialEntries: ['/list?archived=true'] }),
    context: { queryClient },
  })
  return renderWithProviders(<RouterProvider router={router} />, queryClient)
}

test('a list switching views keeps its own empty state until the next one loads', async () => {
  const { promise: live, resolve } = Promise.withResolvers<RowsPage>()
  const screen = await renderArchivableList(live)
  await expect.element(screen.getByText('No archived rows')).toBeInTheDocument()

  let flashed = false
  const observer = new MutationObserver(() => {
    flashed ||= shown('No rows') || shown('Add row')
  })
  observer.observe(document.body, { childList: true, subtree: true, attributes: true })

  await screen.getByRole('button', { name: 'Current' }).click()
  await expect.element(screen.getByText('No archived rows')).toBeInTheDocument()
  resolve(rowsPage([{ id: 'row-1' }]))
  await expect.element(screen.getByText('row-1')).toBeInTheDocument()
  observer.disconnect()

  expect(flashed).toBe(false)
  await expect.element(screen.getByText('No archived rows')).not.toBeInTheDocument()
})
