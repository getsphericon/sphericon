using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

const ExampleContact: ContactResource = #{
  id: "1042",
  subjectId: "user_8841",
  email: "ann@example.com",
  emailVerified: true,
  phone: "+14155550100",
  firstName: "Ann",
  lastName: "Lee",
  timeZone: "America/New_York",
  country: "US",
  locale: "en-US",
  birthday: plainDate.fromISO("1990-05-17"),
  city: "New York",
  avatar: "https://example.com/avatars/ann.png",
  customFields: #{ plan: "pro" },
  firstSource: #{
    kind: ContactSourceKind.paid_search,
    occurredAt: "2026-03-01T09:52:00Z",
    campaignId: "21000000001",
    campaignName: "spring",
    utmSource: "google",
    utmMedium: "cpc",
    utmTerm: null,
    utmContent: null,
    referrer: "https://www.google.com/",
    broadcastId: null,
    automationId: null,
  },
  lastSource: #{
    kind: ContactSourceKind.paid_search,
    occurredAt: "2026-03-01T09:52:00Z",
    campaignId: "21000000001",
    campaignName: "spring",
    utmSource: "google",
    utmMedium: "cpc",
    utmTerm: null,
    utmContent: null,
    referrer: "https://www.google.com/",
    broadcastId: null,
    automationId: null,
  },
  revision: 2,
  createdAt: "2026-03-01T10:00:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

/** Contact resource */
@example(ExampleContact)
@resource("contacts")
@segment("contacts")
model ContactResource {
  /** Unique identifier */
  @key("contactId")
  id: EntityId;

  /** The customer's own user id — an alias key. May be null. */
  @untrusted
  subjectId: string | null;

  /** Email address — an alias key. May be null for anonymous contacts. */
  email: EmailAddress | null;

  /** Whether the email address is known to be the person's. It says nothing about consent */
  emailVerified: boolean;

  /** Phone number in E.164 (`+14155550100`) — an alias key. May be null. */
  phone: string | null;

  /** First name */
  @untrusted
  firstName: ContactName | null;

  /** Last name */
  @untrusted
  lastName: ContactName | null;

  /** IANA time zone identifier */
  @untrusted
  timeZone: TimeZoneName | null;

  /** ISO 3166-1 alpha-2 country code */
  @untrusted
  country: CountryCode | null;

  /** BCP 47 language tag of the language the contact reads in */
  @untrusted
  locale: LocaleTag | null;

  /** Date of birth */
  @untrusted
  birthday: plainDate | null;

  /** City */
  @untrusted
  city: ContactCity | null;

  /** https URL of the contact's photo */
  @untrusted
  avatar: ImageUrl | null;

  /** Typed custom field values keyed by the field's machine key */
  @untrusted
  customFields: JsonObject | null;

  /** What brought the contact first: its earliest visit seen or ad lead, a direct visit included. Null
   * when unknown: no visit or lead was seen, as of an imported contact or one that refused tracking, which is not `direct` */
  firstSource: ContactSource | null;

  /** What brought the contact last: its latest visit or ad lead that was not direct, and a direct one only
   * when there is no other. Null when unknown. A change of the sources alone does not move `updatedAt` or `revision` */
  lastSource: ContactSource | null;

  /** The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. Every write of the contact moves it: an update, an Identify or import that changes it, a tag applied or removed */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/**
 * What of a new contact is worth a look; the contact is created all the same.
 * `email_not_verified`: nobody has said that its email address is the person's. Marketing email skips
 * the address while the Workspace's `requireVerifiedAddress` is on. Once your site has verified it, send
 * `emailVerified: true` with the `email`. `email_typo`: the address's domain looks like a typo of a big
 * mailbox domain; it is never corrected, and `suggestedEmail` holds the likely address.
 */
enum ContactCreateWarning {
  email_not_verified,
  email_typo,
}

/** A created contact, with what of it is worth a look */
@example(#{
  ...ExampleContact,
  emailVerified: false,
  warnings: #[ContactCreateWarning.email_not_verified],
  suggestedEmail: null,
})
model CreatedContact {
  ...ContactResource;

  /** The warnings that hold for the contact's email address; empty when none does */
  warnings: ContactCreateWarning[];

  /** The address the contact likely meant, set with the `email_typo` warning; null otherwise */
  suggestedEmail: EmailAddress | null;
}

