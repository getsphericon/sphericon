import { Button, EmptyState, Stack, Text, VisuallyHidden } from '@mantine/core'
import type { TitleOrder } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import type { DataGridColumnDef, DataGridProps, UseDataGridOptions } from '@mantine/data-grid'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import type { QueryKey, UseQueryOptions } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { functionalUpdate } from '@tanstack/react-table'
import type {
  ColumnVisibilityState,
  PaginationState,
  RowData,
  SortingState,
} from '@tanstack/react-table'
import { pick } from 'es-toolkit'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { SortDirection } from '../generated/site/types.gen.ts'
import type { ApiErrorLike } from '../utils/apiErrors.ts'
import { columnFilters as columnFiltersOf, filterValues } from '../utils/columnFilters.ts'
import { ApiErrorAlert } from './ApiErrorAlert.tsx'
import { DataTable } from './DataTable.tsx'
import type { RowClick } from './DataTable.tsx'
import { PageHeader } from './PageHeader.tsx'
import { QueryBoundary } from './QueryBoundary.tsx'
import { RelativeTime } from './RelativeTime.tsx'
import { TableRefresh } from './TableRefresh.tsx'
import { useTableSearch } from './useTableSearch.tsx'

interface Page {
  items: object[]
  page: number
  pageSize: number
  totalItems: number
}

interface PagedTableProps<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey> {
  // The list query of the route's search (src/utils/listQueries.ts), which the route's loader
  // loads first, and the move to another page (a navigation with withPage).
  options: UseQueryOptions<TPage, TError, TPage, TKey>
  onPageChange: (page: number) => void
  columns: DataGridColumnDef<TPage['items'][number]>[]
  tableLayout?: DataGridProps<TPage['items'][number]>['tableLayout']
  loadErrorTitle: string
  // The title of the page or embedded collection.
  collection: string
  // What the table shows when the list has no rows: a heading naming the state, a description only
  // when it says why or what to do, and one action, which invites the create action. Zero results
  // from the grid's search offer to clear it, which the table does itself (docs/standards/ui.md,
  // "Empty states").
  empty: {
    title: string
    description?: string
    action?: ReactNode
  }
  // What a click on a row does (DataTable's RowClick); a clickable row highlights on hover.
  rowClick: NoInfer<RowClick<TPage['items'][number]>>
  // A list that is the whole page puts its page header here (Cloudscape's full-page table): the
  // collection's name is the page title with `add` (an AddButton, AddButtonLink or AddSplitButton) beside
  // it, so the table does not repeat the title. The search and filters share the table toolbar.
  pageHeader?: PageHeaderSlots | undefined
  // The order the server sorts the whole collection in, from the route's search, and the change of
  // it from a sortable column's header; a new order starts again from the first page.
  sort?: Sort
  // The route's search, which holds the grid's text search and column filters keyed as the list's
  // query names them: the text search is `search`, a column's filter its column's id. The grid's
  // own DataGrid.GlobalFilter and filter chips navigate the route, and DataGrid.ClearFilters
  // resets the filters; a change starts again from the first page.
  search?: Record<string, unknown>
  // The grid's column visibility: a column hidden from the start still filters, so a property the
  // list filters by but does not show is a hidden column.
  columnVisibility?: ColumnVisibilityState
}

// The column a list is sorted by (its accessor) and the direction, with the change of either.
interface Sort {
  column: string
  direction: SortDirection
  onChange: (column: string, direction: SortDirection) => void
}

interface PageHeaderSlots {
  order?: TitleOrder
  add?: ReactNode
  // The actions on the table besides Refresh (an export of its rows), each a TableToolbarAction
  // in its toolbar.
  tableActions?: ReactNode
  search?: ReactNode
  toolbar?: ReactNode
}

