import { Button, EmptyState } from '@mantine/core'
import { DataGrid, useDataGrid } from '@mantine/data-grid'
import type { DataGridColumnDef, DataGridProps, UseDataGridOptions } from '@mantine/data-grid'
import type { QueryKey } from '@tanstack/react-query'
import { useRouter } from '@tanstack/react-router'
import type { LinkOptions } from '@tanstack/react-router'
import type { RowData } from '@tanstack/react-table'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { isRowClick } from '../utils/rowClick.ts'
import { TableRefresh } from './TableRefresh.tsx'

// RowClick is what a click on a row does, which every table declares (docs/standards/ui.md,
// "Lists and tables"):
// - `link` opens the row's page; the first column names the row with a RowLink to the same
//   target. A record whose target is gone (null) opens nothing.
// - `open` opens what the row is edited in (its edit modal), never a destructive action.
// - `expand` opens the row's details under it, by its chevron or a click on the row; a record
//   `canExpand` refuses has no chevron and opens nothing.
// - 'none' is a row with nothing to open, or a table that is not a list.
export type RowClick<T> =
  | { link: (record: T) => LinkOptions | null }
  | { open: (record: T) => void }
  | { expand: { content: (record: T) => ReactNode; canExpand?: (record: T) => boolean } }
  | 'none'

// The grid's state a table hands it besides its rows (a server's page, order and filters).
type GridOptions<T extends RowData> = Omit<
  UseDataGridOptions<T>,
  'data' | 'columns' | 'getRowId' | 'withRowExpansion' | 'getRowCanExpand'
>

type DataTableProps<T extends RowData> = Omit<
  DataGridProps<T>,
  'store' | 'data' | 'columns' | 'onRowClick' | 'renderExpandedRow' | 'highlightOnHover'
> & {
  data: T[]
  columns: DataGridColumnDef<T>[]
  // The record's id, so the grid keeps an open row open when the rows come again.
  getRowId?: (record: T) => string
  rowClick: NoInfer<RowClick<T>>
  // Refresh of the toolbar, which reloads this query's list. A table without it has none.
  refreshQueryKey?: QueryKey | undefined
  // The other queries its rows are drawn from, which Refresh reloads too.
  refreshAlsoQueryKeys?: readonly QueryKey[]
  // The grid's text search at the left of the toolbar. By default a table has it when it has
  // Refresh; either can be had without the other.
  search?: boolean
  searchPlaceholder?: string
  // What stands at the left of the toolbar in place of the text search (a filter of the records).
  toolbarFilter?: ReactNode
  // A page's own switches (Live, machine events), after the search and filters.
  switches?: ReactNode
  // The table's actions (an export), as icons before Refresh.
  tableActions?: ReactNode
  // A search or filter the table does not keep in the grid (a route's search): whether one is set,
  // and how to clear it. Without it the grid's own text search is the one.
  noMatch?: { active: boolean; onClear: () => void }
  options?: GridOptions<T>
}

// The pointer over rows a click opens, as Mantine's own row-click demos set it: the grid highlights
// such a row but leaves the cursor as it is. The details an expanded row shows are not a target.
const clickableRows = { tbody: { cursor: 'pointer' } }
const expandableRows = { ...clickableRows, expandedRow: { cursor: 'default' } }