/** A page of the Workspace's Contacts, ascending by id, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[ExampleContact], totalItems: 1, totalPages: 1 })
model ContactPage is NumberedPage<ContactResource>;

/**
 * The filters of the Contacts list; every one is optional and they combine with AND. To read what
 * changed since the last read, ask for `updatedAfter` a few minutes before it and match the Contacts
 * by `id`: a write that was still running then shows up in the overlap. A deleted Contact is in no
 * list; the `contact.erased` Event of a Webhook endpoint reports it.
 */
model ContactsListFilter {
  /** Only the Contacts this Segment matches now, for a token that has `segments:read` too. An unknown Segment answers 404 */
  @query segmentId?: EntityId;

  /** Only the Contacts that carry the Tag of this name, whatever its case */
  @query tag?: string;

  /** Only the Contacts created at or after this time */
  @query createdAfter?: Timestamp;

  /** Only the Contacts whose `updatedAt` is at or after this time */
  @query updatedAfter?: Timestamp;
}

@tag("Contacts")
interface Contacts
  extends ExternalCrudConditional<
      ContactResource,
      "a Contact",
      "Contacts",
      CreateContactInput,
      UpdateContactInput,
      ApiTokenScope.contactsRead,
      ApiTokenScope.contactsWrite,
      ApiTokenScope.contactsErase,
      ContactsListFilter,
      ContactPage,
      CreatedContact
    > {}

/**
 * One contact to upsert, matched by its alias keys (subject id, email, phone). `subjectId` fills
 * only a contact that has none. `email` and `phone` fill a contact that has none, and replace those
 * of a contact found by its `subjectId`. In either case, an email or phone another contact holds
 * is left out. The rest is written and the item carries the `keys_name_two_contacts` warning. A null
 * `email` or `phone` clears nothing. Every other attribute given replaces the contact's, and null
 * clears it.
 */
model UpsertContactInput {
  /** The customer's own user id — an alias key */
  subjectId?: string | null;

  /** Email address — an alias key */
  email?: EmailAddress | null;

  /** Whether your site verified the address as the person's: `true` verifies the item's `email`,
   * refused without one, `false` takes it back. A new address starts unverified. Ignored when
   * the contact keeps another address; `false` is refused when the contact has none. No consent is
   * recorded */
  emailVerified?: boolean;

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

  /** BCP 47 language tag */
  locale?: LocaleTag | null;

  /** Date of birth */
  birthday?: plainDate | null;

  /** City */
  city?: ContactCity | null;

  /** https URL of the contact's photo */
  avatar?: ImageUrl | null;

  /** Typed custom field values keyed by the field's machine key, merged into the contact's. A new
   * key's first value sets the field's type: a boolean, a number, a date (an ISO string:
   * `2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in the
   * Workspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not a
   * JavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A value
   * of a field the workspace has whose type does not read it (`"42"` for a number field, any
   * object, list or null) fails the item, naming the field */
  customFields?: JsonObject | null;

  /** Names of Tags to add to the contact, each created on first use. A Tag the contact has stays as
   * it is, and none is removed */
  tags?: string[];

  /** The evidence of the email consent the contact's address gave outside sphericon: records an
   * `imported` email confirmation for the address, as `POST /confirmations` does. It verifies
   * no address: that is `emailVerified`. It lifts no opt-out, and a confirmation already
   * standing that is stronger stays. An item with it and no email fails */
  emailConsent?: ImportedConsentEvidence;

  /** The evidence of the SMS consent the contact's phone gave outside sphericon: records an
   * `imported` SMS confirmation for the phone, as `POST /confirmations` does. Without it a phone
   * stays unreachable on SMS. An item with it and no phone fails */
  smsConsent?: ImportedConsentEvidence;

  /** The evidence of the WhatsApp consent the contact's phone gave outside sphericon: records an
   * `imported` WhatsApp confirmation for the phone, as `POST /confirmations` does. Without it a
   * phone stays unreachable on WhatsApp. An item with it and no phone fails */
  whatsappConsent?: ImportedConsentEvidence;

  /** The Engagement tracking consent the contact's Destinations gave outside sphericon, recorded as
   * `imported`, as `POST /engagement-tracking-grants` does. An item with consent for its email
   * and no email fails, and so does one with consent for its phone and no phone */
  engagementTracking?: ContactEngagementTrackingInput;
}

