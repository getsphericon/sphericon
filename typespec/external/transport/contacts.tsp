// The Contact write bodies: /ui and /api take the same attributes.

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

  /** Your site verified that the `email` is the person's, which is no consent */
  emailVerified?: boolean;

  /** Phone number — an alias key, stored in E.164 (`+14155550100`). Without a country code it is
   * read with the contact's `country` */
  phone?: string | null;

  /** First name */
  firstName?: ContactName | null;

  /** Last name */
  lastName?: ContactName | null;

  /** IANA time zone identifier */
  timeZone?: TimeZoneName | null;

  /** ISO 3166-1 alpha-2 country code */
  country?: CountryCode | null;

  /** BCP 47 tag of the language the contact reads in */
  locale?: LocaleTag | null;

  /** Date of birth */
  birthday?: plainDate | null;

  /** City */
  city?: ContactCity | null;

  /** https URL of the contact's photo */
  avatar?: ImageUrl | null;

  /** Typed custom field values keyed by the field's machine key. A new key's first value sets the
   * field's type: a boolean, a number, a date (`2026-01-15T10:00:00Z`, or `2026-01-15T10:00:00`
   * and `2026-01-15` in the Workspace time zone) or text. Send a date without time as `YYYY-MM-DD`,
   * not a JavaScript `Date`, which may shift the day */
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

  /** `true`: your site verified that the email is the person's, which is no consent; `false` takes it
   * back. A new `email` starts out not verified */
  emailVerified?: boolean;

  /** Phone number — an alias key, stored in E.164 (`+14155550100`). Without a country code it is
   * read with the contact's `country` */
  phone?: string | null;

  /** First name */
  firstName?: ContactName | null;

  /** Last name */
  lastName?: ContactName | null;

  /** IANA time zone identifier */
  timeZone?: TimeZoneName | null;

  /** ISO 3166-1 alpha-2 country code */
  country?: CountryCode | null;

  /** BCP 47 tag of the language the contact reads in */
  locale?: LocaleTag | null;

  /** Date of birth */
  birthday?: plainDate | null;

  /** City */
  city?: ContactCity | null;

  /** https URL of the contact's photo */
  avatar?: ImageUrl | null;

  /** Typed custom field values keyed by the field's machine key. A new key's first value sets the
   * field's type: a boolean, a number, a date (`2026-01-15T10:00:00Z`, or `2026-01-15T10:00:00`
   * and `2026-01-15` in the Workspace time zone) or text. Send a date without time as `YYYY-MM-DD`,
   * not a JavaScript `Date`, which may shift the day */
  customFields?: JsonObject | null;
}
