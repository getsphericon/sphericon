// `@everyOperationDeclares("described", "exemplified")`, as /api declares it: every operation and
// every parameter carries a description, and every request body and every resource a response
// answers carries an example, on its model or on the operation (ADR 0222).
import "@typespec/http";
import "../../external/transport/scalars.tsp";
import "../../external/transport/errors.tsp";

using TypeSpec.Http;
using Sphericon;

@service(#{ title: "Fixture" })
@everyOperationDeclares("described", "exemplified")
namespace Fixture;

@example(#{ name: "Ann" })
model Contact {
  name: string;
}

@example(#{ name: "Ann" })
model CreateContact {
  name: string;
}

// expect-next-line: sphericon/body-unexemplified
model Bare {
  name: string;
}

/** List the Contacts */
@route("/contacts")
@get
op list(
  /** How many to return */
  @query limit?: int32,
): Contact | Problem;

// expect-next-line: sphericon/operation-undescribed
@route("/tags")
@get
op tags(): NoContentResponse | Problem;

/** Read a Contact */
@route("/contacts/{id}")
@get
op read(
  // expect-next-line: sphericon/parameter-undescribed
  @path id: string,

  // expect-next-line: sphericon/parameter-undescribed
  @header("X-Trace") trace?: string,
): Contact | Problem;

/** Create a Contact */
@route("/contacts")
@post
op create(@body body: CreateContact):
  | {
      @statusCode _: 201;
      @body body: Contact;
    }
  | Problem;

/** Create a bare Contact */
@route("/bare")
@post
op createBare(@body body: Bare): NoContentResponse | Problem;

/** Read a bare resource */
@route("/bare")
@get
op readBare(): Bare | Problem;

/** An example of the operation stands in for one of the model */
@route("/bare-by-operation")
@get
@opExample(#{ returnType: #{ name: "Ann" } })
op readBareByOperation(): Bare | Problem;
