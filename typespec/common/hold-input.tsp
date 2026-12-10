namespace Sphericon;

/** Setting or renewing a hold */
model HoldInput {
  /** A machine code for the reason: lowercase letters, digits and underscores */
  @minLength(1)
  @maxLength(64)
  @pattern("^[a-z0-9_]+$")
  reasonCode: string;

  /** The message shown to the Workspace Owner, as given */
  @minLength(1)
  @maxLength(1000)
  message: string;

  /** Where the Workspace's Owners and Admins can resolve the hold, shown as a link next to the message:
   * an absolute https URL. Omit it to give none; setting the hold again without it removes a stored one. */
  actionUrl?: HoldActionUrl | null;

  /** Required; in the future and no further than the configured maximum from now */
  expiresAt: Timestamp;
}

// A bound of a value that may be null sits on a scalar of its own: OpenAPI 3.2 writes a bound on the
// property beside its anyOf with null, where the server's decoder does not apply it (ADR 0222).
@maxLength(2048)
@pattern("^https://")
scalar HoldActionUrl extends string;
