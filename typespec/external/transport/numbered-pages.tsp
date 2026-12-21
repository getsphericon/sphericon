using TypeSpec.Http;

namespace Sphericon;

// The pages of a list read by number (ADR 0342), the page model every `/api` list moves to. Like
// cursor-pages.tsp this file declares only templates and aliases, so a surface that imports it
// carries no schema it does not use.
//
// A list read by number declares its page as `model XPage is NumberedPage<X>`, so the schema keeps
// its own name, and spreads `NumberedQuery`. A query is an alias, not a model, so its parameters
// are emitted inline in each operation (see cursor-pages.tsp).

/** A page of a list read by number, with the exact totals of the list. A page past the last one
 * has no `items` and the same totals. Its query carries TypeSpec's page-number paging decorators,
 * so an operation marked `@list` that answers it and spreads `NumberedQuery` is one an SDK generator
 * can page through. */
model NumberedPage<T> {
  /** The items of the page, in the order of the list */
  @pageItems
  items: T[];

  /** How many items the whole list holds, whatever the page */
  totalItems: int32;

  /** How many pages the list holds at this `pageSize`; 0 for an empty list */
  totalPages: int32;
}

/** The query of a list read by `NumberedPage` */
alias NumberedQuery = {
  /** The number of the page, from 1: 1 when absent. A page past the last one is empty */
  @query
  @pageIndex
  @minValue(1)
  page?: int32 = 1;

  /** Most items on the page: 25 when absent, at most 100; a larger size is refused */
  @query
  @pageSize
  @minValue(1)
  @maxValue(100)
  pageSize?: int32 = 25;
};
