using TypeSpec.Http;

namespace Sphericon;

/** A published Legal document version, as the console shows it */
model StaffLegalDocumentVersion {
  /** The label it was published with */
  label: LegalDocumentLabel;

  /** When it was published, and took effect */
  publishedAt: Timestamp;

  /** The Staff member who published it */
  publishedBy: StaffResource;
}

/** Every published version of an item's Legal document, the latest (the current one) first */
model StaffLegalDocumentVersionList {
  items: StaffLegalDocumentVersion[];
}

/** A Sign-up item of the Instance (ADR 0062) with its Legal document's draft and current
 * version */
model StaffSignupItemResource {
  /** Unique identifier */
  id: EntityId;

  /** The item's key: its Legal document's public page is served under it */
  key: SignupItemKey;

  /** What the sign-up form shows */
  title: SignupItemTitle;

  kind: SignupItemKind;

  /** Where the item stands in the sign-up form, smallest first */
  position: int32;

  /** Whether the item stands for consent to the operator's mailings */
  mailingsConsent: boolean;

  /** The draft of the next version, blank until one is written. A visitor never sees it, and a
   * blank one is no draft to publish. */
  draft: LegalDocumentMarkdown;

  /** The version in effect, absent until one is published. Visitors see the item only once it
   * has one. */
  currentVersion?: StaffLegalDocumentVersion;

  /** When the item was deleted, absent while it is in use. A deleted item is no longer asked or
   * listed, its public page is gone and it cannot be changed; its published versions and Users'
   * answers stay, and it is still read by id. */
  discardedAt?: Timestamp;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** The Instance's Sign-up items, in the order of the sign-up form */
model StaffSignupItemList {
  items: StaffSignupItemResource[];
}

/** Add a Sign-up item. It goes after the existing ones. */
model StaffSignupItemInput {
  /** Unique across the Instance, and never changed */
  key: SignupItemKey;

  title: SignupItemTitle;

  /** Never changed */
  kind: SignupItemKind;

  /** Mark the item as consent to the operator's mailings: only one item of the Instance. It is
   * read of an optional consent only, and an item of another kind is added without it. */
  mailingsConsent?: boolean;
}

/** Change a Sign-up item */
model StaffSignupItemUpdate {
  /** A new title. It is not a new version of the Legal document: the form shows it at once. */
  title?: SignupItemTitle;

  /** Mark or unmark the item as consent to the operator's mailings: only an optional consent,
   * and only one item of the Instance */
  mailingsConsent?: boolean;
}

/** The new order of the sign-up form: the id of every Sign-up item that is not deleted, each
 * once */
model StaffSignupItemOrder {
  ids: EntityId[];
}

/** Save the draft of an item's Legal document */
model StaffLegalDocumentDraftInput {
  draft: LegalDocumentMarkdown;
}

/** Publish the draft as a new version */
model StaffLegalDocumentPublishInput {
  /** Unique among the item's versions. Surrounding spaces are trimmed, and a label that is empty
   * then is refused (400). */
  label: LegalDocumentLabel;
}

// The Staff surface has no resource model with a `@key`: its nouns are hand-written (ADR 0330).  The routes of its operations extend it.
@route("/sign-up-items")
@tag("StaffMember Signup Items")
namespace StaffSignUpItems {
  /** The Instance's Sign-up items, deleted ones left out, in the order of the sign-up form */
  @get
  @requiresStaffPermissions(#[StaffPermission.signupItemsRead])
  op list(): StaffSignupItemList | Problem;

  /** Add a Sign-up item. A mailings consent on an item that is not an optional consent is ignored;
   * a taken key and a second mailings consent are refused (409). */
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

  /** Change a Sign-up item. A blank title and a mailings consent on an item that is not an
   * optional consent are refused (400), a second mailings consent (409); a deleted item is not
   * found. */
  @patch
  @route("/{signUpItemId}")
  @requiresStaffPermissions(#[StaffPermission.signupItemsWrite])
  op update(@path signUpItemId: EntityId, @body body: StaffSignupItemUpdate):
    | StaffSignupItemResource
    | Problem;

  /** Delete the Sign-up item: it leaves the sign-up form, its public page and this list at once,
   * and is never restored; its published versions and Users' answers stay. Deleting a deleted item
   * changes nothing. The item that stands for consent to the operator's mailings is refused (400)
   * until it is unmarked. */
  @delete
  @route("/{signUpItemId}")
  @requiresStaffPermissions(#[StaffPermission.signupItemsWrite])
  op delete(@path signUpItemId: EntityId): NoContentResponse | Problem;

  /** Every published version of the item's Legal document with who published it and when, the
   * latest first */
  @get
  @route("/{signUpItemId}/versions")
  @requiresStaffPermissions(#[StaffPermission.signupItemsRead])
  op listVersions(@path signUpItemId: EntityId):
    | StaffLegalDocumentVersionList
    | Problem;

  /** Save the draft of the item's Legal document. It is edited freely and changes nothing a
   * visitor sees until it is published. A deleted item is not found. */
  @put
  @route("/{signUpItemId}/draft")
  @requiresStaffPermissions(#[StaffPermission.signupItemsWrite])
  op saveDraft(
    @path signUpItemId: EntityId,
    @body body: StaffLegalDocumentDraftInput,
  ): StaffSignupItemResource | Problem;

  /** Publish the draft as a new version under a label: sign-up asks for it at once, Users who
   * signed up before are asked nothing, and it is never changed or removed afterwards. An item whose draft is blank is refused (400), a label the item
   * already has (409); a deleted item is not found. */
  @post
  @route("/{signUpItemId}/versions")
  @requiresStaffPermissions(#[StaffPermission.signupItemsWrite])
  op createVersion(
    @path signUpItemId: EntityId,
    @body body: StaffLegalDocumentPublishInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: StaffSignupItemResource;
      }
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
