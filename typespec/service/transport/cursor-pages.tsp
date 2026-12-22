using TypeSpec.Http;

namespace Sphericon;

// The page of a feed read by cursor (ADR 0342): a cursor belongs to a feed, which a caller follows
// from the position it stored. This file declares only templates and aliases, which are emitted
// where they are used. A feed declares its page as `model XFeedPage is FeedPage<X, "…">`, so the
// schema keeps its own name, and spreads `FeedQuery`. A query is an alias, not a
// model: a query parameter spread from a named model is emitted as a shared parameter named after
// that model, and these are emitted inline in each operation.

/** A page of a feed a caller follows for good: `nextCursor` is always set, the requested cursor
 * itself on an empty page. `ItemsDoc` describes the entries. */
model FeedPage<T, ItemsDoc extends valueof string> {
  @doc(ItemsDoc)
  items: T[];

  /** Pass it back as the cursor to read what follows this page. It is the requested
   * cursor itself when the page is empty. Saving it is what advances the caller: the
   * core keeps no position of its own. */
  nextCursor: string;

  /** Whether more entries follow this page right now */
  hasMore: boolean;
}

/** The query of a feed read by `FeedPage` */
alias FeedQuery = {
  /** The `nextCursor` of a page the caller has saved; empty starts from the beginning */
  @query cursor?: string;

  /** Most entries on the page */
  @query
  @minValue(1)
  @maxValue(200)
  limit?: int32 = 100;
};