// A server-paged DataGrid over a generated list query: owns the page, the load states and the
// error alert, so a list page only describes its columns. The grid stays on screen while its list
// loads, so its toolbar (the search, the filters) takes input from the start: it shows its skeleton
// rows on the first load, and the rows it has under its loading bar while another page, order or
// filter loads (TanStack Query's keepPreviousData). Only a failed first load is the boundary's. The page, the order and the filters live
// in the route's search, so they are linkable and Back returns to them; the grid holds none of its
// own. A link that changes the list (a filter, the Archived chip) sets the first page, which the
// route leaves out of the URL.
export function PagedTable<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey>({
  collection,
  pageHeader,
  loadErrorTitle,
  ...table
}: PagedTableProps<TPage, TError, TKey>) {
  return (
    <Stack flex={1}>
      {pageHeader ? (
        <PageHeader title={collection} order={pageHeader.order ?? 1}>
          {pageHeader.add}
        </PageHeader>
      ) : null}
      {/* The list reads with useQuery, which never suspends: the fallback is never shown. */}
      <QueryBoundary fallback={null} errorTitle={loadErrorTitle}>
        <PagedTableBody
          {...table}
          collection={collection}
          pageHeader={pageHeader}
          loadErrorTitle={loadErrorTitle}
        />
      </QueryBoundary>
    </Stack>
  )
}

// The rows of the list with its toolbar and pagination, or its empty state.
function PagedTableBody<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey>({
  options,
  empty,
  loadErrorTitle,
  columns,
  tableLayout,
  rowClick,
  onPageChange,
  sort,
  search,
  columnVisibility,
  collection,
  pageHeader,
}: PagedTableProps<TPage, TError, TKey>) {
  const { t } = useTranslation()
  const list = useQuery({
    ...options,
    placeholderData: keepPreviousData,
    // A failed first load goes to the QueryBoundary; a failed refresh keeps the rows under its
    // alert.
    throwOnError: (_error, query) => query.state.data === undefined,
  })
  const items = list.data?.items ?? []
  const sorting: SortingState = sort ? [{ id: sort.column, desc: sort.direction === 'desc' }] : []
  const navigate = useNavigate()
  // A change of the grid's search, which starts again from the first page.
  const changeSearch = (patch: Record<string, unknown>) =>
    void navigate({ to: '.', search: (prev) => ({ ...prev, ...patch, page: 1 }), replace: true })
  // The grid's text search is typed faster than a navigation lands: the field shows what is typed
  // and the route gets it 300 ms after the last keystroke (useTableSearch).
  const text = useTableSearch(
    typeof search?.search === 'string' ? search.search : undefined,
    (next) => changeSearch({ search: next }),
  )
  // The route's params of the grid's search: the text search and each filtering column's id.
  const ids = filterIds(columns)
  const unfiltered = Object.fromEntries(ids.map((id) => [id, undefined]))
  const searched = ['search', ...ids].some((key) => search?.[key] !== undefined)

  return (
    <>
      {/* The time of the last successful fetch (a failed refresh leaves it), announced politely
          each time it changes, so a screen reader hears that the refresh landed. */}
      <VisuallyHidden component="output" aria-live="polite">
        {list.data ? (
          <>
            {t(($) => $.table.updated)}{' '}
            <RelativeTime value={new Date(list.dataUpdatedAt).toISOString()} />
          </>
        ) : null}
      </VisuallyHidden>
      {/* A failed refresh keeps the rows under the alert; a failed first load is the boundary's. */}
      {list.isError ? <ApiErrorAlert error={list.error} title={loadErrorTitle} /> : null}
      <DataTable<TPage['items'][number]>
        // Striped, so the eye keeps its row across the columns (docs/standards/ui.md).
        striped
        rowClick={rowClick}
        data={items}
        columns={columns}
        {...(tableLayout && { tableLayout })}
        loading={list.isFetching}
        loadingVariant="bar"
        options={{
          // The grid pages once the list has come: on the first load it shows its default count
          // of skeleton rows, where a page's would be none.
          ...(list.data && serverPage(list.data, onPageChange)),
          ...(sort && {
            manualSorting: true,
            sorting,
            enableSortingRemoval: false,
            enableMultiSort: false,
            onSortingChange: (update) => {
              const [next] = functionalUpdate(update, sorting)
              if (next) {
                sort.onChange(next.id, next.desc ? 'desc' : 'asc')
              }
            },
          }),
          ...(search &&
            gridSearch(pick(search, ids), text, (filters) =>
              changeSearch({ ...unfiltered, ...filters }),
            )),
          ...(columnVisibility && { columnVisibility }),
        }}
        emptyState={
          searched ? (
            <EmptyState title={t(($) => $.table.noSearchResults)}>
              <EmptyState.Actions>
                <Button
                  variant="default"
                  onClick={() => changeSearch({ ...unfiltered, search: undefined })}
                >
                  {t(($) => $.table.clearFilter)}
                </Button>
              </EmptyState.Actions>
            </EmptyState>
          ) : (
            <EmptyState title={empty.title} description={empty.description}>
              {empty.action ? <EmptyState.Actions>{empty.action}</EmptyState.Actions> : null}
            </EmptyState>
          )
        }
      >
        {/* The grid places its toolbar by the element's type, so it is a child of its own. */}
        <DataGrid.Toolbar>
          <PagedTableToolbar
            collection={collection}
            pageHeader={pageHeader}
            queryKey={options.queryKey}
          />
        </DataGrid.Toolbar>
        {list.data ? <DataGrid.Footer withPageSize={false} /> : null}
      </DataTable>
    </>
  )
}

