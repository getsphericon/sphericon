import { useRouter } from '@tanstack/react-router'
import type { LinkOptions } from '@tanstack/react-router'
import { DataTable as MantineDataTable } from 'mantine-datatable'
import type {
  DataTableProps,
  DataTableRowClickHandler,
  DataTableRowExpansionProps,
} from 'mantine-datatable'

import { isRowClick } from '../utils/rowClick.ts'

// RowClick is what a click on a row does, which every table declares (docs/standards/ui.md,
// "Lists and tables"):
// - `link` opens the row's page; the first column names the row with a RowLink to the same
//   target. A record whose target is gone (null) opens nothing.
// - `open` opens what the row is edited in (its edit modal), never a destructive action.
// - `expand` opens the row's details under it.
// - 'none' is a row with nothing to open, or a table that is not a list.
export type RowClick<T> =
  | { link: (record: T) => LinkOptions | null }
  | { open: DataTableRowClickHandler<T> }
  | { expand: Omit<DataTableRowExpansionProps<T>, 'trigger'> }
  | 'none'

// mantine-datatable's props are a union (columns or column groups), which a plain Omit would merge.
type DistributiveOmit<P, K extends PropertyKey> = P extends unknown ? Omit<P, K> : never

// The table's own props: the row's click, hover and cursor follow from `rowClick`, which takes the
// type of the rows from `records` rather than setting it.
type DataTableOwnProps<T> = DistributiveOmit<
  DataTableProps<T>,
  'onRowClick' | 'rowExpansion' | 'highlightOnHover' | 'rowStyle' | 'scrollAreaProps'
> & { rowClick: NoInfer<RowClick<T>> }

// DataTable is mantine-datatable's table with a keyboard-reachable scroll area: a table wider than
// the screen scrolls sideways, and a scrolling region that holds nothing focusable is reachable by
// keyboard only when it takes focus itself (WCAG 2.1.1, axe's scrollable-region-focusable).
// A row's click runs only for a click on the row itself (isRowClick), so a control in a row
// needs no guard of its own. A row expansion toggles before the library calls onRowClick, so a
// control in an expandable row still stops its click itself.
export function DataTable<T>({ rowClick, ...props }: DataTableOwnProps<T>) {
  // A table in a test may render outside a router; only a `link` row needs one.
  const router = useRouter({ warn: false })
  const scroll = { scrollAreaProps: { viewportProps: { tabIndex: 0 } } }
  if (rowClick === 'none') {
    return <MantineDataTable<T> {...props} {...scroll} />
  }
  if ('expand' in rowClick) {
    return (
      <MantineDataTable<T>
        {...props}
        {...scroll}
        highlightOnHover
        rowExpansion={{ ...rowClick.expand, trigger: 'click' }}
      />
    )
  }
  const open: DataTableRowClickHandler<T> =
    'open' in rowClick
      ? rowClick.open
      : ({ event, record }) => {
          const link = rowClick.link(record)
          if (link === null) {
            return
          }
          // A row is a link: Cmd- or Ctrl-click opens it in a new tab, as on its name. The router
          // gives the href; the click itself is the table's, not an anchor's.
          if (event.metaKey || event.ctrlKey) {
            window.open(router.buildLocation(link).href, '_blank', 'noopener')
            return
          }
          void router.navigate(link)
        }
  return (
    <MantineDataTable<T>
      {...props}
      {...scroll}
      highlightOnHover
      // The library points at every row of a table with onRowClick; a row whose target is gone
      // opens nothing, so it keeps the default cursor (its only per-row hook is a style).
      {...('link' in rowClick && {
        rowStyle: (record) => (rowClick.link(record) === null ? { cursor: 'default' } : undefined),
      })}
      onRowClick={(click) => {
        if (isRowClick(click.event.currentTarget, click.event.target)) {
          open(click)
        }
      }}
    />
  )
}
