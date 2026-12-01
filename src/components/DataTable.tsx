import { DataTable as MantineDataTable } from 'mantine-datatable'
import type { DataTableProps } from 'mantine-datatable'

// DataTable is mantine-datatable's table with a keyboard-reachable scroll area: a table wider than
// the screen scrolls sideways, and a scrolling region that holds nothing focusable is reachable by
// keyboard only when it takes focus itself (WCAG 2.1.1, axe's scrollable-region-focusable).
export function DataTable<T>(props: DataTableProps<T> & { scrollAreaProps?: never }) {
  return <MantineDataTable<T> {...props} scrollAreaProps={{ viewportProps: { tabIndex: 0 } }} />
}
