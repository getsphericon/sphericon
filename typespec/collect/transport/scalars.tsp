import "@typespec/openapi";
import "../../lib/main.tsp";

namespace Sphericon;

@format("email")
@maxLength(320)
scalar EmailAddress extends string;

@format("date-time")
scalar Timestamp extends string;

// A primary key, a string so that JavaScript never rounds it. The pattern says what a key is:
// positive and written without leading zeros, and eighteen digits is the most it reaches, so every id
// the schema admits fits a 64-bit integer. A malformed id is refused as a 400 before a handler runs,
// and a client (or a fuzzer) can tell one from a valid id without trying it. The doc comment is short
// because the MCP server, a projection of the /api contract, repeats it in every tool that takes an id.
/** An id: a decimal string */
@pattern("^[1-9][0-9]{0,17}$")
scalar EntityId extends string;

/**
 * A JSON object whose members the contract leaves open: custom field values, event properties,
 * integration params, an audit diff. One named model, so every surface's Go code has one type for
 * it rather than one per field.
 */
@openMap
model JsonObject is Record<unknown>;
