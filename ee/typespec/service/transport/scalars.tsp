import "@typespec/openapi";
import "../../../../typespec/lib/main.tsp";

namespace Sphericon;

@format("email")
@maxLength(320)
scalar EmailAddress extends string;

// What a person calls a named row: a Tag, a Segment, a Rule, an Automation, a Template, a Broadcast, an
// Integration, a token, a Passkey, a Workspace. The doc comment is short, as EntityId's is.
/** At most 100 characters; surrounding spaces are trimmed, and a name empty then is refused (400) */
@maxLength(100)
scalar Name extends string;

@format("date-time")
scalar Timestamp extends string;

/**
 * The revision of a resource a person edits (ADR 0119), starting at 1: every write of what it
 * shows moves it, a background job's record of its own (a delivery failure, a provider's reading)
 * does not.
 * The resource carries the one of the state it shows, and an update names the one it was made on:
 * a stale one is a 409 with code `revision_changed`, and nothing is written.
 */
@minValue(1)
scalar Revision extends integer;

/**
 * The number of a Segment version (ADR 0316): 1 for the first state of its condition, then 2, 3.
 * Separate from a resource's revision, which every write moves.
 */
scalar VersionNumber extends integer;

/** The body of an editor's operation on stored content (Publish, Revert): the revision of what the
 * editor shows (ADR 0119) */
model RevisionInput {
  /** The resource's `revision` the operation was made on: the one it was read with */
  revision: Revision;
}

scalar TimeZoneName extends string;

/** A BCP 47 tag, with its region, that a User picks for how the app shows dates, times and
 * numbers (`en-GB`, `de-DE`). A malformed tag is refused by the handler (400). */
@maxLength(35)
scalar RegionalFormat extends string;

/** An ISO 3166-1 alpha-2 country code, upper case (`US`, `DE`) */
@pattern("^[A-Z]{2}$")
scalar CountryCode extends string;

/** A BCP 47 language tag: a language, optionally with a script and a region (`de`, `pt-BR`) */
@pattern("^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$")
@maxLength(35)
scalar LocaleTag extends string;

/** The https URL of an image */
@pattern("^https://\\S+$")
@maxLength(2048)
scalar ImageUrl extends string;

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
