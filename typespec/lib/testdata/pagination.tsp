import "@typespec/http";
import "../main.tsp";

using Sphericon;
using TypeSpec.Http;

@service
@everyOperationDeclares("pagination")
namespace Fixture;

model Rows {
  @pageItems items: string[];
}

alias Numbered = {
  @pageIndex @query page?: int32;
  @pageSize @query pageSize?: int32;
};

@route("/numbered")
@get
@list
op numbered(...Numbered): Rows;

// expect-next-line: sphericon/pagination
@route("/unmarked")
@get
op unmarked(...Numbered): Rows;

// expect-next-line: sphericon/pagination
@route("/partial")
@get
@list
op incomplete(@pageIndex @query page?: int32): Rows;

model More extends Rows {
  @continuationToken nextCursor: string | null;
}

@route("/feed")
@get
@list
op feed(
  @continuationToken @query cursor?: string,
  @query @pageSize limit?: int32,
): More;

// expect-next-line: sphericon/pagination
@route("/no-next")
@get
@list
op noNext(
  @continuationToken @query cursor?: string,
  @query @pageSize limit?: int32,
): Rows;

// expect-next-line: sphericon/pagination
@route("/no-limit")
@get
@list
op noLimit(@continuationToken @query cursor?: string): More;

// expect-next-line: sphericon/pagination
@route("/mixed")
@get
@list
op mixed(...Numbered, @continuationToken @query cursor?: string): More;

@route("/bounded")
@get
op bounded(): string[];