/** The Engagement tracking consent a contact upsert item carries, per Destination of the contact */
model ContactEngagementTrackingInput {
  /** The consent of the contact's email address: the item's, else the one the contact has */
  email?: EngagementTrackingObservationInput;

  /** The consent of the contact's phone on SMS: the item's, else the one the contact has */
  sms?: EngagementTrackingObservationInput;

  /** The consent of the contact's phone on WhatsApp: the item's, else the one the contact has */
  whatsapp?: EngagementTrackingObservationInput;
}

/** One Engagement tracking observation of a contact's Destination */
model EngagementTrackingObservationInput {
  /** Whether the person agreed to have their opens and clicks tracked, or refused */
  state: EngagementTrackingState;

  /** When the person gave or refused the consent; now when omitted. A grant may not be in the future; a refusal dated in the future is taken as now */
  occurredAt?: Timestamp | null;
}

/** Request body for upserting contacts in batch */
@example(#{
  contacts: #[#{ email: "ann@example.com", firstName: "Ann", tags: #["vip"] }],
})
model UpsertContactsInput {
  /**
   * Load history: the contacts, their tags and their consent are written as in any other call, but
   * the events this records are history, so segments see them and no Automation, Rule or webhook
   * endpoint reacts to them. Use it to bring the contacts of an earlier system into a new setup,
   * then their events with `backfill` on `POST /events`. Send batches of history one after another,
   * each when the last one is answered: by default one runs at a time in a Workspace. Defaults to false.
   */
  backfill?: boolean;

  /** Contacts to upsert, at most 1000 */
  @minItems(1)
  @maxItems(1000)
  contacts: UpsertContactInput[];
}

/** Outcome of one item of a contacts batch */
enum ContactBatchStatus {
  created,
  updated,
  failed,
}

/**
 * A trait of an item worth the importer's attention; the contact is stored all the same.
 * `disposable_email`: an address at a throwaway mailbox provider. `role_email`: an address of a
 * function rather than a person, such as `info@` or `sales@`. `email_typo`: an address whose domain
 * looks like a typo of a big mailbox domain; it is never corrected, and `suggestedEmail` holds the
 * likely address. `consent_time_in_future`: a consent's
 * `occurredAt` was in the future, so it was dropped and the consent recorded as given now.
 * `keys_name_two_contacts`: another contact holds the item's `email` or `phone`. Each taken key
 * was left out, even if the matched contact had none. A skipped email verifies neither contact.
 * `phone_consent_not_carried`: the item replaced a `phone`
 * that had a confirmation and the new number has none, so consent to texts did not move with it and
 * texts to the contact stop until the new number is confirmed; the item is written, and the old
 * number keeps its confirmation. To avoid it, send `smsConsent` or `whatsappConsent` with the new number, or ask the
 * person to confirm it. A changed `email` raises no such warning.
 * `email_not_verified`: the item gave the contact an email address it did not have, and nobody has said
 * that it is the person's; `emailConsent` does not say so. Marketing email skips the address while the
 * Workspace's `requireVerifiedAddress` is on. Once your site has verified it, send
 * `emailVerified: true` with the `email`.
 */
enum ContactBatchWarning {
  disposable_email,
  role_email,
  email_typo,
  consent_time_in_future,
  keys_name_two_contacts,
  phone_consent_not_carried,
  email_not_verified,
}

