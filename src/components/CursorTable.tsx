import { useSuspenseInfiniteQuery } from '@tanstack/react-query'
import type { QueryFunction, SkipToken } from '@tanstack/react-query'
import { functionalUpdate } from '@tanstack/react-table'
import type { RowData } from '@tanstack/react-table'
import type { ComponentProps } from 'react'

import { suspenseInfinite } from '../utils/suspenseInfinite.ts'
import { DataTable } from './DataTable.tsx'
import { LoadMore } from './LoadMore.tsx'
import { useTableSearch } from './useTableSearch.tsx'

// A page of a cursor-paged list of the contract: its rows, and the cursor of the next page unless
// this is the last.
interface CursorPage<T> {
  items: T[]
  nextCursor?: string | null
}

type CursorTableProps<T extends RowData, TKey extends readonly unknown[]> = Omit<
  ComponentProps<typeof DataTable<T>>,
  'data' | 'refreshQueryKey'
> & {
  // The generated `…InfiniteOptions` of the list.
  options: {
    queryKey: TKey
    queryFn?: QueryFunction<CursorPage<T>, TKey, string> | SkipToken
  }
  refetchInterval?: (rows: T[]) => number | false
  loadMoreLabel: string
  // The title of the alert a failed next page shows.
  loadErrorTitle: string
  // A server-side text search over the list: `term` is the one the list's options were made with
  // (a route's search), and `onChange` gets the next one 300 ms after the last keystroke, which
  // the screen applies by a navigation so the list restarts for it. Without it the table has the
  // grid's own search over the rows loaded, or none (`search={false}`).
  serverSearch?: { term: string | undefined; onChange: (term: string | undefined) => void }
}

// CursorTable is the table of a list the contract pages by cursor (docs/standards/ui.md, "Lists
// and tables"): a suspense infinite query read from the empty cursor, the pages' rows one after
// another, and Load more beneath them. It names no list: a screen gives it the list's options, its
// columns and its empty state, and renders it under a QueryBoundary, which holds the first page.
export function CursorTable<T extends RowData, TKey extends readonly unknown[]>({
  options,
  loadMoreLabel,
  refetchInterval,
  loadErrorTitle,
  serverSearch,
  ...props
}: CursorTableProps<T, TKey>) {
  const text = useTableSearch(serverSearch?.term, (next) => serverSearch?.onChange(next))
  const listOptions = suspenseInfinite(options)
  const query = useSuspenseInfiniteQuery({
    ...listOptions,
    // The empty cursor is the list's start.
    initialPageParam: '',
    getNextPageParam: (page) => page.nextCursor ?? undefined,
    refetchInterval: (result) =>
      refetchInterval?.(result.state.data?.pages.flatMap((page) => page.items) ?? []) ?? false,
  })
  const rows = query.data.pages.flatMap((page) => page.items)

  return (
    <>
      <DataTable<T>
        {...props}
        data={rows}
        refreshQueryKey={listOptions.queryKey}
        {...(serverSearch && {
          options: {
            manualFiltering: true,
            globalFilter: text.value,
            onGlobalFilterChange: (update) => text.change(functionalUpdate(update, text.value)),
          },
          noMatch: {
            active: serverSearch.term !== undefined,
            onClear: () => serverSearch.onChange(undefined),
          },
        })}
      />
      <LoadMore query={query} label={loadMoreLabel} errorTitle={loadErrorTitle} />
    </>
  )
}
