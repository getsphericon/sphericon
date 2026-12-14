import { Button, EmptyState } from '@mantine/core'
import { DataGrid, useDataGrid } from '@mantine/data-grid'
import type { DataGridColumnDef, DataGridProps, UseDataGridOptions } from '@mantine/data-grid'
import type { QueryKey } from '@tanstack/react-query'
import type { RowData } from '@tanstack/react-table'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { TableRefresh } from './TableRefresh.tsx'

// What opens a row's details under it: the grid's chevron, as Cloudscape's expandable rows
// (docs/standards/ui.md, "Lists and tables"). A record `canExpand` refuses has no chevron.
export interface RowExpansion<T> {
  content: (record: T) => ReactNode
  canExpand?: (record: T) => boolean
}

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
  // A row's details under it, opened by the grid's chevron. A row opens by the link or button of
  // its first column (RowLink, RowButton), never by a click on the row.
  expand?: NoInfer<RowExpansion<T>>
  // Refresh of the toolbar, which reloads this query's list. A table without it has none.
  refreshQueryKey?: QueryKey | undefined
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

// DataTable is Mantine's DataGrid over the rows of a table, with its toolbar and the details a
// row's chevron opens (`expand`). The grid's own row click is off: a row is not a click target.
export function DataTable<T extends RowData>({
  data,
  columns,
  getRowId,
  expand,
  refreshQueryKey,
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
  })
  const noMatchActive = noMatch ? noMatch.active : withSearch && Boolean(store.globalFilter)
  const emptyState = noMatchActive ? (
    <NoMatchState onClear={() => (noMatch ? noMatch.onClear() : store.setGlobalFilter(''))} />
  ) : (
    props.emptyState
  )
  return (
    <DataGrid<T>
      store={store}
      {...props}
      emptyState={emptyState}
      {...(expand && {
        renderExpandedRow: ({ row }): ReactNode => expand.content(row.original),
      })}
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
}: {
  searchPlaceholder: string | null
  toolbarFilter: ReactNode
  switches: ReactNode
  tableActions: ReactNode
  refreshQueryKey: QueryKey | undefined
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
      {refreshQueryKey ? <TableRefresh queryKey={refreshQueryKey} size="grid-toolbar" /> : null}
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
