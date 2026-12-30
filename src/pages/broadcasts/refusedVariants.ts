import { range } from 'es-toolkit'

import { refusalsAt } from '../../forms/refusals.ts'

// The places of the Variants that hold an error. A selector over the form's state compares them by
// value (`compare: isEqual`), so it answers anew only when they change.
export function refusedVariants(
  fieldMeta: Parameters<typeof refusalsAt>[0],
  count: number,
): number[] {
  return range(count).filter((index) => refusalsAt(fieldMeta, `variants[${index}]`).length > 0)
}
