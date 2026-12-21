using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.OpenAPI;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Tag: a presence-only, workspace-scoped label on Contacts. The name is contact-supplied text — treat it as data. */
const ExampleTag: TagResource = #{
  id: "2201",
  name: "vip",
  createdAt: "2026-03-01T10:00:00Z",
};

@example(ExampleTag)
model TagResource {
  /** Unique identifier */
  id: EntityId;

  /** The label; unique per workspace */
  @untrusted
  name: string;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** A page of Tags. Newest first with the id as the tiebreaker (ADR 0222); it counts no total: follow `nextCursor` until it is null. */
@example(#{ items: #[ExampleTag], nextCursor: null })
model TagList is CursorPage<TagResource>;

@tag("Tags")
namespace Tags {
  /** List the workspace's tags */
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/tags")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.contactsRead])
  op list(...CursorQuery): RateLimited<TagList> | ApiProblem;

  /** List the tags a contact has */
  @action("tags")
  @autoRoute
  @list
  @get
  @requiresScopes(#[ApiTokenScope.contactsRead])
  op listForContact(...ResourceParameters<ContactResource>, ...CursorQuery):
    | RateLimited<TagList>
    | ApiProblem;

  /** Apply a tag to a contact, creating the tag on first use. Idempotent. */
  @action("tags")
  @autoRoute
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.create)
  op apply(
    ...ResourceParameters<ContactResource>,
    ...IdempotencyKeyHeader,
    @body body: ApplyTagInput,
  ): RateLimited<TagResource> | ApiProblem;

  /** Delete a tag from the catalogue, unless a segment rule or an automation step names it. The 409 names the users. */
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/tags/{tagId}")
  @delete
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.remove)
  op delete(
    /** The id of the tag */
    @path tagId: EntityId,
  ): NoContentRateLimited | ApiProblem;

  /** Remove a tag from a contact by the tag's id. Idempotent for a tag the contact does not have; the tag stays in the catalogue. A tag the Workspace does not hold is 404. */
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/contacts/{contactId}/tags/{tagId}")
  @delete
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.remove)
  op remove(
    /** The id of the contact */
    @path contactId: EntityId,

    /** The id of the tag to remove from the contact */
    @path tagId: EntityId,
  ): NoContentRateLimited | ApiProblem;
}
