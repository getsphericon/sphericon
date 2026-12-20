using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Topic resource: a subject a person can leave as a whole, named for the people who read it (ADR 0276) */
@resource("topics")
@segment("topics")
@example(topicExample)
model TopicResource {
  /** Unique identifier */
  @key("topicId")
  id: EntityId;

  /** The name a person reads when they leave the topic */
  name: string;

  /** When the topic was archived; null while it is kept */
  archivedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match` */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** A page of the Workspace's Topics. Newest first with the id as the tiebreaker (ADR 0222); it counts no total: follow `nextCursor` until it is null. */
@example(#{ items: #[topicExample], nextCursor: null })
model TopicList is CursorPage<TopicResource>;

@tag("Topics")
interface Topics
  extends ExternalCrudArchivableConditional<
      TopicResource,
      CreateTopicInput,
      UpdateTopicInput,
      ApiTokenScope.topicsRead,
      ApiTokenScope.topicsWrite,
      ArchivedFilter,
      TopicList
    > {}

/** A Topic as the API shows it */
const topicExample: TopicResource = #{
  id: "top_01HZX8P1Q2R3S4T5V6W7X8Y9Z0",
  name: "Promotions",
  archivedAt: null,
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};
