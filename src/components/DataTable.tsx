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
  refreshQueryKey?: QueryKey | undefined
  searchPlaceholder?: string
  toolbarFilter?: ReactNode
  options?: GridOptions<T>
}

// The cells of a row a click opens: the grid highlights such a row but leaves the cursor as it is,
// so the row reads as the link it is only with the pointer (Mantine's Styles API).
const clickableRow = { td: { cursor: 'pointer' } }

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
  searchPlaceholder,
  toolbarFilter,
  children,
  options,
  ...props
}: DataTableProps<T>) {
  const { t } = useTranslation()
  // A table in a test may render outside a router; only a `link` row needs one.
  const router = useRouter({ warn: false })
  const expand = typeof rowClick === 'object' && 'expand' in rowClick ? rowClick.expand : null
  const store = useDataGrid<T>({
    ...(refreshQueryKey && !toolbarFilter && { withGlobalFilter: true }),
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
  const toolbar = refreshQueryKey && (
    <DataGrid.Toolbar>
      {toolbarFilter ?? (
        <DataGrid.GlobalFilter placeholder={searchPlaceholder ?? t(($) => $.table.search)} />
      )}
      <div data-toolbar-spacer />
      <TableRefresh queryKey={refreshQueryKey} size="grid-toolbar" />
    </DataGrid.Toolbar>
  )
  const emptyState =
    refreshQueryKey && store.globalFilter ? (
      <EmptyState title={t(($) => $.table.noSearchResults)}>
        <EmptyState.Actions>
          <Button variant="default" onClick={() => store.setGlobalFilter('')}>
            {t(($) => $.table.clearFilter)}
          </Button>
        </EmptyState.Actions>
      </EmptyState>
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
        styles={clickableRow}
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
  const open = (record: T) => {
    if ('open' in rowClick) {
      rowClick.open(record)
      return
    }
    const link = 'link' in rowClick ? rowClick.link(record) : null
    if (link !== null) {
      void router.navigate(link)
    }
  }
  return (
    <DataGrid<T>
      store={store}
      {...props}
      emptyState={emptyState}
      highlightOnHover
      styles={clickableRow}
      onRowClick={(row, event) => {
        if (isRowClick(event.currentTarget, event.target)) {
          open(row.original)
        }
      }}
    >
      {toolbar}
      {children}
    </DataGrid>
  )
}
