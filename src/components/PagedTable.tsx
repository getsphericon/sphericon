import { EmptyState, Stack, Text, VisuallyHidden } from '@mantine/core'
import type { TitleOrder } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import type { DataGridColumnDef, UseDataGridOptions } from '@mantine/data-grid'
import { hashKey, useQuery } from '@tanstack/react-query'
import type { QueryKey, UseQueryOptions } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { functionalUpdate } from '@tanstack/react-table'
import type {
  ColumnVisibilityState,
  RowData,
  RowSelectionState,
  SortingState,
  Updater,
} from '@tanstack/react-table'
import { omit, pick } from 'es-toolkit'
import { useState } from 'react'
import type { ReactElement, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { SortDirection } from '../generated/site-orval/models.ts'
import { columnFilters as columnFiltersOf, filterValues } from '../utils/columnFilters.ts'
import { serverPage } from '../utils/serverPage.ts'
import { ApiErrorAlert } from './ApiErrorAlert.tsx'
import { DataTable } from './DataTable.tsx'
import type { RowClick } from './DataTable.tsx'
import type { PageConcept } from './pageConcepts.ts'
import { PageHeader } from './PageHeader.tsx'
import { PageTabs } from './PageTabs.tsx'
import type { PageTabSet } from './pageTabSets.ts'
import { QueryBoundary } from './QueryBoundary.tsx'
import { RelativeTime } from './RelativeTime.tsx'
import { useTableSearch } from './useTableSearch.tsx'

interface Page {
  items: object[]
  page: number
  pageSize: number
  totalItems: number
}

interface PagedTableProps<TPage extends Page, TError, TKey extends QueryKey> {
  // The generated list query with the route's canonical parameters, which the route's loader
  // loads first, and the move to another page (a navigation with withPage).
  options: UseQueryOptions<TPage, TError, TPage, TKey>
  onPageChange: (page: number) => void
  columns: DataGridColumnDef<TPage['items'][number]>[]
  loadErrorTitle: string
  // The title of the page or embedded collection.
  collection: string
  showToolbarTitle?: boolean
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
  // What stands between the page header and the table: a job that is changing the list.
  notice?: ReactNode
  // The grid's text search of a list embedded in a page or a drawer that has its title already (no
  // `pageHeader`): a DataGrid.GlobalFilter, first in the table toolbar.
  searchField?: ReactNode
  // The page's own switches (Live, machine events) in the table's toolbar, after its filters.
  switches?: ReactNode
  // The actions on the table besides Refresh (an export of its rows, a delete of all), each a
  // TableToolbarAction in its toolbar, of a list with or without a page header.
  tableActions?: ReactNode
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
  // A list with actions on several of its records: each row gets a checkbox, the header's selects
  // the rows of the page, and `bar` draws the actions on the ticked ones (docs/standards/ui.md,
  // "Lists and tables"). Another page, order, filter or text search clears the selection.
  selection?: NoInfer<Selection<TPage['items'][number]>> | undefined
}

interface Selection<T> {
  rowId: (record: T) => string
  bar: (selected: Selected<T>) => ReactNode
}

// What is selected in a list, and the changes of it its bar offers.
export interface Selected<T> {
  // The ticked rows of the page.
  records: T[]
  // How many records everything the list's filters match is, once the person extended the selection
  // to it (`selectAll`); undefined while the selection is the ticked rows.
  allCount: number | undefined
  // Extends the selection to everything the filters match; undefined unless the whole page is
  // ticked and the list holds more than it.
  selectAll: { total: number; select: () => void } | undefined
  // Takes the rows of the ids out of the selection: an action that succeeded unticks the rows it
  // was sent for, not the ones ticked while it ran.
  untick: (ids: string[]) => void
}

// The column a list is sorted by (its accessor) and the direction, with the change of either.
interface Sort {
  // Absent while the list is in an order no column shows.
  column: string | undefined
  direction: SortDirection
  onChange: (column: string, direction: SortDirection) => void
  // Given for such a list: the grid's third click then takes the order off, as it does by default.
  onClear?: () => void
}

interface PageHeaderSlots {
  // The list shares its entry of the navigation with other pages: the entry's name heads it, and
  // their tabs stand under the header.
  tabs?: PageTabSet
  order?: TitleOrder
  trail?: ReactElement | ReactElement[]
  description?: PageConcept
  add?: ReactNode
  search?: ReactNode
  toolbar?: ReactNode
}

// A server-paged DataGrid over a generated list query: owns the page, the load states and the
// error alert, so a list page only describes its columns. The list is preloaded by its route (the
// router keeps the page on screen until the next list is in), so the grid shows its skeleton rows
// only for a list the route did not preload, and keeps no previous data. Only a failed first load
// is the boundary's. The page, the order and the filters live in the route's search, so they are
// linkable and Back returns to them; the grid holds none of its own. A link that changes the list
// (a filter, the Archived chip) sets the first page, which the route leaves out of the URL.
export function PagedTable<TPage extends Page, TError, TKey extends QueryKey>(
  props: PagedTableProps<TPage, TError, TKey>,
) {
  const { collection, pageHeader, notice, loadErrorTitle } = props
  const body = (
    <>
      {notice}
      {/* The list reads with useQuery, which never suspends: the fallback is never shown. */}
      <QueryBoundary fallback={null} errorTitle={loadErrorTitle}>
        <PagedTableBody {...props} />
      </QueryBoundary>
    </>
  )
  return (
    <Stack flex={1}>
      {pageHeader ? (
        <PageHeader
          title={pageHeader.tabs?.title ?? collection}
          order={pageHeader.order ?? 1}
          description={pageHeader.description}
          {...(pageHeader.trail && { trail: pageHeader.trail })}
        >
          {pageHeader.add}
        </PageHeader>
      ) : null}
      {pageHeader?.tabs ? <PageTabs set={pageHeader.tabs}>{body}</PageTabs> : body}
    </Stack>
  )
}

// The grid's sorting, which the server does.
function gridSort(sort: Sort) {
  const sorting: SortingState = sort.column
    ? [{ id: sort.column, desc: sort.direction === 'desc' }]
    : []
  return {
    manualSorting: true,
    sorting,
    enableSortingRemoval: sort.onClear !== undefined,
    enableMultiSort: false,
    onSortingChange: (update: Updater<SortingState>) => {
      const [next] = functionalUpdate(update, sorting)
      if (next) {
        sort.onChange(next.id, next.desc ? 'desc' : 'asc')
      } else {
        sort.onClear?.()
      }
    },
  }
}

// The rows of the list with its toolbar and pagination, or its empty state.
function PagedTableBody<TPage extends Page, TError, TKey extends QueryKey>({
  options,
  empty,
  loadErrorTitle,
  columns,
  rowClick,
  onPageChange,
  sort,
  search,
  columnVisibility,
  collection,
  pageHeader,
  searchField,
  showToolbarTitle = true,
  switches,
  tableActions,
  selection,
}: PagedTableProps<TPage, TError, TKey>) {
  const { t } = useTranslation()
  const list = useQuery({
    ...options,
    // A failed first load goes to the QueryBoundary; a failed refresh keeps the rows under its
    // alert.
    throwOnError: (_error, query) => query.state.data === undefined,
  })
  const records: TPage['items'][number][] = list.data?.items ?? []
  const rows = useRowSelection(selection, {
    listKey: hashKey(options.queryKey),
    records,
    total: list.data?.totalItems ?? 0,
  })
  const navigate = useNavigate()
  // A change of the grid's search, which starts again from the first page.
  const changeSearch = (patch: Record<string, unknown>) =>
    void navigate({ to: '.', search: (prev) => ({ ...prev, ...patch, page: 1 }), replace: true })
  // The grid's text search is typed faster than a navigation lands: the field shows what is typed
  // and the route gets it 300 ms after the last keystroke (useTableSearch).
  const term = searchTerm(search)
  const text = useTableSearch(term, (next) => changeSearch({ search: next }))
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
      {list.isError ? (
        <ApiErrorAlert error={list.error} title={loadErrorTitle} severity="warning" />
      ) : null}
      <DataTable<TPage['items'][number]>
        // The table is named by its collection, whether or not a page header shows the title.
        // Keep the rows visible while their search is pending, with the toolbar still interactive.
        attributes={{ table: { 'aria-label': collection }, tbody: { inert: text.pending } }}
        rowClick={rowClick}
        data={records}
        columns={columns}
        {...rows.table}
        loading={text.pending || list.isFetching}
        loadingVariant="bar"
        options={{
          // The grid pages once the list has come: on the first load it shows its default count
          // of skeleton rows, where a page's would be none.
          ...(list.data && serverPage(list.data, onPageChange)),
          ...(sort && gridSort(sort)),
          ...(search &&
            gridSearch(pick(search, ids), text, (filters) =>
              changeSearch({ ...unfiltered, ...filters }),
            )),
          ...(columnVisibility && { columnVisibility }),
          ...rows.options,
        }}
        // Zero results of a search or filter is the shared no-match state of DataTable.
        noMatch={{
          active: searched,
          onClear: () => changeSearch({ ...unfiltered, search: undefined }),
        }}
        emptyState={
          <EmptyState title={empty.title} description={empty.description}>
            {empty.action ? <EmptyState.Actions>{empty.action}</EmptyState.Actions> : null}
          </EmptyState>
        }
        refreshQueryKey={options.queryKey}
        toolbarFilter={
          <>
            {pageHeader ? pageHeader.search : searchField}
            {pageHeader?.toolbar}
            {!pageHeader && showToolbarTitle ? <Text variant="strong">{collection}</Text> : null}
            <DataGrid.ClearFilters />
          </>
        }
        switches={switches}
        tableActions={tableActions}
      >
        {list.data ? <DataGrid.Footer withPageSize={false} /> : null}
      </DataTable>
      {rows.bar}
    </>
  )
}

