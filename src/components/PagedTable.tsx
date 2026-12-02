import { EmptyState, Group, Stack, Text, VisuallyHidden } from '@mantine/core'
import { hashKey, useSuspenseQuery } from '@tanstack/react-query'
import type { QueryKey, UseSuspenseQueryOptions } from '@tanstack/react-query'
import type { DataTableColumn, DataTableSortProps } from 'mantine-datatable'
import { useDeferredValue, ViewTransition } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { SortDirection } from '../generated/site/types.gen.ts'
import { usePaginationText } from '../hooks/usePaginationText.ts'
import type { ApiErrorLike } from '../utils/apiErrors.ts'
import { ApiErrorAlert } from './ApiErrorAlert.tsx'
import { CenteredEmptyState } from './CenteredEmptyState.tsx'
import { DataTable } from './DataTable.tsx'
import { PageHeader } from './PageHeader.tsx'
import { QueryBoundary } from './QueryBoundary.tsx'
import { RelativeTime } from './RelativeTime.tsx'
import { TableSkeleton } from './Skeletons.tsx'
import { RouteFilterReset } from './TableFilters.tsx'
import { TableRefresh } from './TableRefresh.tsx'

interface Page {
  items: object[]
  totalItems: number
}

// The route's search a list is built from: its page, view and filters.
interface ListSearch {
  page?: number | undefined
}

interface EmptyStateContent {
  title: string
  description?: string
  action?: ReactNode
}

interface PagedTableProps<
  TSearch extends ListSearch,
  TPage extends Page,
  TError extends ApiErrorLike,
  TKey extends QueryKey,
> {
  // The route's search, as `useSearch` returns it, and the move to another page (a navigation with
  // withPage). The list and its empty state are built from it, so the two always describe the same
  // list.
  search: TSearch
  onPageChange: (page: number) => void
  // The generated list query options of the search, called with the page to load.
  options: (
    search: TSearch,
    paging: { page: number; pageSize: number },
  ) => UseSuspenseQueryOptions<TPage, TError, TPage, TKey>
  columns: DataTableColumn<TPage['items'][number]>[]
  pageSize?: number
  loadErrorTitle: string
  // The title of the page or embedded collection.
  collection: string
  // What the table of the search shows when it has no rows: a heading naming the state, a
  // description only when it says why or what to do, and one action. An empty list invites the
  // create action; zero results from a filter offer to clear it (docs/standards/ui.md, "Empty
  // states").
  empty: (search: TSearch) => EmptyStateContent
  // Opens the clicked row; the rows then highlight on hover.
  onRowClick?: (record: TPage['items'][number]) => void
  // A list that is the whole page puts its page header here (Cloudscape's full-page table): the
  // collection's name is the page title with `add` (an AddButton, AddButtonLink or AddMenu) beside
  // it, so the table does not repeat the title. The view and search share the table toolbar.
  pageHeader?: PageHeaderSlots
  // The order the server sorts the whole collection in, from the route's search, and the change of
  // it from a sortable column's header; a new order starts again from the first page.
  sort?: Sort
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
  // in its toolbar.
  tableActions?: ReactNode
  draft?: string
  onClearDraft?: () => void
  view?: ReactNode
  search?: ReactNode
  toolbar?: ReactNode
}

// A server-paged mantine-datatable over a generated list query: owns the page, the load
// states and the error alert, so a list page only describes its columns. The page lives in the
// route's `page` search param, so it is linkable and Back returns to it; a link that changes the
// list (a filter, the archived view) leaves the param out and lands on the first page.
export function PagedTable<
  TSearch extends ListSearch,
  TPage extends Page,
  TError extends ApiErrorLike,
  TKey extends QueryKey,
>({
  search,
  options,
  pageSize = 10,
  loadErrorTitle,
  collection,
  empty,
  pageHeader,
  ...table
}: PagedTableProps<TSearch, TPage, TError, TKey>) {
  // The header answers a new page, view or filter at once; the list reads a deferred copy of the
  // search, so while the new list loads (it suspends in the deferred render) the one on screen
  // stays, its rows or its empty state, and a transition cross-fades them when it arrives.
  const shown = useDeferredValue(search)
  const page = shown.page ?? 1
  const listOptions = options(shown, { page, pageSize })
  // Another list loads in place of the one shown; a change of the search that leaves the list as
  // it is (a dialog's param) loads nothing.
  const switching =
    hashKey(options(search, { page: search.page ?? 1, pageSize }).queryKey) !==
    hashKey(listOptions.queryKey)

  return (
    // It grows into the page's free height, so an empty list's state sits in the page's middle.
    <Stack flex={1}>
      <PagedTableHeader
        collection={collection}
        pageHeader={pageHeader}
        queryKey={listOptions.queryKey}
      />
      <QueryBoundary fallback={<TableSkeleton />} errorTitle={loadErrorTitle}>
        <PagedTableBody
          {...table}
          options={listOptions}
          empty={empty(shown)}
          page={page}
          pageSize={pageSize}
          loadErrorTitle={loadErrorTitle}
          switching={switching}
        />
      </QueryBoundary>
    </Stack>
  )
}

