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
// up to the row only, so a table inside a dialog or a label still opens its rows. A click that ends
// a selection of the row's text selects it and opens nothing.
export function isRowClick(row: Element, target: EventTarget | null): boolean {
  if (!(target instanceof Element) || !row.contains(target)) {
    return false
  }
  if (window.getSelection()?.isCollapsed === false) {
    return false
  }
  const control = target.closest(OWN_CLICK)
  return control === null || !row.contains(control)
}
