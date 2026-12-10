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
  @maxLength(2048)
  @pattern("^https://")
  actionUrl?: string | null;

  /** Required; in the future and no further than the configured maximum from now */
  expiresAt: Timestamp;
}
