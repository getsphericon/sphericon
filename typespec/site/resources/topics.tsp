import "../../common/cursor-pages.tsp";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Request body for renaming a topic from the console: the /api body, which a console write never gives a `revision` (ADR 0205) */
@takesTheRead(SiteTopicResource)
model SiteUpdateTopicInput {
  ...UpdateTopicInput;
}

/** An Automation that belongs to a topic, as the topic's page lists it (ADR 0276) */
model SiteTopicAutomation {
  /** The Automation's id */
  id: EntityId;

  /** The Automation's name */
  name: string;

  /** Whether the Automation is sending: only an active one holds its topic against an archive */
  activityState: AutomationActivityState;
}

/** A Broadcast that belongs to a topic, as the topic's page lists it (ADR 0276) */
model SiteTopicBroadcast {
  /** The Broadcast's id */
  id: EntityId;

  /** The Broadcast's name */
  name: string;

  /** The Channel the Broadcast sends on */
  channel: BroadcastChannel;

  /** Where the Broadcast is in its sending: only a scheduled or sending one holds its topic against an archive */
  sendState: BroadcastSendState;
}

/** Topic resource used by the site UI (ADR 0276) */
@resource("topics")
@segment("topics")
@parentResource(SiteWorkspaceResource)
model SiteTopicResource {
  /** Unique identifier */
  @key("topicId")
  id: EntityId;

  /** The name a person reads when they leave the topic */
  name: string;

  /** When the topic was archived; null while it is kept */
  archivedAt: Timestamp | null;

  /** The kept Automations that belong to the topic, by id: what the topic's page lists. Filled by a read, empty in the answer of a write */
  automations: SiteTopicAutomation[];

  /** The kept Broadcasts that belong to the topic, by id: what the topic's page lists. Filled by a read, empty in the answer of a write */
  broadcasts: SiteTopicBroadcast[];

  /** The revision of the state this answer shows (ADR 0119): an update may carry it, and it is ignored (ADR 0205) */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

@tag("Site Topics")
interface SiteTopics
  extends WorkspaceCrudArchivable<
      SiteTopicResource,
      CreateTopicInput,
      SiteUpdateTopicInput,
      #[],
      #[],
      ArchivedFilter & SiteListSearch,
      SiteTopicChoice
    > {}
