using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Editable values for creating a Topic in the frontend. */
model SiteCreateTopicInput {
  @minLength(1)
  name: Name;
}

/** Replacement editable values for renaming a Topic in the frontend. */
model SiteUpdateTopicInput {
  @minLength(1)
  name: Name;
}

/** The ID of the Topic created in the frontend. */
model SiteCreatedTopic {
  id: EntityId;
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

/** Topic row in the frontend list (ADR 0276) */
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

  /** The kept Automations that belong to the Topic, ordered by ID */
  automations: SiteTopicAutomation[];

  /** The kept Broadcasts that belong to the Topic, ordered by ID */
  broadcasts: SiteTopicBroadcast[];

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

@tag("Site Topics")
interface SiteTopics {
  /** List Topics in the Workspace. */
  @listsResource(SiteTopicResource)
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  list(
    ...ResourceCollectionParameters<SiteTopicResource>,
    ...PageQuery,

    /** Lists archived Topics instead of kept Topics when true. */
    @query archived?: boolean,

    ...SiteListSearch,
  ): Page<SiteTopicResource> | SiteErrorResponse;

  /** Create a Topic from its name. */
  @createsResource(SiteTopicResource)
  @post
  @autoRoute
  @requiresPermissions(#[])
  create(
    ...ResourceCollectionParameters<SiteTopicResource>,
    @body body: SiteCreateTopicInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteCreatedTopic;
      }
    | SiteErrorResponse;

  /** Resolve the label and availability of a saved Topic. */
  @readsResource(SiteTopicResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteTopicResource>):
    | SiteTopicChoice
    | SiteErrorResponse;

  /** Replace a kept Topic's editable values. */
  @updatesResource(SiteTopicResource)
  @put
  @autoRoute
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteTopicResource>,
    @body body: SiteUpdateTopicInput,
  ): NoContentResponse | SiteErrorResponse;

  /** Archive a Topic. Refused while live work uses it. */
  @action("archive")
  @autoRoute
  @requiresPermissions(#[])
  archive(...ResourceParameters<SiteTopicResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Restore an archived Topic. Refused while a kept Topic has its name. */
  @action("unarchive")
  @autoRoute
  @requiresPermissions(#[])
  unarchive(...ResourceParameters<SiteTopicResource>):
    | NoContentResponse
    | SiteErrorResponse;
}
