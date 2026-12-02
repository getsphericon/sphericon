import { EmptyState, Group, Stack, Text, VisuallyHidden } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import type { QueryKey, UseQueryOptions } from '@tanstack/react-query'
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
import { RelativeTime } from './RelativeTime.tsx'
import { TableSkeleton } from './Skeletons.tsx'
import { RouteFilterReset } from './TableFilters.tsx'
import { TableRefresh } from './TableRefresh.tsx'

interface Page {
  items: object[]
  totalItems: number
}

interface PagedTableProps<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey> {
  // The page shown, the route's `page` search param (pageParam), and the move to another one
  // (a navigation with withPage).
  page: number | undefined
  onPageChange: (page: number) => void
  // The generated list query options, called with the page to load.
  options: (paging: {
    page: number
    pageSize: number
  }) => UseQueryOptions<TPage, TError, TPage, TKey>
  columns: DataTableColumn<TPage['items'][number]>[]
  pageSize?: number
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
export function PagedTable<TPage extends Page, TError extends ApiErrorLike, TKey extends QueryKey>({
  options,
  columns,
  pageSize = 10,
  loadErrorTitle,
  collection,
  empty,
  onRowClick,
  page = 1,
  onPageChange,
  pageHeader,
  sort,
}: PagedTableProps<TPage, TError, TKey>) {
  const paginationText = usePaginationText()
  const listOptions = options({ page, pageSize })
  // The previous page stays on screen while the next loads, unless it was empty: its empty state
  // would then show the next list's title and action for a list not yet known to be empty.
  const list = useQuery({
    ...listOptions,
    placeholderData: (previous) => (previous?.totalItems ? previous : undefined),
  })
  // A deferred render is a React transition, which is what lets the ViewTransition below
  // cross-fade the old rows into the new ones when they arrive. A query left without a page has
  // none to show, even in the render before the deferred value catches up.
  const deferred = useDeferredValue(list.data)
  const data = list.data && deferred
  const totalItems = data?.totalItems ?? 0
  // The time of the last successful fetch: a failed refresh leaves it, and a placeholder page
  // shown while another loads has none (0), so the time then waits for the page's own fetch.
  const refreshedAt = list.dataUpdatedAt > 0 ? new Date(list.dataUpdatedAt).toISOString() : null
  // A list with nothing in it shows its empty state in place of the table, centered in the page.
  // It is the total that says so, not the page: a later page can come back empty while the list
  // is not, and its table keeps the pagination back.
  const nothing = data !== undefined && totalItems === 0
  const sortProps: DataTableSortProps<TPage['items'][number]> = sort
    ? {
        sortStatus: { columnAccessor: sort.column, direction: sort.direction },
        onSortStatusChange: (next) => sort.onChange(String(next.columnAccessor), next.direction),
      }
    : {}
  const emptyActions = empty.action ? <EmptyState.Actions>{empty.action}</EmptyState.Actions> : null

  return (
    // It grows into the page's free height, so an empty list's state sits in the page's middle.
    <Stack flex={1}>
      <PagedTableHeader
        collection={collection}
        pageHeader={pageHeader}
        refreshedAt={refreshedAt}
        queryKey={listOptions.queryKey}
      />

      {list.isError ? <ApiErrorAlert error={list.error} title={loadErrorTitle} /> : null}

      {nothing ? (
        <CenteredEmptyState title={empty.title} description={empty.description}>
          {emptyActions}
        </CenteredEmptyState>
      ) : null}

      {/* Until the first page is on screen only the skeleton shows. It waits for the deferred
          rows, not the request: the request settles a render before they arrive, and a table
          drawn in that render would flash its empty state. A failed first load shows the alert
          alone, since an error is not an empty list. */}
      {data === undefined && !list.isError ? <TableSkeleton /> : null}
      {data === undefined || nothing ? null : (
        <ViewTransition>
          <DataTable<TPage['items'][number]>
            minHeight={data.items.length > 0 ? 0 : 200}
            withTableBorder
            // Striped, so the eye keeps its row across the columns (docs/standards/ui.md).
            striped
            // A table wider than the page scrolls sideways; a keyboard reaches the scroll through its focus.
            {...(onRowClick
              ? { highlightOnHover: true, onRowClick: ({ record }) => onRowClick(record) }
              : {})}
            {...sortProps}
            records={data.items}
            columns={columns}
            totalRecords={totalItems}
            paginationText={paginationText}
            recordsPerPage={pageSize}
            page={page}
            onPageChange={onPageChange}
            fetching={list.isFetching}
            emptyState={
              <EmptyState title={empty.title} description={empty.description}>
                {emptyActions}
              </EmptyState>
            }
          />
        </ViewTransition>
      )}
    </Stack>
  )
}

// The rows above the table. A full-page list puts its page header first, the collection's name as
// the title and the add control at its right, then its toolbar: view, search and filters at the
// left, the table's actions as icons at the right (filter reset, `tableActions`, Refresh). Embedded
// lists name the collection where the toolbar goes.
function PagedTableHeader({
  collection,
  pageHeader,
  refreshedAt,
  queryKey,
}: {
  collection: string
  pageHeader: PageHeaderSlots | undefined
  refreshedAt: string | null
  queryKey: QueryKey
}) {
  const { t } = useTranslation()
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
          {/* Announced politely each time it changes, so a screen reader hears that the refresh
            landed without the focus moving. */}
          <VisuallyHidden component="output" aria-live="polite">
            {refreshedAt ? (
              <>
                {t(($) => $.table.updated)} <RelativeTime value={refreshedAt} />
              </>
            ) : null}
          </VisuallyHidden>
          <RouteFilterReset draft={pageHeader?.draft} onClearDraft={pageHeader?.onClearDraft} />
          {pageHeader?.tableActions}
          <TableRefresh queryKey={queryKey} />
        </Group>
      </Group>
    </>
  )
}
