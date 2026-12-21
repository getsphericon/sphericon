// What /collect and /api take of an Event alike.

namespace Sphericon;

// A bound of a value that may be null sits on a scalar of its own: OpenAPI 3.2 writes a bound on the
// property beside its anyOf with null, where the server's decoder does not apply it (ADR 0222).

/** A client's own id of an Event, which makes a retry of the Event a no-op */
@minLength(1)
@maxLength(255)
scalar ClientEventId extends string;
