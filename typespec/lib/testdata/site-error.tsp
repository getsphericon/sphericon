import "@typespec/http";
import "../../site/transport/scalars.tsp";
import "../../site/errors.tsp";

using TypeSpec.Http;
using Sphericon;

@service(#{ title: "Fixture" })
@everyOperationDeclares("siteError")
namespace Fixture;

@route("/topics")
@get
op topics(): string[] | SiteErrorResponse;

@error
model Problem {
  @statusCode statusCode: 400;
  @body body: { message: string };
}

// expect-next-line: sphericon/site-error-missing
@route("/other-default")
@get
op otherDefault(): string[] | Problem;

@error
model NotFound {
  @statusCode statusCode: 404;
  @body body: SiteError;
}

// expect-next-line: sphericon/site-error-missing
@route("/two-errors")
@get
op twoErrors(): string[] | NotFound | SiteErrorResponse;
