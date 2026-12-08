import type { ColumnFiltersState } from '@tanstack/react-table'

// columnFilters is a list's filters from its route's search as the grid's column filters: one per
// column that has a value (a string, or the values a filter of several picked), the column's id
// the search param's name.
export function columnFilters(values: Record<string, unknown>): ColumnFiltersState {
  return Object.entries(values).flatMap(([id, value]) =>
    value === undefined ? [] : [{ id, value }],
  )
}

// filterValues is the grid's column filters as the values of a route's search, by the column's id:
// a column without a filter is undefined.
export function filterValues(filters: ColumnFiltersState): Record<string, unknown> {
  return Object.fromEntries(filters.map(({ id, value }) => [id, value]))
}
