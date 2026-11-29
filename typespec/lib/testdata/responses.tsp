// A response carries every property it has, `null` when it has no value (ADR 0197); a request
// keeps both, absent to keep and `null` to clear. The check runs on a surface that declares a rule.
import "@typespec/http";
import "../main.tsp";

using TypeSpec.Http;
using Sphericon;

@service(#{ title: "Fixture" })
@closedRequestBodies
namespace Fixture;

/** A page of a template, reported once at the template however many instances respond */
model Page<T> {
  items: T[];

  // expect-next-line: sphericon/optional-null-in-response
  next?: string | null;
}

model Nested {
  // expect-next-line: sphericon/optional-null-in-response
  at?: utcDateTime | null;
}

model Output {
  // expect-next-line: sphericon/optional-null-in-response
  name?: string | null;

  required: string | null;
  notApplicable?: string;
  nested: Nested[];
  either: Nested | string;
}

model Input {
  name?: string | null;
}

@route("/outputs")
@post
op create(@body body: Input): Output;

@route("/pages")
@get
op list(): Page<Output>;

@route("/other-pages")
@get
op listOther(): Page<Nested>;
