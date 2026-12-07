import { EmptyState, Stack, Text, VisuallyHidden } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import type { DataGridColumnDef, UseDataGridOptions } from '@mantine/data-grid'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import type { QueryKey, UseQueryOptions } from '@tanstack/react-query'
import { functionalUpdate } from '@tanstack/react-table'
import type { ColumnFiltersState, PaginationState, SortingState } from '@tanstack/react-table'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { SortDirection } from '../generated/site/types.gen.ts'
import type { ApiErrorLike } from '../utils/apiErrors.ts'
import { ApiErrorAlert } from './ApiErrorAlert.tsx'
import { DataTable } from './DataTable.tsx'
import type { RowClick } from './DataTable.tsx'
import { PageHeader } from './PageHeader.tsx'
import { QueryBoundary } from './QueryBoundary.tsx'
import { RelativeTime } from './RelativeTime.tsx'
import { RouteFilterReset } from './TableFilters.tsx'
import { TableRefresh } from './TableRefresh.tsx'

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
  loadErrorTitle: string
  // The title of the page or embedded collection.
  collection: string
  // What the table shows when it has no rows: a heading naming the state, a description only when
  // it says why or what to do, and one action. An empty list invites the create action; zero
  // results from a filter offer to clear it (docs/standards/ui.md, "Empty states").
  empty: {
    title: string
    description?: string
    action?: ReactNode
  }
  // What a click on a row does (DataTable's RowClick); a clickable row highlights on hover.
  rowClick: NoInfer<RowClick<TPage['items'][number]>>
  // A list that is the whole page puts its page header here (Cloudscape's full-page table): the
  // collection's name is the page title with `add` (an AddButton, AddButtonLink or AddSplitButton) beside
  // it, so the table does not repeat the title. The view and search share the table toolbar.
  pageHeader?: PageHeaderSlots | undefined
  // The order the server sorts the whole collection in, from the route's search, and the change of
  // it from a sortable column's header; a new order starts again from the first page.
  sort?: Sort
  // The filters of the list's columns, from the route's search, and the change of them from the
  // grid's filters (a DataGrid.SelectFilter in the toolbar); a new filter starts again from the
  // first page.
  filters?: Filters
}

interface Filters {
  value: ColumnFiltersState
  onChange: (next: ColumnFiltersState) => void
}

// The column a list is sorted by (its accessor) and the direction, with the change of either.
interface Sort {
  column: string
  direction: SortDirection
  onChange: (column: string, direction: SortDirection) => void
}

interface PageHeaderSlots {
  add?: ReactNode
  // The actions on the table besides Refresh (an export of its rows), each a TableToolbarAction
  // in its toolbar. The toolbar is the grid's, so a DataGrid.SelectFilter goes in it.
  tableActions?: ReactNode
  draft?: string
  onClearDraft?: () => void
  view?: ReactNode
  search?: ReactNode
  toolbar?: ReactNode
}

// A server-paged DataGrid over a generated list query: owns the page, the load states and the
// error alert, so a list page only describes its columns. The grid stays on screen while its list
// loads, so its toolbar (the search, the filters) takes input from the start: it shows its skeleton
// rows on the first load, and the rows it has under its loading bar while another page, order or
// filter loads (TanStack Query's keepPreviousData). Only a failed first load is the boundary's. The page, the order and the filters live
// in the route's search, so they are linkable and Back returns to them; the grid holds none of its
// own. A link that changes the list (a filter, the archived view) sets the first page, which the
// route leaves out of the URL.
export function PagedTable<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey>({
  collection,
  pageHeader,
  loadErrorTitle,
  ...table
}: PagedTableProps<TPage, TError, TKey>) {
  return (
    <Stack flex={1}>
      {pageHeader ? <PageHeader title={collection}>{pageHeader.add}</PageHeader> : null}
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
  rowClick,
  onPageChange,
  sort,
  filters,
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
          ...(filters && {
            manualFiltering: true,
            columnFilters: filters.value,
            onColumnFiltersChange: (update) =>
              filters.onChange(functionalUpdate(update, filters.value)),
          }),
        }}
        emptyState={
          <EmptyState title={empty.title} description={empty.description}>
            {empty.action ? <EmptyState.Actions>{empty.action}</EmptyState.Actions> : null}
          </EmptyState>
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
// and the add control at its right, then this toolbar: view, search and filters at the left, the
// table's actions as icons at the right (filter reset, `tableActions`, Refresh), past the toolbar's
// spacer. Embedded lists name the collection where the filters go.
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
      {pageHeader?.view}
      {pageHeader?.search}
      {pageHeader ? pageHeader.toolbar : <Text fw={600}>{collection}</Text>}
      {/* The grid toolbar's own spacer, which its default toolbar puts before its actions. */}
      <div data-toolbar-spacer />
      <RouteFilterReset draft={pageHeader?.draft} onClearDraft={pageHeader?.onClearDraft} />
      {pageHeader?.tableActions}
      <TableRefresh queryKey={queryKey} />
    </>
  )
}