// The rows of the list shown, or its empty state, once its page has loaded.
function PagedTableBody<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey>({
  options,
  empty,
  page,
  pageSize,
  loadErrorTitle,
  switching,
  columns,
  onRowClick,
  onPageChange,
  sort,
}: Pick<
  PagedTableProps<ListSearch, TPage, TError, TKey>,
  'columns' | 'onRowClick' | 'onPageChange' | 'sort' | 'loadErrorTitle'
> & {
  options: UseSuspenseQueryOptions<TPage, TError, TPage, TKey>
  empty: EmptyStateContent
  page: number
  pageSize: number
  // Another list is loading in its place.
  switching: boolean
}) {
  const { t } = useTranslation()
  const paginationText = usePaginationText()
  const list = useSuspenseQuery(options)
  const { items, totalItems } = list.data
  const sortProps: DataTableSortProps<TPage['items'][number]> = sort
    ? {
        sortStatus: { columnAccessor: sort.column, direction: sort.direction },
        onSortStatusChange: (next) => sort.onChange(String(next.columnAccessor), next.direction),
      }
    : {}
  const emptyActions = empty.action ? <EmptyState.Actions>{empty.action}</EmptyState.Actions> : null

  return (
    <>
      {/* The time of the last successful fetch (a failed refresh leaves it), announced politely
          each time it changes, so a screen reader hears that the refresh landed. */}
      <VisuallyHidden component="output" aria-live="polite">
        {t(($) => $.table.updated)}{' '}
        <RelativeTime value={new Date(list.dataUpdatedAt).toISOString()} />
      </VisuallyHidden>
      {/* A failed refresh keeps the rows under the alert; a failed first load is the boundary's. */}
      {list.isError ? <ApiErrorAlert error={list.error} title={loadErrorTitle} /> : null}
      {/* A list with nothing in it shows its empty state in place of the table, centered in the
          page. It is the total that says so, not the page: a later page can come back empty while
          the list is not, and its table keeps the pagination back. */}
      {totalItems === 0 ? (
        <CenteredEmptyState title={empty.title} description={empty.description}>
          {emptyActions}
        </CenteredEmptyState>
      ) : (
        <ViewTransition>
          <DataTable<TPage['items'][number]>
            minHeight={items.length > 0 ? 0 : 200}
            withTableBorder
            // Striped, so the eye keeps its row across the columns (docs/standards/ui.md).
            striped
            // A table wider than the page scrolls sideways; a keyboard reaches the scroll through its focus.
            {...(onRowClick
              ? { highlightOnHover: true, onRowClick: ({ record }) => onRowClick(record) }
              : {})}
            {...sortProps}
            records={items}
            columns={columns}
            totalRecords={totalItems}
            paginationText={paginationText}
            recordsPerPage={pageSize}
            page={page}
            onPageChange={onPageChange}
            fetching={switching || list.isFetching}
            emptyState={
              <EmptyState title={empty.title} description={empty.description}>
                {emptyActions}
              </EmptyState>
            }
          />
        </ViewTransition>
      )}
    </>
  )
}

// The rows above the table. A full-page list puts its page header first, the collection's name as
// the title and the add control at its right, then its toolbar: view, search and filters at the
// left, the table's actions as icons at the right (filter reset, `tableActions`, Refresh). Embedded
// lists name the collection where the toolbar goes.
function PagedTableHeader({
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
      {pageHeader ? <PageHeader title={collection} add={pageHeader.add} /> : null}
      <Group justify="space-between" gap="xs" wrap={pageHeader?.search ? 'wrap' : 'nowrap'}>
        {(pageHeader?.view || pageHeader?.search) && (
          <Group gap="xs" w={{ base: pageHeader.search ? '100%' : 'auto', sm: 'auto' }}>
            {pageHeader.view}
            {pageHeader.search}
          </Group>
        )}
        <Group gap="xs" wrap="nowrap" flex={1} miw={0}>
          {pageHeader ? pageHeader.toolbar : <Text fw={600}>{collection}</Text>}
        </Group>
        <Group gap="xs">
          <RouteFilterReset draft={pageHeader?.draft} onClearDraft={pageHeader?.onClearDraft} />
          {pageHeader?.tableActions}
          <TableRefresh queryKey={queryKey} />
        </Group>
      </Group>
    </>
  )
}
