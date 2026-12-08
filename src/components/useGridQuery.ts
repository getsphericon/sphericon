import { useNavigate } from '@tanstack/react-router'
import { functionalUpdate } from '@tanstack/react-table'
import type { Updater } from '@tanstack/react-table'
import { useDeferredValue } from 'react'

import { useTableSearch } from './useTableSearch.tsx'

export interface GridQuery {
  search?: string | undefined
  page?: number | undefined
}

// A server search in a grid. Changing the term starts a fresh page or cursor chain.
// The deferred query keeps the toolbar mounted while its next suspense query loads.
export function useGridQuery(params: GridQuery, change: (query: GridQuery) => void) {
  const text = useTableSearch(params.search, (search) =>
    change({ search, ...(params.page !== undefined && { page: 1 }) }),
  )
  const { search, page } = useDeferredValue(params)
  const query = { ...(search && { search }), ...(page && page > 1 && { page }) }
  return {
    query,
    setPage: (next: number) => change({ ...params, page: next }),
    options: {
      manualFiltering: true,
      globalFilter: text.value,
      onGlobalFilterChange: (update: Updater<string>) =>
        text.change(functionalUpdate(update, text.value)),
    },
  }
}

export function useRouteGridQuery(params: GridQuery) {
  const navigate = useNavigate()
  return useGridQuery(
    params,
    (next) =>
      void navigate({
        to: '.',
        search: (prev) => ({ ...prev, ...next }),
        replace: true,
      }),
  )
}