/** Per-item result of a contacts batch, in request order */
model ContactBatchItemResult {
  /** Zero-based position of the item in the request */
  index: int32;

  /** created or updated on success; failed when the item was rejected */
  status: ContactBatchStatus;

  /** The contact the item resolved to; absent when failed */
  contactId?: EntityId;

  /** Why a `failed` item was refused, shaped like the problem the item alone would have been
   * answered with: its `code`, `status`, `detail` and `errors`, whose pointers are into the
   * request (`/contacts/1/email`). Null when the item succeeded */
  error: ProblemDetails | null;

  /** Traits of the item worth a look; absent when there are none or the item failed */
  warnings?: ContactBatchWarning[];

  /** The address the item likely meant, set with the `email_typo` warning; null otherwise and when
   * the item failed. The suggestion is never written to the contact */
  suggestedEmail: EmailAddress | null;
}

/** Per-item results of a contacts batch */
@example(#{
  results: #[
    #{
      index: 0,
      status: ContactBatchStatus.created,
      contactId: "1042",
      error: null,
      suggestedEmail: null,
    }
  ],
})
model UpsertContactsResult {
  /** One result per request item, in request order */
  results: ContactBatchItemResult[];
}

// A batch ingestion of Contacts to a fixed noun, with no id of its own. The routes of its operations extend it.
@route("/contacts/batch")
@tag("Contacts")
namespace ContactsBatch {
  /**
   * Upsert up to 1000 contacts by alias keys; a failing item does not affect the others. An item
   * that brings an email address new to the workspace fails when the address's domain cannot
   * receive mail: it does not exist, has no mail exchanger or publishes a null MX. A domain DNS
   * does not answer for is accepted. With `backfill: true` the contacts are brought as history and
   * start nothing.
   *
   * By default a Workspace runs one batch with `backfill: true` at a time, of this operation and of
   * `POST /events` together. A second one is answered `429` with the code `backfill_in_progress` and
   * `Retry-After`, and nothing of it is written: send batches of history one after another.
   *
   * The time of a request is limited, so a batch may answer before every item is done: an item left
   * is `failed` with the code `not_processed`, and the response has `Retry-After`. Send those items
   * again. A batch you gave up on may still have been written, so send it again in full: an upsert
   * finds what it wrote by its alias keys.
   *
   * The Contacts are written as the HTTP API Data source. Creating a Contact is not a confirmation
   * of a subscription. Send the consent you collected with the item, in `emailConsent` and
   * `smsConsent`, or record it through `POST /confirmations`.
   */
  @summary("Create or update many Contacts")
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.change)
  op upsert(...IdempotencyKeyHeader, @body body: UpsertContactsInput):
    | RateLimited<UpsertContactsResult>
    | ApiProblem;
}

@@summary(Contacts.delete, "Erase a Contact");
@@doc(
  Contacts.delete,
  "Erase a contact (GDPR Art. 17): its personal data is removed, delivery records are anonymized and its opt-outs survive. Requires the contacts:erase scope."
);

/** An alias key of a Contact: a value one Contact of the Workspace holds at most */
enum ContactAliasKey {
  email,
  phone,

  /** The customer's own user id */
  subjectId: "subject_id",
}

