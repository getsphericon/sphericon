using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A tracked event shown in the activity feed */
@resource("events")
@segment("events")
@parentResource(SiteWorkspaceResource)
model SiteEventResource {
  /** Unique identifier */
  @key("eventId")
  id: EntityId;

  /** Contact linked to the event, when identified */
  contactId: EntityId | null;

  /** Subject (tracking profile / visitor) the event belongs to */
  subjectId: string;

  /** Email associated with the event, if known */
  email: string | null;

  /** Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer's own */
  action: string;

  /** The applicable sending Channel of a System event, when known. */
  channel?: ChannelStateChannel;

  /** Typed details for a System event. An Event can retain only its anonymous evidence after Erasure. */
  system?: SystemHistoryEvent;

  /** Event properties, including open properties of customer and Instance activity actions. */
  properties: JsonObject | null;

  /**
   * The subject the Contact received on the email the event is about, merge tags filled; null for
   * an event that is about no email, or whose email kept no subject (erased with the Contact)
   */
  emailSubject: string | null;

  /**
   * The Tag a Contact was tagged or untagged with, by the name the event recorded; its id is null
   * once the Workspace no longer has the Tag. Null for any other event.
   */
  tag: SiteEventReference | null;

  /**
   * The Custom field whose value changed, by its name, or by the key the event recorded with a
   * null id once the field is no longer defined. Null for any other event.
   */
  customField: SiteEventReference | null;

  /**
   * The Automation the event is about (an Enrollment's, or the one whose message it is about),
   * while the Workspace has it, archived or not; null otherwise.
   */
  automation: SiteEventReference | null;

  /**
   * The Topic an email opt-out or return is of, by the name the Workspace gives it now, archived or
   * not (ADR 0276); null for any other event, and for a Topic the Workspace has no record of.
   */
  topic: SiteEventReference | null;

  /**
   * The Broadcast whose message the event is about, while the Workspace has it, archived or not;
   * null otherwise.
   */
  broadcast: SiteEventBroadcastReference | null;

  /** When the event happened: the time the source gave, or when it was published if it gave none */
  occurredAt: Timestamp;

  /** When the event was recorded */
  createdAt: Timestamp;
}

/** A record an event names, as the Workspace has it now */
model SiteEventReference {
  /** The record's id; null once the Workspace no longer has it */
  id: EntityId | null;

  /** Its name */
  name: string;
}

/** The Broadcast an event names, as the Workspace has it now */
model SiteEventBroadcastReference {
  /** The Broadcast's id */
  id: EntityId;

  /** Its name */
  name: string;

  /** The Channel it sends on, whose pages open it */
  channel: BroadcastChannel;
}

/** Daily counts on the Contact's activity timeline, in Workspace report days. */
model SiteContactTimeline {
  days: string[];
  points: SiteContactTimelinePoint[];
}

model SiteContactTimelinePoint {
  day: string;
  action: string;
  count: int32;
}

/** Distinct event actions seen in a workspace (for segment/filter pickers) */
model SiteEventActionsResult {
  actions: string[];

  /** The actions of a message's sent, delivery and engagement System events, on every Channel:
   * the Events an Event filter may test by what sent the message (`sentBy`) */
  messageActions: string[];
}

/** The property keys seen on the most recent events of an action, sorted (for the Enrollment key
 * picker): a hint, not a catalogue, since property keys have none */
model SiteEventPropertyKeysResult {
  keys: string[];
}

// Read-only activity feed + an actions metadata collection action.
// Nested via @parentResource + @autoRoute.
@tag("Site Events")
namespace SiteEvents {
  /** List events for the site UI, the newest first by `occurredAt`, and by id among those of one moment (ADR 0342) */
  @listsResource(SiteEventResource)
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(
    ...ResourceCollectionParameters<SiteEventResource>,
    ...PageQuery,

    /** Filter by event action */
    @query action?: string,

    /** Filter by the Contact the event resolved to (the stable identity link) */
    @query contactId?: EntityId,

    /** Filter by the Broadcast whose message the event is about */
    @query broadcastId?: EntityId,

    /** Filter by the Automation the event is about (an Enrollment's, or the one whose message it
     * is about) */
    @query automationId?: EntityId,

    /** List the opens and clicks made by software (machine engagement) too; omitted, they are left out */
    @query includeMachine?: boolean,

    /**
     * Only the events that happened at or after this time (`occurredAt`, not when they were
     * recorded): an event loaded as history is found at the time it happened. To follow new events,
     * use Webhook endpoints rather than this filter; history is not delivered to them.
     */
    @query occurredAfter?: Timestamp,

    /**
     * Only the events that happened strictly before this time (`occurredAt`, not when they were
     * recorded): an event loaded as history is found at the time it happened. To follow new events,
     * use Webhook endpoints rather than this filter; history is not delivered to them.
     */
    @query occurredBefore?: Timestamp,
  ): Page<SiteEventResource> | SiteErrorResponse;

  /** Distinct event actions in the workspace, sorted — powers the segment builder */
  @collectionAction(SiteEventResource, "actions")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op actions(...ResourceCollectionParameters<SiteEventResource>):
    | SiteEventActionsResult
    | SiteErrorResponse;

  /** The property keys of the most recent events of the action, distinct and sorted — powers the
   * automation Trigger's Enrollment key picker */
  @collectionAction(SiteEventResource, "property-keys")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op propertyKeys(
    ...ResourceCollectionParameters<SiteEventResource>,

    /** The event action whose recent events are read */
    @query action: string,
  ): SiteEventPropertyKeysResult | SiteErrorResponse;
}

/** A tracking item as received, including unsuccessful submissions (ADR 0199). */
model SiteTrackingAttempt {
  id: EntityId;
  requestId: string;
  receivedAt: Timestamp;

  /** Browser, server, backfill or the permanent platform ID of an Event source. */
  source: string;

  /** The authenticated Event source input, when the attempt came through one. */
  inputId?: EntityId;

  /** The call the attempt records. */
  call: SiteTrackingCall;

  /** The Event's action; empty for any other call. */
  action: string;

  outcome: SiteTrackingOutcome;
  reason: string;
  payload: JsonObject | null;
  identityTokenPresent: boolean;
  identityVerification: string;
}

enum SiteTrackingCall {
  event,
  identify,
  group,
  `alias`,
}
enum SiteTrackingOutcome {
  pending,
  accepted,
  duplicate,
  rejected,
  ignored,
  testParsed,
  testIgnored,
  testRejected,
}

@tag("Live Events")
namespace SiteLiveEvents {
  /** Tracking attempts received in the last 24 hours, newest first. */
  @list
  @get
  @requiresPermissions(#[])
  @action("live-events")
  @autoRoute
  op list(
    ...ResourceParameters<SiteWorkspaceResource>,
    ...PageQuery,
    @query source?: string,

    /** The Event source input whose attempts are listed. */
    @query inputId?: EntityId,

    @query call?: SiteTrackingCall,
    @query action?: string,
    @query outcome?: SiteTrackingOutcome,
    @query identifier?: string,
  ): Page<SiteTrackingAttempt> | SiteErrorResponse;
}

@tag("Site Events")
namespace SiteContactTimelines {
  /** The last 30 report days of one Contact's events, by occurrence and action. */
  @get
  @requiresPermissions(#[])
  @action("timeline")
  @autoRoute
  op get(
    ...ResourceParameters<SiteContactResource>,
    @query includeMachine?: boolean,
  ): SiteContactTimeline | SiteErrorResponse;
}
