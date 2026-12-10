// @problemStatuses and @status.
import "../main.tsp";

using Sphericon;

namespace Fixture;

@problemStatuses
enum Codes {
  @status(400)
  @generic
  invalid: "invalid",

  @status(409)
  taken: "taken",

  /** A code with no status of its own: a field's */
  required: "required",
}

/** Spreading the catalog copies its members and their marks, which is no misuse */
enum Every {
  ...Codes,
  other: "other",
}

enum Plain {
  // expect-next-line: sphericon/status-outside-catalog
  @status(404)
  missing: "missing",
}
