using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** One row of the Contacts stream. A row is delivered again whenever it changes: a column or Custom field edit, a Tag attached or detached, an Erasure's anonymization */
model ExportContactRow {
  /** Unique identifier */
  id: EntityId;

  /** The customer's own user id; absent when the Contact has none */
  subjectId: string | null;

  /** Email address; absent for an anonymous Contact */
  email: string | null;

  /** Phone number; absent when the Contact has none */
  phone: string | null;

  /** First name */
  firstName: string | null;

  /** Last name */
  lastName: string | null;

  /** IANA time zone identifier */
  timeZone: string | null;

  /** ISO 3166-1 alpha-2 country code */
  country: string | null;

  /** BCP 47 language tag */
  locale: string | null;

  /** Date of birth */
  birthday: plainDate | null;

  /** City */
  city: string | null;

  /** https URL of the contact's photo */
  avatar: string | null;

  /** Custom field values keyed by the field's machine key, as one JSON column */
  customFields: JsonObject;

  /** Names of the Tags the Contact has, ordered by name */
  tags: string[];

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last change timestamp, a Tag change included: the cursor column and the version of the row */
  updatedAt: Timestamp;
}

namespace Export {
  /**
   * Read the Workspace's Contacts, oldest change first (Enterprise; needs the `export:read`
   * scope). Each line of the body is an `ExportContactRow`; every key is always present.
   */
  @get
  @route("/contacts")
  @requiresScopes(#[ApiTokenScope.exportRead])
  op contacts(...ExportPageQuery): ExportPage | ApiProblem;
}
