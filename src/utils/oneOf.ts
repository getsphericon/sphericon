// Narrows a string a library hands back (a tab, an accordion row, a select's value) to the members
// of a literal union, so UI state kept from it is the union and not a plain string.
export function isOneOf<const T extends string>(
  values: readonly T[],
  value: string | null | undefined,
): value is T {
  return values.some((member) => member === value)
}
