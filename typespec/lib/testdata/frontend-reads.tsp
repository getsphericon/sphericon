import "@typespec/http";
import "@typespec/openapi";
import "../frontend.tsp";

using Sphericon;
using TypeSpec.Http;
using TypeSpec.OpenAPI;

@service
@everyOperationDeclares("frontendReads")
namespace Fixture;

@post
@route("/preview")
@effect("read")
op preview(): string;

@post @route("/send") op send(): void;

// expect-next-line: sphericon/frontend-read
@delete
@route("/delete")
@effect("read")
op remove(): void;

// expect-next-line: sphericon/raw-extension
@post
@route("/raw")
@extension("x-effect", "read")
op raw(): void;