// DataTable is Mantine's DataGrid over the rows of a table, with the click of its rows declared by
// `rowClick`. A row's click runs only for a click on the row itself (isRowClick): the grid runs it
// (and its expandOnRowClick) for any click in the row, and a control in a row (a link, a menu, a
// filter button) does its own thing.
export function DataTable<T extends RowData>({
  data,
  columns,
  getRowId,
  rowClick,
  refreshQueryKey,
  refreshAlsoQueryKeys,
  search,
  searchPlaceholder,
  toolbarFilter,
  switches,
  tableActions,
  noMatch,
  children,
  options,
  ...props
}: DataTableProps<T>) {
  const { t } = useTranslation()
  // A table in a test may render outside a router; only a `link` row needs one.
  const router = useRouter({ warn: false })
  const expand = typeof rowClick === 'object' && 'expand' in rowClick ? rowClick.expand : null
  const withSearch = (search ?? refreshQueryKey !== undefined) && !toolbarFilter
  const store = useDataGrid<T>({
    ...(withSearch && { withGlobalFilter: true }),
    ...options,
    data,
    columns,
    ...(getRowId && { getRowId: (record) => getRowId(record) }),
    ...(expand && {
      withRowExpansion: true,
      ...(expand.canExpand && {
        getRowCanExpand: (row) => expand.canExpand?.(row.original) ?? true,
      }),
    }),
  })
  const toolbar = gridToolbar({
    searchPlaceholder: withSearch ? (searchPlaceholder ?? t(($) => $.table.search)) : null,
    toolbarFilter,
    switches,
    tableActions,
    refreshQueryKey,
    refreshAlsoQueryKeys,
  })
  const noMatchActive = noMatch ? noMatch.active : withSearch && Boolean(store.globalFilter)
  const emptyState = noMatchActive ? (
    <NoMatchState onClear={() => (noMatch ? noMatch.onClear() : store.setGlobalFilter(''))} />
  ) : (
    props.emptyState
  )
  if (rowClick === 'none') {
    return (
      <DataGrid<T> store={store} {...props} emptyState={emptyState}>
        {toolbar}
        {children}
      </DataGrid>
    )
  }
  if (expand) {
    return (
      <DataGrid<T>
        store={store}
        {...props}
        emptyState={emptyState}
        highlightOnHover
        styles={expandableRows}
        renderExpandedRow={({ row }): ReactNode => expand.content(row.original)}
        onRowClick={(row, event) => {
          if (isRowClick(event.currentTarget, event.target) && row.getCanExpand()) {
            row.toggleExpanded()
          }
        }}
      >
        {toolbar}
        {children}
      </DataGrid>
    )
  }
  // A click with Ctrl, Cmd or Shift opens a linked row in a new tab, as the same click on its
  // RowLink does; a modal row opens only by a plain click.
  const open = (record: T, inNewTab: boolean) => {
    if ('open' in rowClick) {
      if (!inNewTab) {
        rowClick.open(record)
      }
      return
    }
    const link = 'link' in rowClick ? rowClick.link(record) : null
    if (link === null) {
      return
    }
    if (inNewTab) {
      window.open(router.buildLocation(link).href, '_blank', 'noopener')
      return
    }
    void router.navigate(link)
  }
  return (
    <DataGrid<T>
      store={store}
      {...props}
      emptyState={emptyState}
      highlightOnHover
      styles={clickableRows}
      onRowClick={(row, event) => {
        if (isRowClick(event.currentTarget, event.target)) {
          open(row.original, event.ctrlKey || event.metaKey || event.shiftKey)
        }
      }}
    >
      {toolbar}
      {children}
    </DataGrid>
  )
}

// The one toolbar of every table: search and filters at the left, the page's switches, then the
// table's actions and Refresh at the right, past the grid toolbar's spacer. A table that has none
// of them has no toolbar. A function, not a component, because the grid places its toolbar by the
// element's type; `searchPlaceholder` is null for a table without the grid's text search.
function gridToolbar({
  searchPlaceholder,
  toolbarFilter,
  switches,
  tableActions,
  refreshQueryKey,
  refreshAlsoQueryKeys,
}: {
  searchPlaceholder: string | null
  toolbarFilter: ReactNode
  switches: ReactNode
  tableActions: ReactNode
  refreshQueryKey: QueryKey | undefined
  refreshAlsoQueryKeys: readonly QueryKey[] | undefined
}) {
  if (
    searchPlaceholder === null &&
    !toolbarFilter &&
    !switches &&
    !tableActions &&
    !refreshQueryKey
  ) {
    return null
  }
  return (
    <DataGrid.Toolbar>
      {searchPlaceholder === null ? (
        toolbarFilter
      ) : (
        <DataGrid.GlobalFilter placeholder={searchPlaceholder} />
      )}
      {switches}
      <div data-toolbar-spacer />
      {tableActions}
      {refreshQueryKey ? (
        <TableRefresh
          queryKey={refreshQueryKey}
          alsoQueryKeys={refreshAlsoQueryKeys}
          size="grid-toolbar"
        />
      ) : null}
    </DataGrid.Toolbar>
  )
}

// The one empty state of a search or filter that matches nothing, with its Clear action.
function NoMatchState({ onClear }: { onClear: () => void }) {
  const { t } = useTranslation()
  return (
    <EmptyState title={t(($) => $.table.noSearchResults)}>
      <EmptyState.Actions>
        <Button variant="default" onClick={onClear}>
          {t(($) => $.table.clearFilter)}
        </Button>
      </EmptyState.Actions>
    </EmptyState>
  )
}
