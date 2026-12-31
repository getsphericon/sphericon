using TypeSpec.Http;

namespace Sphericon;

/** One version of a Sign-up item's line, as the Staff console shows it */
model StaffSignupItemVersion {
  /** The number of the version within the item: 1, 2, 3 */
  number: int32;

  line: SignupItemLine;

  /** When it was saved, and took effect */
  createdAt: Timestamp;

  /** The Staff member who saved it */
  createdBy: StaffResource;
}

/** Every version of an item's line, the latest (the current one) first */
model StaffSignupItemVersionList {
  items: StaffSignupItemVersion[];
}

/** A Sign-up item of the Instance (ADR 0062) with the current version of its line */
model StaffSignupItemResource {
  /** Unique identifier */
  id: EntityId;

  key: SignupItemKey;
  kind: SignupItemKind;

  /** Where the item stands in the sign-up form, smallest first */
  position: int32;

  /** Whether the item stands for consent to the operator's mailings */
  mailingsConsent: boolean;

  /** The version of the line in effect. Absent for an item from before items had a line
   * (ADR 0407): sign-up does not ask it until one is saved. */
  currentVersion?: StaffSignupItemVersion;

  /** When the item was deleted, absent while it is in use. A deleted item is no longer asked or
   * listed and cannot be changed; its versions and Users' answers stay, and it is still read by
   * id. */
  discardedAt?: Timestamp;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** The Instance's Sign-up items, in the order of the sign-up form */
model StaffSignupItemList {
  items: StaffSignupItemResource[];
}

/** Add a Sign-up item. It goes after the existing ones, and sign-up asks it at once. */
model StaffSignupItemInput {
  /** Unique across the Instance, and never changed */
  key: SignupItemKey;

  /** The first version of the line. Surrounding spaces are trimmed. */
  line: SignupItemLine;

  /** Never changed */
  kind: SignupItemKind;

  /** Mark the item as consent to the operator's mailings: only one item of the Instance. It is
   * read of an optional consent only, and an item of another kind is added without it. */
  mailingsConsent?: boolean;
}

/** Change a Sign-up item */
model StaffSignupItemUpdate {
  /** The line. One that differs from the current version makes the next version, which sign-up
   * asks at once; surrounding spaces are trimmed. */
  line?: SignupItemLine;

  /** Mark or unmark the item as consent to the operator's mailings: only an optional consent,
   * and only one item of the Instance */
  mailingsConsent?: boolean;
}

/** The new order of the sign-up form: the id of every Sign-up item that is not deleted, each
 * once */
model StaffSignupItemOrder {
  ids: EntityId[];
}

// The Staff surface has no resource model with a `@key`: its nouns are hand-written (ADR 0330).  The routes of its operations extend it.
@route("/sign-up-items")
@tag("StaffMember Signup Items")
namespace StaffSignUpItems {
  /** The Instance's Sign-up items, deleted ones left out, in the order of the sign-up form */
  @get
  @requiresStaffPermissions(#[StaffPermission.signupItemsRead])
  op list(): StaffSignupItemList | Problem;

  /** Add a Sign-up item. A line that is not text and `https` links on one line is refused (400). A
   * mailings consent on an item that is not an optional consent is ignored; a taken key and a
   * second mailings consent are refused (409). */
  @post
  @requiresStaffPermissions(#[StaffPermission.signupItemsWrite])
  op create(@body body: StaffSignupItemInput):
    | {
        @statusCode statusCode: 201;
        @body body: StaffSignupItemResource;
      }
    | Problem;

  /** One Sign-up item, a deleted one too */
  @get
  @route("/{signUpItemId}")
  @requiresStaffPermissions(#[StaffPermission.signupItemsRead])
  op get(@path signUpItemId: EntityId): StaffSignupItemResource | Problem;

  /** Change a Sign-up item. A changed line is its next version: sign-up asks it at once, and Users
   * who signed up before are asked nothing. A line that is not text and `https` links on one line
   * and a mailings consent on an item that is not an optional consent are refused (400), a second
   * mailings consent (409); a deleted item is not found. */
  @patch
  @route("/{signUpItemId}")
  @requiresStaffPermissions(#[StaffPermission.signupItemsWrite])
  op update(@path signUpItemId: EntityId, @body body: StaffSignupItemUpdate):
    | StaffSignupItemResource
    | Problem;

  /** Delete the Sign-up item: it leaves the sign-up form and this list at once, and is never
   * restored; its versions and Users' answers stay. Deleting a deleted item
   * changes nothing. The item that stands for consent to the operator's mailings is refused (400)
   * until it is unmarked. */
  @delete
  @route("/{signUpItemId}")
  @requiresStaffPermissions(#[StaffPermission.signupItemsWrite])
  op delete(@path signUpItemId: EntityId): NoContentResponse | Problem;

  /** Every version of the item's line with who saved it and when, the latest first */
  @get
  @route("/{signUpItemId}/versions")
  @requiresStaffPermissions(#[StaffPermission.signupItemsRead])
  op listVersions(@path signUpItemId: EntityId):
    | StaffSignupItemVersionList
    | Problem;
}

// The path is hand-written: the order is a singleton beside the collection, not a member of it
// (ADR 0330).
@route("/sign-up-item-order")
@tag("StaffMember Signup Items")
namespace StaffSignUpItemOrder {
  /** Put the Sign-up items in a new order, the order the sign-up form asks them in. A list that
   * is not the id of every item that is not deleted, exactly once, is refused (400). */
  @put
  @requiresStaffPermissions(#[StaffPermission.signupItemsWrite])
  op replace(@body body: StaffSignupItemOrder): StaffSignupItemList | Problem;
}
