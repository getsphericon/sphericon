using TypeSpec.Http;

namespace Sphericon;

// The page of the job list, the one list of this surface read by cursor (ADR 0342): River returns
// jobs only by cursor. This file declares only templates and aliases, which are emitted where they
// are used. The job list declares its page as `model StaffJobList is CursorPage<StaffJob>` and
// spreads `CursorQuery`. A query is an alias, not a
// model: a query parameter spread from a named model is emitted as a shared parameter named after
// that model, and these are emitted inline in each operation.

/** A page of a list read by cursor that ends: `nextCursor` is null on the last page. Its
 * fields carry TypeSpec's paging decorators, so an operation marked `@list` that answers it and
 * spreads `CursorQuery` is one an SDK generator can page through. */
model CursorPage<T> {
  @pageItems
  items: T[];

  /** Pass as `cursor` for the next page; null on the last page */
  @continuationToken
  nextCursor: string | null;
}

/** The query of a list read by `CursorPage` */
alias CursorQuery = {
  /** The `nextCursor` of the page before, opaque; absent for the first page */
  @query
  @continuationToken
  cursor?: string;

  /** Most items on the page: 25 when absent, at most 100; a larger limit is refused */
  @query
  @pageSize
  @minValue(1)
  @maxValue(100)
  limit?: int32 = 25;
};
