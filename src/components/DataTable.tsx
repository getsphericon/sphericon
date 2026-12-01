import { DataTable as MantineDataTable } from 'mantine-datatable'
import type { DataTableProps } from 'mantine-datatable'
import type { MouseEvent } from 'react'

// What a click lands on to act by itself rather than open its row: a control, or a menu, a list
// or a dialog a control of the row opened in place (Mantine renders them so in tests).
const OWN_CLICK = [
  'a',
  'button',
  'input',
  'select',
  'textarea',
  'label',
  'summary',
  '[role="button"]',
  '[role="checkbox"]',
  '[role="switch"]',
  '[role="menu"]',
  '[role="menuitem"]',
  '[role="listbox"]',
  '[role="dialog"]',
].join(',')

// Whether a click reached the row as a click on the row itself. React events bubble through a
// portal to the component that rendered it, so a click in a row's menu or in a dialog it opened
// reaches the row while its element sits outside the row: it is not the row's. Nor is a click on
// a control inside the row (a link, a button), which does its own thing. A control is looked for
// up to the row only, so a table inside a dialog or a label still opens its rows.
function isRowClick(event: MouseEvent): boolean {
  const row = event.currentTarget
  const target = event.target
  if (!(target instanceof Element) || !row.contains(target)) {
    return false
  }
  const control = target.closest(OWN_CLICK)
  return control === null || !row.contains(control)
}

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
          if (isRowClick(click.event)) {
            onRowClick(click)
          }
        },
      })}
      scrollAreaProps={{ viewportProps: { tabIndex: 0 } }}
    />
  )
}