// The ids of the columns that filter (a `filterFn`), each the name of its filter in the route's
// search.
function filterIds<T extends RowData>(columns: DataGridColumnDef<T>[]): string[] {
  return columns.flatMap((column) => {
    if (!column.filterFn) {
      return []
    }
    const id = column.id ?? ('accessorKey' in column ? String(column.accessorKey) : undefined)
    return id === undefined ? [] : [id]
  })
}

// gridSearch is the grid's text search and column filters over the route's search: `filters` are
// the route's values of the filtering columns, and `onFilters` gets the grid's next ones.
function gridSearch<T extends RowData>(
  filters: Record<string, unknown>,
  text: { value: string; change: (text: string) => void },
  onFilters: (filters: Record<string, unknown>) => void,
): Pick<
  UseDataGridOptions<T>,
  | 'manualFiltering'
  | 'globalFilter'
  | 'onGlobalFilterChange'
  | 'columnFilters'
  | 'onColumnFiltersChange'
> {
  const columnFilters = columnFiltersOf(filters)
  return {
    manualFiltering: true,
    globalFilter: text.value,
    onGlobalFilterChange: (update) => text.change(functionalUpdate(update, text.value)),
    columnFilters,
    onColumnFiltersChange: (update) =>
      onFilters(filterValues(functionalUpdate(update, columnFilters))),
  }
}

// serverPage is the grid's pagination over the server's page of the list: the page shown, the
// total, and the move to another page.
function serverPage(
  { page, pageSize, totalItems }: Page,
  onPageChange: (page: number) => void,
): Pick<
  UseDataGridOptions<object>,
  'manualPagination' | 'pagination' | 'rowCount' | 'onPaginationChange'
> {
  const pagination: PaginationState = { pageIndex: page - 1, pageSize }
  return {
    manualPagination: true,
    pagination,
    rowCount: totalItems,
    onPaginationChange: (update) =>
      onPageChange(functionalUpdate(update, pagination).pageIndex + 1),
  }
}

// The toolbar above the rows, its items the grid toolbar's own, which wraps them on a narrow
// screen. A full-page list puts its page header above the grid, the collection's name as the title
// and the add control at its right, then this toolbar: search and filters at the left, the
// table's actions as icons at the right (`tableActions`, Refresh), past the toolbar's spacer.
// Embedded lists name the collection where the filters go. The grid's own Clear filters follows the
// filters, shown while one is set.
function PagedTableToolbar({
  collection,
  pageHeader,
  queryKey,
}: {
  collection: string
  pageHeader: PageHeaderSlots | undefined
  queryKey: QueryKey
}) {
  return (
    <>
      {pageHeader?.search}
      {pageHeader ? pageHeader.toolbar : <Text fw={600}>{collection}</Text>}
      <DataGrid.ClearFilters />
      {/* The grid toolbar's own spacer, which its default toolbar puts before its actions. */}
      <div data-toolbar-spacer />
      {pageHeader?.tableActions}
      <TableRefresh queryKey={queryKey} size="grid-toolbar" />
    </>
  )
}
