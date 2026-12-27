using TypeSpec.Http;

namespace Sphericon;

/** A Sign-up item in effect at its current version: what the sign-up form asks (ADR 0062) */
model SiteSignupItem {
  key: SignupItemKey;

  /** What the form shows */
  line: SignupItemLine;

  kind: SignupItemKind;

  /** The number of the current version of the line, the one a person accepts */
  version: int32;
}

/** A person's answer to one Sign-up item the form showed (ADR 0062). An item named that is not in
 * effect, a version that is not its current one, or an item named twice refuses the form. */
model SiteSignupItemAnswer {
  key: SignupItemKey;

  /** The number of the version the form showed */
  version: int32;

  /** Whether the box was ticked; absent is unticked. A notice has no box, and its answer only
   * names the version shown. */
  accepted?: boolean;
}

/** The Sign-up items in effect, in the order of the sign-up form */
model SiteSignupItemList {
  items: SiteSignupItem[];
}

// A public list read before sign-in: `key` is an item's name, not a resource id with a `@key`.
@route("/sign-up-items")
@tag("Site Sign-up Items")
namespace SiteSignUpItems {
  /** The Sign-up items in effect: those not deleted that have a line, at its current version.
   * Public; empty when the Instance has none. */
  @useAuth(NoAuth)
  @get
  op list():
    | {
        @statusCode statusCode: 200;
        @body body: SiteSignupItemList;
      }
    | SiteErrorResponse;
}
