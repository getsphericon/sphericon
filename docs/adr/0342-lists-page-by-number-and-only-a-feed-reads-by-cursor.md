---
build: [3503]
---

# Lists page by number, and only a feed reads by cursor

> Builds on [[0222-the-external-api-follows-http-standards-then-stripes-practice]] (how a list pages) and
> [[0022-audit-log-ee-captured-at-scoped-client]] (the pages of the Audit log).

Lists had two ways to page. `/api` read every list by an opaque cursor, with no total. `/site` read
most of its lists by page number, with an exact total, and a few by cursor. So the contract had
two page models, the console had two tables (`PagedTable` and `CursorTable`), and one list could
come in two shapes and two orders depending on the surface. ADR 0222 chose the cursor because a
list "counts every row on every request". The console has done that count on every request all
along without trouble, and it shows the total to the person anyway.

## Decisions

- **Every list on every surface pages by number**: `/api` (and so `/mcp`, which projects it), `/site`, `/staff`
  and `/staffee`. A list takes `page` and `pageSize` (default 25, at most 100) and answers `items`, `totalItems`
  and `totalPages`. Every surface uses this one page model.
- **The total is exact**: a `COUNT` of the filtered query on every request, with no cap and no
  estimate. If a large list turns out slow, that is measured and fixed where it is slow, not
  avoided with a second response shape.
- **A list has one order on every surface, set by its module**: Events by when they happened (`occurredAt`), the
  newest first, and by id among those of one moment; the other histories (Audit entries, Enrollments, Business
  event deliveries) newest first by id; catalogues (Templates, Segments, Tags…) by id ascending. An Event that
  arrives late lands at its place in the list, and may move the rows after it by one. The period of the Event
  log goes by the time of its order, `occurredAt`
  ([[0374-an-agent-reads-the-event-log-and-what-an-events-properties-hold]]). Live Events stays in the order of
  receipt (ADR 0199): it is where what has just arrived is seen.
- **A bounded set stays one response**, as ADR 0222 already allowed: all `items`, no page and no
  total. The distinct actions of the Event log join it: they are few, and paging them by number
  would need the `OFFSET` and `COUNT(DISTINCT …)` that the index scan behind them avoids.
- **A Segment's Contacts page by number too**, with the total from the Segment's member count.
  Membership is evaluated live, so a Contact that joins or leaves while the pages are read can
  shift a page. That is accepted for a list a person browses. A full and stable read of a Segment
  is the streamed CSV export of ADR 0138, whose keyset iteration does not change. Internal
  iterations (a send, an export, a job's checkpoint) are not lists and keep their keysets.
- **A cursor remains only where the source is a feed or only offers one**:
  - the `/service` change feeds (Workspaces, Users, tracking domains), which a reader resumes
    from the position it stored; a page number cannot say "everything after what I read";
  - the job list of `/staff`, which River returns only by cursor, with no offset and no total.
    Paging it by number would mean our own SQL on River's tables, behind the library's back.

## Checking the contract

On Site, Staff and the external API, mark paged operations with TypeSpec's `@list` and the
array with `@pageItems`. The compiler checks the paging properties. The surface's
`@everyOperationDeclares("pagination")` rule also checks the HTTP parameters. Pair
`@pageIndex` on `page` with `@pageSize` on `pageSize`. Staff jobs pair `@continuationToken` on
`cursor` and `nextCursor` with `@pageSize` on `limit`. Leave bounded sets unmarked.

## Considered options

- **Cursor everywhere**, the console included. `/api` read its lists so and we dropped it. It is one model too,
  but no page numbers and no total on screens where people use both, and the console's count is not the cost
  ADR 0222 feared.
- **`limit` and `offset` on `/api`**: an arbitrary offset for an integrator, but a second shape
  beside the console's page number, which is what this decision removes.
- **An approximate or capped total** ("10,000+"): one more response shape, for a cost not measured.
