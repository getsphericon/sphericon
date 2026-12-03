import { DataTable as MantineDataTable } from 'mantine-datatable'
import type { DataTableProps } from 'mantine-datatable'

import { isRowClick } from '../utils/rowClick.ts'

// DataTable is mantine-datatable's table with a keyboard-reachable scroll area: a table wider than
// the screen scrolls sideways, and a scrolling region that holds nothing focusable is reachable by
// keyboard only when it takes focus itself (WCAG 2.1.1, axe's scrollable-region-focusable).
// A row's onRowClick runs only for a click on the row itself (isRowClick), so a control in a row
// needs no guard of its own. A row expansion toggles before onRowClick is called, so a control in
// an expandable row still stops its click itself.
export function DataTable<T>({
  onRowClick,
  ...props
}: DataTableProps<T> & { scrollAreaProps?: never }) {
  return (
    <MantineDataTable<T>
      {...props}
      {...(onRowClick && {
        onRowClick: (click) => {
          if (isRowClick(click.event.currentTarget, click.event.target)) {
            onRowClick(click)
          }
        },
      })}
      scrollAreaProps={{ viewportProps: { tabIndex: 0 } }}
    />
  )
}
