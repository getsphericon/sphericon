import { EmptyState, Group, Stack, Text, VisuallyHidden } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { QueryKey, UseSuspenseQueryOptions } from '@tanstack/react-query'
import type { DataTableColumn, DataTableSortProps } from 'mantine-datatable'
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
  page: number
  pageSize: number
  totalItems: number
}

interface PagedTableProps<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey> {
  // The list query of the route's search (src/utils/listQueries.ts), which the route's loader
  // loads first, and the move to another page (a navigation with withPage).
  options: UseSuspenseQueryOptions<TPage, TError, TPage, TKey>
  onPageChange: (page: number) => void
  columns: DataTableColumn<TPage['items'][number]>[]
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
  // Opens the clicked row; the rows then highlight on hover.
  onRowClick?: (record: TPage['items'][number]) => void
  // A list that is the whole page puts its page header here (Cloudscape's full-page table): the
  // collection's name is the page title with `add` (an AddButton, AddButtonLink or AddSplitButton) beside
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
// list (a filter, the archived view) sets the first page, which the route leaves out of the URL.
export function PagedTable<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey>({
  collection,
  pageHeader,
  loadErrorTitle,
  ...table
}: PagedTableProps<TPage, TError, TKey>) {
  return (
    // It grows into the page's free height, so an empty list's state sits in the page's middle.
    <Stack flex={1}>
      <PagedTableHeader
        collection={collection}
        pageHeader={pageHeader}
        queryKey={table.options.queryKey}
      />
      <QueryBoundary fallback={<TableSkeleton />} errorTitle={loadErrorTitle}>
        <PagedTableBody {...table} loadErrorTitle={loadErrorTitle} />
      </QueryBoundary>
    </Stack>
  )
}

// Nothing is the table's empty state while it has rows (see `emptyState` below).
function Nothing() {
  return null
}

// The rows of the list, or its empty state.
function PagedTableBody<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey>({
  options,
  empty,
  loadErrorTitle,
  columns,
  onRowClick,
  onPageChange,
  sort,
}: Omit<PagedTableProps<TPage, TError, TKey>, 'collection' | 'pageHeader'>) {
  const { t } = useTranslation()
  const paginationText = usePaginationText()
  const list = useSuspenseQuery(options)
  const { items, page, pageSize, totalItems } = list.data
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
          fetching={list.isFetching}
          // mantine-datatable renders its empty state under the rows too, only faded out, where its
          // action would still take the keyboard's focus and be read out (and with none of ours, its
          // own "No records"): a page with rows gives it nothing, and only an empty page (a later
          // one of a list) its EmptyState.
          emptyState={
            items.length > 0 ? (
              <Nothing />
            ) : (
              <EmptyState title={empty.title} description={empty.description}>
                {emptyActions}
              </EmptyState>
            )
          }
        />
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
      {pageHeader ? <PageHeader title={collection}>{pageHeader.add}</PageHeader> : null}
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