/** The alias key that names the Contact to look up */
@example(#{ key: ContactAliasKey.email, value: "ann@example.com" })
model LookupContactInput {
  /** Which alias key `value` is */
  key: ContactAliasKey;

  /** The email address in any letter case, the phone number with its country code (`+1 415 555 0100`) or the subject id */
  value: string;
}

/** The Contact a lookup found */
@example(#{ contact: ExampleContact })
model LookupContactResult {
  /** Null when the Workspace holds no Contact with the key */
  contact: ContactResource | null;
}

// A calculation on a noun with no id: there is nothing to `@key`. The routes of its operations extend it.
@route("/contacts/lookups")
@tag("Contacts")
namespace ContactLookups {
  /**
   * Find the contact that holds an email address, a phone number or a subject id, without reading
   * through the list. The key travels in the body. It only reads.
   */
  @summary("Find a Contact")
  @post
  @requiresScopes(#[ApiTokenScope.contactsRead])
  @effect(Effect.read)
  op create(@body body: LookupContactInput):
    | RateLimited<LookupContactResult>
    | ApiProblem;
}

/** The email address a Privacy request names. It travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330). */
@example(#{ email: "ann@example.com" })
model PrivacyRequestInput {
  /** The email address, as typed */
  email: EmailAddress;
}

/** The person a Privacy request erases. The address travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330). */
@example(#{ address: "ann@example.com" })
model PrivacyErasureInput {
  /**
   * The email address or the phone number, as typed: a value with an `@` is read as an email
   * address, any other as a phone number with its country code (`+1 415 555 0100`). One that is
   * neither is refused (400).
   */
  @minLength(1)
  @maxLength(320)
  address: string;
}

/** The download of `ContactExportDownload` with the rate limit headers */
model ContactExportAttachment {
  ...ContactExportDownload;
  ...ApiResponseHeaders;
}

@tag("Contacts")
namespace ContactDataExports {
  /**
   * Export everything held about one contact as a streamed JSON download: the
   * contact, its custom fields, tags, visitors, all events, its opt-outs
   * (unsubscribes, suppressions, confirmations) and delivery metadata. Rendered
   * message bodies are not included. The download is `application/json`, a
   * `ContactExportDocument`.
   */
  @summary("Export a Contact's data")
  @post
  @requiresScopes(#[ApiTokenScope.contactsExport])
  @effect(Effect.read)
  @action("data-exports")
  @autoRoute
  op create(...ResourceParameters<ContactResource>):
    | ContactExportAttachment
    | ApiProblem;
}

// A request about a person on a noun with no resource model, or a visitor addressed by `{visitorId}` with none. The routes of its operations extend it.
@route("/privacy-data-exports")
@tag("Contacts")
namespace PrivacyDataExports {
  /**
   * Export everything held about the contact that holds one email address (a Privacy request), as
   * `POST /contacts/{contactId}/data-exports` does. The address travels in the body, so that no
   * personal data is in a URL (ADR 0222). It answers 404 when no contact holds the address.
   */
  @summary("Export personal data by email address")
  // The contacts:export scope needs the contacts:export Permission to be granted, and an
  // Agent connection's User holds it on every request (ADR 0061); as `email` finds a Contact by
  // address, the User also needs contacts:erase, as on /ui.
  @post
  @requiresScopes(#[ApiTokenScope.contactsExport])
  @requiresPermissions(#[Permission.contactsErase])
  @effect(Effect.read)
  op create(@body body: PrivacyRequestInput):
    | ContactExportAttachment
    | ApiProblem;
}

// A request about a person on a noun with no resource model, or a visitor addressed by `{visitorId}` with none. The routes of its operations extend it.
@route("/privacy-erasures")
@tag("Contacts")
namespace PrivacyErasures {
  /**
   * Erase by email address or phone number (GDPR Art. 17, a Privacy request): the same Erasure as deleting the
   * contact that holds it. It needs no contact: what else carries the address or number is removed or
   * anonymized, and it succeeds also when nothing holds it. The address travels in the body (ADR 0222). Requires the contacts:erase scope.
   */
  @summary("Erase personal data by email address or phone number")
  @post
  @requiresScopes(#[ApiTokenScope.contactsErase])
  @effect(Effect.remove)
  op create(...IdempotencyKeyHeader, @body body: PrivacyErasureInput):
    | NoContentRateLimited
    | ApiProblem;
}

// A request about a person on a noun with no resource model, or a visitor addressed by `{visitorId}` with none. The routes of its operations extend it.
@route("/visitors/{visitorId}")
@tag("Contacts")
namespace Visitors {
  /**
   * Erase an anonymous visitor and its events (GDPR Art. 17), named by the id the tracker or a
   * customer data platform gave it. It needs no contact and succeeds also when nothing is found. Requires the contacts:erase scope.
   */
  @summary("Erase an anonymous visitor")
  @delete
  @requiresScopes(#[ApiTokenScope.contactsErase])
  @effect(Effect.remove)
  op delete(
    /** The anonymous visitor id */
    @path visitorId: string,

    /** Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing */
    @query visitorNamespace?: VisitorNamespace,
  ): NoContentRateLimited | ApiProblem;
}
