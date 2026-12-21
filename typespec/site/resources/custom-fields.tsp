using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Request body for updating a custom field from the console: the /api body without its `revision`, which a console write never names (ADR 0205) */
@takesTheRead(SiteCustomFieldResource)
model SiteUpdateCustomFieldInput {
  ...OmitProperties<UpdateCustomFieldInput, "revision">;
}

/** Custom field definition — a typed, named Contact attribute (ADR 0006). Auto-created
 on first sight from Identify; the catalogue feeds the segment builder. */
@resource("custom-fields")
@segment("custom-fields")
@parentResource(SiteWorkspaceResource)
model SiteCustomFieldResource {
  /** Unique identifier */
  @key("customFieldId")
  id: EntityId;

  /** Machine key — how values are addressed in custom fields and segment conditions */
  key: string;

  /** Display name (renameable) */
  name: string;

  /** Value type: inferred from the first value, changed by an owner or admin */
  type: CustomFieldType;

  /** The tests a Condition takes on this field, by its type, each with its operators */
  conditionTests: CustomFieldConditionTests;

  /** The revision of the state this answer shows (ADR 0119): an update may carry it, and it is ignored (ADR 0205) */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

// The catalogue: created by use, listed, renamed and retyped. Nested via @parentResource + @autoRoute.
@tag("Site Custom Fields")
namespace SiteCustomFields {
  /** List the workspace's custom field definitions */
  @listsResource(SiteCustomFieldResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(...ResourceCollectionParameters<SiteCustomFieldResource>):
    | Page<SiteCustomFieldResource>
    | SiteErrorResponse;

  /** Get one custom field definition: what its editor opens with and reloads */
  @readsResource(SiteCustomFieldResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op get(...ResourceParameters<SiteCustomFieldResource>):
    | SiteCustomFieldResource
    | SiteErrorResponse;

  /** Rename a custom field or change its type. Refused with 409 while a segment, a rule or a scheduled broadcast tests the field with an operator the new type does not take (`usedBy` names them). Owners and admins only. */
  @updatesResource(SiteCustomFieldResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.customFieldsManage])
  op update(
    ...ResourceParameters<SiteCustomFieldResource>,
    @body body: SiteUpdateCustomFieldInput,
  ): SiteCustomFieldResource | SiteErrorResponse;

  /** Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field's tests. Reads only. */
  @action("unread-count")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op unreadCount(
    ...ResourceParameters<SiteCustomFieldResource>,

    /** The candidate type */
    @query type: CustomFieldType,
  ): CustomFieldUnreadCount | SiteErrorResponse;
}
