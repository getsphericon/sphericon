namespace Sphericon;

/** What a Sign-up item asks of a person (ADR 0062) */
enum SignupItemKind {
  /** A checkbox without which no User is created */
  requiredAcceptance: "required_acceptance",

  /** An unticked checkbox sign-up never depends on */
  optionalConsent: "optional_consent",

  /** A line to read, nothing to tick */
  notice: "notice",
}

/** A Sign-up item's key: what a form's answer and the Instance audit log name it by */
@minLength(1)
@maxLength(64)
@pattern("^[a-z0-9]+(-[a-z0-9]+)*$")
scalar SignupItemKey extends string;

/** What a Sign-up item says: one line of Markdown, of text and `https` links only, addresses
 * included in its length (ADR 0407) */
@minLength(1)
@maxLength(1000)
scalar SignupItemLine extends string;