// The rows ticked in the list `listKey` names, and whether the selection was extended to everything
// its filters match. Any change of the ticks ends the extension.
interface Ticked {
  listKey: string
  rows: RowSelectionState
  all: boolean
}

// useRowSelection holds the rows ticked in the list `listKey` names and hands the grid its part of
// them. They belong to the list they were ticked in, so another one starts with none.
function useRowSelection<T extends RowData>(
  selection: Selection<T> | undefined,
  { listKey, records, total }: { listKey: string; records: T[]; total: number },
): {
  table: { getRowId?: (record: T) => string }
  options: Pick<UseDataGridOptions<T>, 'withRowSelection' | 'rowSelection' | 'onRowSelectionChange'>
  bar: ReactNode
} {
  const none: Ticked = { listKey, rows: {}, all: false }
  const [ticked, setTicked] = useState(none)
  if (ticked.listKey !== listKey) {
    setTicked(none)
  }
  if (!selection) {
    return { table: {}, options: {}, bar: null }
  }
  const picked = records.filter((record) => ticked.rows[selection.rowId(record)])
  const wholePage = picked.length > 0 && picked.length === records.length
  return {
    table: { getRowId: selection.rowId },
    options: {
      withRowSelection: true,
      rowSelection: ticked.rows,
      onRowSelectionChange: (update) =>
        setTicked({ listKey, rows: functionalUpdate(update, ticked.rows), all: false }),
    },
    bar: selection.bar({
      records: picked,
      // Kept when a refresh brings the page a new row: everything the filters match includes it.
      allCount: ticked.all && picked.length > 0 ? total : undefined,
      selectAll:
        wholePage && !ticked.all && total > records.length
          ? { total, select: () => setTicked((now) => ({ ...now, all: true })) }
          : undefined,
      untick: (ids) => setTicked((now) => ({ ...now, rows: omit(now.rows, ids), all: false })),
    }),
  }
}

function searchTerm(search: Record<string, unknown> | undefined) {
  return typeof search?.search === 'string' ? search.search : undefined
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
