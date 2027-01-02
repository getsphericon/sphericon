using TypeSpec.Http;

namespace Sphericon;

/** One Linked identity of the authenticated User (ADR 0048): a Sign-in provider the User
 * can sign in with. The provider's subject is never returned. */
model SiteLinkedIdentity {
  /** Unique identifier, the key of the unlink operation */
  id: EntityId;

  /** The provider's registry name */
  provider: string;

  /** What the provider is called to a person (the registry name when the Instance no longer offers it) */
  displayName: string;

  /** When the identity was linked */
  createdAt: Timestamp;
}

/** The Linked identities of the authenticated User, and what proves the User for a link or an unlink */
model SiteLinkedIdentities {
  items: SiteLinkedIdentity[];

  /** Whether the User has a password. Without one, linking or unlinking a provider asks for a fresh
   * sign-in with a Sign-in provider or a Passkey check instead. */
  passwordSet: boolean;

  /** Whether the session holds a fresh proof that stands in for the password: a Sign-in
   * provider login or a Passkey check of the last few minutes (a User with a password always
   * proves the password). */
  identityProofFresh: boolean;
}

/** The provider to link, and the proof of identity a link asks for */
model SiteIdentityLinkInput {
  /** The registry name of the Sign-in provider to link */
  provider: string;

  ...SiteReauthentication;
}

/** Where to send the browser to link the provider account: the provider's authorization URL */
model SiteIdentityLinkStarted {
  redirectUrl: string;
}

/** The proof of identity an unlink asks for */
model SiteIdentityUnlinkInput {
  ...SiteReauthentication;
}

// A link is a noun of its own, next to the identities it adds.
@route("/me")
@tag("Site Linked Identities")
namespace SiteIdentities {
  /** List the authenticated User's Linked identities */
  @get
  @route("/identities")
  op list():
    | {
        @statusCode statusCode: 200;
        @body body: SiteLinkedIdentities;
      }
    | SiteErrorResponse;

  /** Start linking another Sign-in provider account to the authenticated User, proving the
   * password (or a fresh provider login or Passkey check) as adding a Passkey does. Works like
   * `start` of a sign-in, but the flow cookie also names the User, and the shared callback
   * adds the provider's subject to that User whatever email the provider reports; the owner
   * is then mailed a notice with a link that undoes it. The browser is sent on to
   * `redirectUrl`; the callback lands on the account security page, with the `error` code
   * of a refusal (see SiteSigninError). 400 on a blank password of a User who has one, 403 on
   * a wrong password (it feeds the Login throttle: 429 while its delay runs) or, for a User with
   * none, no fresh proof, 404 for a provider that is not
   * configured. */
  @post
  @route("/identity-links")
  op linksCreate(@body body: SiteIdentityLinkInput):
    | {
        @statusCode statusCode: 200;

        /** The flow cookie */
        @header("Set-Cookie") @secret setCookie: string;

        @body body: SiteIdentityLinkStarted;
      }
    | SiteErrorResponse;

  /** Unlink an identity, proving the password (or a fresh provider login or Passkey check) as a
   * link does. 400 on a blank password of a User who has one, 403 on a wrong password (it feeds the
   * Login throttle: 429 while its delay runs) or, for a User with none, no fresh proof, 409 when it would leave the User no way to sign in (no password
   * and no other identity). Every other session ends; the acting one continues under the
   * cookie set here. */
  @delete
  @route("/identities/{identityId}")
  op unlink(@path identityId: EntityId, @body body: SiteIdentityUnlinkInput):
    | {
        @statusCode statusCode: 204;

        /** The acting session reissued under the new session epoch */
        @header("Set-Cookie") @secret setCookie: string;
      }
    | SiteErrorResponse;
}
