using TypeSpec.Http;

namespace Sphericon;

/** An identify claims who the visitor is: it finds or creates the contact by its keys, but gives a
 * contact that exists no key it lacks and replaces none of its values, and binds the visitor only
 * while it belongs to no other contact. With an identity token it is proven: the token's keys are
 * the contact's, it replaces values, moves the visitor and hands the contact the chats the visitor
 * started. To change the address of a person the token's `sub` finds, sign the new `email` (or
 * `phone`) in the token: the contact takes it and its opt-outs follow it. A new address another
 * contact holds is left out, and the rest of the identify is written */
model CollectIdentifyInput {
  @minLength(1)
  @maxLength(255)
  visitorId: string;

  email?: EmailAddress | null;

  /** Phone number — an alias key, stored in E.164. A number without a country code is read with
   * the `country` trait or the country of the contact the other keys find. One that does not
   * parse is left out when the call names another key, and refused when it is the only one */
  phone?: IdentifyPhone | null;

  subjectId?: IdentifySubjectId | null;

  /** An identity token: a JWT the site's server signs with HS256 under the workspace's identity
   * secret, naming the signed-in person's keys (`sub` for the subjectId, `email`, `phone`) and an
   * `exp` at most a day ahead. An `emailVerified` claim beside `email`: `true` says your site
   * verified that address, `false` takes it back. A token that does not verify, or whose claim is no
   * boolean, refuses the call with 400. A key sent beside it must be the token's */
  identityToken?: IdentityToken | null;

  /** Attributes of the contact; a trait named after a core attribute (`firstName`, `timeZone`,
   * `country`, `locale`, `birthday`, `city`, `avatar`) writes it, and an invalid value of one is
   * dropped. Any other trait writes the custom field of its key when the workspace has defined one,
   * and is dropped otherwise: the collect key defines none. A date is an ISO string
   * (`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in the
   * Workspace time zone): send a date without time as a `YYYY-MM-DD` string, not a JavaScript
   * `Date`, which serializes as UTC and lands on the previous day east of UTC. An `emailVerified`
   * trait is ignored: only an identity token says it. The call proves
   * nothing, so on a contact that exists it only fills what the contact has no value of */
  traits?: JsonObject | null;

  /** What the browser tells of the visitor: it fills only a time zone or locale the contact has
   * none of */
  context?: CollectIdentifyContext | null;
}

/** The browser's own settings, sent by the tracker with an identify */
model CollectIdentifyContext {
  /** The browser's IANA time zone */
  timeZone?: BrowserTimeZone | null;

  /** The browser's language, a BCP 47 tag */
  locale?: BrowserLocale | null;

  library?: CollectLibrary | null;
}

// A bound of a value that may be null sits on a scalar of its own: OpenAPI 3.2 writes a bound on the
// property beside its anyOf with null, where the server's decoder does not apply it (ADR 0222).

scalar IdentifyPhone extends string;

@maxLength(255)
scalar IdentifySubjectId extends string;

/** An identity token, a JWT the site's server signs; its length caps only what the server reads */
@maxLength(4096)
@secret
scalar IdentityToken extends string;

@maxLength(64)
scalar BrowserTimeZone extends string;

@maxLength(35)
scalar BrowserLocale extends string;

// An ingestion path: the tracker and the Telegram bot post to a fixed URL, with no resource id.  The routes of its operations extend it.
@route("/identify")
@tag("Collect")
namespace CollectIdentify {
  @post
  op create(@body body: CollectIdentifyInput): NoContentResponse | Problem;
}
