import { useSuspenseInfiniteQuery } from '@tanstack/react-query'
import type { QueryFunction, SkipToken } from '@tanstack/react-query'
import type { RowData } from '@tanstack/react-table'
import type { ComponentProps } from 'react'

import { suspenseInfinite } from '../utils/suspenseInfinite.ts'
import { DataTable } from './DataTable.tsx'
import { LoadMore } from './LoadMore.tsx'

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
  loadMoreLabel: string
  // The title of the alert a failed next page shows.
  loadErrorTitle: string
}

// CursorTable is the table of a list the contract pages by cursor (docs/standards/ui.md, "Lists
// and tables"): a suspense infinite query read from the empty cursor, the pages' rows one after
// another, and Load more beneath them. It names no list: a screen gives it the list's options, its
// columns and its empty state, and renders it under a QueryBoundary, which holds the first page.
export function CursorTable<T extends RowData, TKey extends readonly unknown[]>({
  options,
  loadMoreLabel,
  loadErrorTitle,
  ...props
}: CursorTableProps<T, TKey>) {
  const listOptions = suspenseInfinite(options)
  const query = useSuspenseInfiniteQuery({
    ...listOptions,
    // The empty cursor is the list's start.
    initialPageParam: '',
    getNextPageParam: (page) => page.nextCursor ?? undefined,
  })
  const rows = query.data.pages.flatMap((page) => page.items)

  return (
    <>
      <DataTable<T> {...props} data={rows} refreshQueryKey={listOptions.queryKey} />
      <LoadMore query={query} label={loadMoreLabel} errorTitle={loadErrorTitle} />
    </>
  )
}
