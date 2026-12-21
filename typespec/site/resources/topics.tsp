using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Editable values for creating a Topic in the console. */
model SiteCreateTopicInput {
  @minLength(1)
  name: Name;
}

/** Replacement editable values for renaming a Topic in the console. */
model SiteUpdateTopicInput {
  @minLength(1)
  name: Name;
}

/** The ID of the Topic created in the console. */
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
interface SiteTopics {
  /** List Topics in the Workspace. */
  @listsResource(SiteTopicResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  list(
    ...ResourceCollectionParameters<SiteTopicResource>,

    /** Page number (1-based). */
    @query @minValue(1) page?: int32 = 1,

    /** Page size. */
    @query
    @minValue(1)
    @maxValue(100)
    pageSize?: int32 = 25,

    /** Lists archived Topics instead of kept Topics when true. */
    @query archived?: boolean,

    ...SiteListSearch,
  ):
    | {
        /** Topic rows for this page. */
        items: SiteTopicResource[];

        /** Page number (1-based). */
        page: int32;

        /** Page size. */
        pageSize: int32;

        /** Total number of matching Topics. */
        totalItems: int32;

        /** Total number of pages. */
        totalPages: int32;
      }
    | SiteErrorResponse;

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
    | SiteTopicResource
    | SiteErrorResponse;

  /** Restore an archived Topic. */
  @action("unarchive")
  @autoRoute
  @requiresPermissions(#[])
  unarchive(...ResourceParameters<SiteTopicResource>):
    | SiteTopicResource
    | SiteErrorResponse;
}
