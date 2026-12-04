using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * The fields of a Contact the console edits, each as its input holds it (ADR 0203): a text the
 * contact has none of is `''`, an unchosen time zone, country or birthday is `null`. They are a new
 * contact's defaults. The server checks the address, the locale and the photo URL, and refuses one
 * at its path.
 */
model SiteContactFields {
  /** Email address, an alias key */
  @maxLength(320)
  email: string = "";

  /** Phone number, an alias key, stored in E.164 (`+14155550100`). A number without a country code
   * is read with the contact's `country`; one that does not parse is refused on `phone` */
  phone: string = "";

  /** First name */
  firstName: string = "";

  /** Last name */
  lastName: string = "";

  /** IANA time zone identifier */
  @untrusted
  timeZone: TimeZoneName | null = null;

  /** ISO 3166-1 alpha-2 country code */
  @untrusted
  country: CountryCode | null = null;

  /** BCP 47 language tag of the language the contact reads in (`de`, `pt-BR`) */
  @maxLength(35)
  @untrusted
  locale: string = "";

  /** Date of birth */
  @untrusted
  birthday: plainDate | null = null;

  /** City */
  @maxLength(255)
  @untrusted
  city: string = "";

  /** https URL of the contact's photo */
  @maxLength(2048)
  @untrusted
  avatar: string = "";

  /** The labels the contact carries, ordered by name: a write sets the complete set, a new tag created on first use */
  tags: string[] = #[];
}

/** The fields of a Contact the console edits, as a response and an update carry them: every one given */
@withoutDefaultValues
model SiteContactFieldsAsIs {
  ...SiteContactFields;
}

/** Contact resource used by the site UI */
@resource("contacts")
@segment("contacts")
@parentResource(SiteWorkspaceResource)
model SiteContactResource {
  /** Unique identifier */
  @key
  id: EntityId;

  /** The customer's own user id — an alias key. May be null. The tracker and /api write it */
  @untrusted
  subjectId: string | null;

  ...SiteContactFieldsAsIs;

  /** Typed custom field values keyed by the field's machine key. The tracker and /api write them */
  customFields: JsonObject | null;

  /** The revision of the state this answer shows (ADR 0119): an update may carry it, and it is ignored (ADR 0205). Every write of the contact moves it: an update, an Identify or import that changes it, a tag applied or removed */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/**
 * Site request body for creating a contact: the fields the console edits, each from its default
 * (ADR 0203). /api creates a contact with its subject id and custom fields, and tags it through its
 * own operations. A field left out takes its default.
 */
model SiteCreateContactInput {
  ...OptionalProperties<SiteContactFields>;
}

/**
 * Site request body for updating a contact: the fields the console edits, written whole (ADR 0203).
 * A `''` text clears it, a `null` time zone, country or birthday clears it, and the tags are the
 * complete set. The subject id and the custom fields are the tracker's and /api's: an update keeps
 * them. The read's other members are taken and ignored (ADR 0206).
 */
@takesTheRead(SiteContactResource)
model SiteUpdateContactInput {
  ...SiteContactFieldsAsIs;
}

/** What a Workspace holds for one email address, as counts only (a Privacy request lookup). Nothing held is all zeros and `contactHeld: false`. */
model SiteContactHoldings {
  /** Whether a Contact holds the address */
  contactHeld: boolean;

  /** Events of the Contact holding the address, or carrying the address */
  events: int32;

  /** Delivery records (outbound messages) to the address */
  deliveryRecords: int32;

  /** Unsubscribes on the address */
  unsubscribes: int32;

  /** Suppressions on the address */
  suppressions: int32;

  /** Captured messages (Test inbox) sent to the address; a count, never their content */
  capturedMessages: int32;
}

/** Narrows the Contacts list */
model SiteContactsListFilter {
  /** Keeps the contacts whose email address contains this text, ignoring case */
  @query email?: string;

  /** Keeps the contacts that carry the Tag of this exact name */
  @query tag?: string;

  /** Keeps the contacts in this country */
  @query country?: CountryCode;
}

@tag("Site Contacts")
interface SiteContacts
  extends WorkspaceCrud<
      SiteContactResource,
      SiteCreateContactInput,
      SiteUpdateContactInput,
      #[],
      #[],
      #[Permission.contactsErase],
      SiteContactsListFilter
    > {
  /**
   * Export everything held about one contact as a streamed JSON download.
   * Identify the contact by exactly one of `id` or `email`. Owners and admins only.
   */
  @collectionAction(SiteContactResource, "export")
  @autoRoute
  @requiresPermissions(#[Permission.contactsExport])
  export(
    ...ResourceCollectionParameters<SiteContactResource>,

    /** The contact's id */
    @query id?: EntityId,

    /** The contact's email address */
    @query email?: EmailAddress,
  ): ContactExportDownload | ContactExportTypedDownload | Problem;

  /**
   * Look up what the Workspace holds for one email address (a Privacy request):
   * counts only. An address nothing holds answers with zeros, not 404. Owner or admin only.
   */
  @get
  @collectionAction(SiteContactResource, "lookup")
  @autoRoute
  @requiresPermissions(#[Permission.contactsErase])
  lookup(
    ...ResourceCollectionParameters<SiteContactResource>,

    /**
     * The email address, as typed. The schema checks no format: the server trims and lowercases
     * it, and refuses it (422) unless it is a single plain address.
     */
    @maxLength(320) @query email: string,
  ): SiteContactHoldings | Problem;

  /**
   * Erase by email address (GDPR Art. 17, a Privacy request), the same Erasure as
   * deleting a contact: personal data is removed, delivery records to the address
   * are anonymized (also when no contact holds it) and opt-outs survive. Answers
   * 404 when neither a contact nor delivery records hold the address. Owner or
   * admin only.
   */
  @delete
  @collectionAction(SiteContactResource, "erase")
  @autoRoute
  @requiresPermissions(#[Permission.contactsErase])
  erase(
    ...ResourceCollectionParameters<SiteContactResource>,

    /**
     * The email address to erase, as typed. The schema checks no format: the server trims and
     * lowercases it, and refuses it (422) unless it is a single plain address.
     */
    @maxLength(320) @query email: string,
  ): NoContentResponse | Problem;
}

@@doc(
  SiteContacts.delete,
  "Erase a contact (GDPR Art. 17): its personal data is removed, delivery records are anonymized and its opt-outs survive. Owner or admin only."
);
