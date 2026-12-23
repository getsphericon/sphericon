// The Contact write bodies: /site and /api take the same attributes.

namespace Sphericon;

// A bound of a value that may be null sits on a scalar of its own: OpenAPI 3.2 writes a bound on the
// property beside its anyOf with null, where the server's decoder does not apply it (ADR 0222).

/** A Contact's first or last name */
@maxLength(255)
scalar ContactName extends string;

/** A Contact's city */
@maxLength(255)
scalar ContactCity extends string;

/** Request body for creating a contact */
@example(#{
  email: "ann@example.com",
  firstName: "Ann",
  lastName: "Lee",
  country: "US",
})
model CreateContactInput {
  /** The customer's own user id — an alias key */
  subjectId?: string | null;

  /** Email address — optional; any alias key may be absent */
  email?: EmailAddress | null;

  /** Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country code
   * is read with the contact's `country`; one that does not parse is refused on `phone` */
  phone?: string | null;

  /** First name */
  firstName?: ContactName | null;

  /** Last name */
  lastName?: ContactName | null;

  /** IANA time zone identifier */
  timeZone?: TimeZoneName | null;

  /** ISO 3166-1 alpha-2 country code */
  country?: CountryCode | null;

  /** BCP 47 language tag of the language the contact reads in */
  locale?: LocaleTag | null;

  /** Date of birth */
  birthday?: plainDate | null;

  /** City */
  city?: ContactCity | null;

  /** https URL of the contact's photo */
  avatar?: ImageUrl | null;

  /** Typed custom field values keyed by the field's machine key. A new key's first value sets the
   * field's type: a boolean, a number, a date (an ISO string: `2026-01-15T10:00:00Z`,
   * `2026-01-15T10:00:00` or `2026-01-15`, the last two read in the Workspace time zone) or text.
   * Send a date without time as a `YYYY-MM-DD` string, not a JavaScript `Date`: that serializes
   * as UTC and lands on the previous day east of UTC */
  customFields?: JsonObject | null;
}

/** Request body for updating a contact, a JSON Merge Patch (ADR 0222): a field it leaves out keeps
 * its value and `null` clears it. The Contact's Revision is the request's `If-Match`, not a field. */
@example(#{ firstName: "Anna", city: null })
model UpdateContactInput {
  /** The customer's own user id — an alias key */
  subjectId?: string | null;

  /** Email address — an alias key */
  email?: EmailAddress | null;

  /** Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country code
   * is read with the contact's `country`; one that does not parse is refused on `phone` */
  phone?: string | null;

  /** First name */
  firstName?: ContactName | null;

  /** Last name */
  lastName?: ContactName | null;

  /** IANA time zone identifier */
  timeZone?: TimeZoneName | null;

  /** ISO 3166-1 alpha-2 country code */
  country?: CountryCode | null;

  /** BCP 47 language tag of the language the contact reads in */
  locale?: LocaleTag | null;

  /** Date of birth */
  birthday?: plainDate | null;

  /** City */
  city?: ContactCity | null;

  /** https URL of the contact's photo */
  avatar?: ImageUrl | null;

  /** Typed custom field values keyed by the field's machine key. A new key's first value sets the
   * field's type: a boolean, a number, a date (an ISO string: `2026-01-15T10:00:00Z`,
   * `2026-01-15T10:00:00` or `2026-01-15`, the last two read in the Workspace time zone) or text.
   * Send a date without time as a `YYYY-MM-DD` string, not a JavaScript `Date`: that serializes
   * as UTC and lands on the previous day east of UTC */
  customFields?: JsonObject | null;
}
