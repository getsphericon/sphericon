using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

// An SMS Broadcast's own contract (ADR 0210): its resource, create, update and figures, and its
// Test send. What every Channel shares (Send, Schedule, Cancel, the review, archiving) stays on
// `/broadcasts/{broadcastId}`.

/**
 * The delivery figures of an SMS broadcast: those every Channel reports, and the deliveries its
 * provider reports (ADR 0079) with the delivery rate built on them. SMS reports no opens, bounces or
 * complaints.
 */
model SiteSmsBroadcastFigures {
  ...SiteBroadcastFigures;

  /** Messages sent whose Sending window judged them by a single time zone (ADR 0134): the recipient could be in one zone only, so the window held exactly to its hours */
  singleZoneCount: int32;

  /** Messages the provider reported delivered, read from the delivery result stamped on each message */
  deliveredCount: int32;

  /** Messages the carrier could not deliver, read from the delivery result stamped on each message */
  undeliveredCount: int32;

  /** Distinct texts the provider refused for their content (ADR 0290) */
  contentRefusedCount: int32;

  /** Messages the provider reported delivered ÷ messages sent (0–1) */
  deliveryRate: float32;
}

/** An SMS broadcast as its editor and its report read it (ADR 0210) */
@resource("sms-broadcasts")
@segment("sms-broadcasts")
@parentResource(SiteWorkspaceResource)
model SiteSmsBroadcastResource {
  ...SiteBroadcastStateOf<SiteSmsBroadcastFigures>;
  ...SiteBroadcastFieldsOf<SiteSmsBroadcastVariant>;

  /** When the broadcast was held for content refusals, if it ever was (ADR 0290) */
  contentHeldAt?: Timestamp;
}

/** Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400. */
model SiteCreateSmsBroadcastInput {
  ...SiteCreateBroadcastFields;

  /** What the broadcast says, one Variant, or up to 8 for a Split test (ADR 0152); omitted is an empty text with link tracking on */
  @minItems(1)
  @maxItems(8)
  variants?: SmsBroadcastVariantInput[];
}

/** Request body for updating a draft SMS broadcast: every field its editor writes, as the editor holds them (ADR 0203) */
@takesTheRead(SiteSmsBroadcastResource)
model SiteUpdateSmsBroadcastInput {
  ...SiteBroadcastFieldsOf<SiteSmsBroadcastVariantInput>;
}

/** Request body for the Test send of an SMS broadcast */
model SiteTestSendSmsBroadcastInput {
  /** Phone number to send the rendered text to, in international format with its country code (+14155550100); a value that is no such number is a 400 */
  phone: string;
}

/**
 * An SMS broadcast's create, read, save and Test send (ADR 0210). A broadcast of another Channel is
 * not found through them (404), as one that does not exist.
 */
@tag("Site Broadcasts")
interface SiteSmsBroadcasts {
  /** Create a draft SMS broadcast, which sends on SMS from then on */
  @createsResource(SiteSmsBroadcastResource)
  @post
  @autoRoute
  @requiresPermissions(#[])
  create(
    ...ResourceCollectionParameters<SiteSmsBroadcastResource>,
    @body body: SiteCreateSmsBroadcastInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteSmsBroadcastResource;
      }
    | SiteErrorResponse;

  /** Read an SMS broadcast, its progress included while it is sending */
  @readsResource(SiteSmsBroadcastResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteSmsBroadcastResource>):
    | SiteSmsBroadcastResource
    | SiteErrorResponse;

  /** Save a draft SMS broadcast whole (ADR 0203). An archived broadcast is a 409, and so is one past draft. */
  @updatesResource(SiteSmsBroadcastResource)
  @put
  @autoRoute
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteSmsBroadcastResource>,
    @body body: SiteUpdateSmsBroadcastInput,
  ): SiteSmsBroadcastResource | SiteErrorResponse;

  /**
   * Send the rendered text of an SMS broadcast to the phone number given, through the broadcast's
   * Integration, with sample merge data. It skips Send-eligibility and leaves no message and no
   * figure.
   */
  @action("test-send")
  @autoRoute
  @requiresPermissions(#[])
  testSend(
    ...ResourceParameters<SiteSmsBroadcastResource>,
    @body body: SiteTestSendSmsBroadcastInput,
  ): NoContentResponse | SiteErrorResponse;
}
