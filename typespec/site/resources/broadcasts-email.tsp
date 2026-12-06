using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

// An email Broadcast's own contract (ADR 0210): its resource, create, update and figures, and its
// Test send.
// What every Channel shares (Send, Schedule, Cancel, the review, archiving) stays on
// `/broadcasts/{id}`.

/**
 * The delivery figures of an email broadcast: those every Channel reports, and the opens,
 * deliveries, bounces, complaints and captured mail email reports, with the rates built on them and
 * the split by Mailbox provider. Email has no Sending window and no undelivered message.
 */
model SiteEmailBroadcastFigures {
  ...SiteBroadcastFigures;
  ...SiteBroadcastRevenue;

  /** Tracked messages that were opened */
  openedCount: OpenCount;

  /** Distinct tracked messages opened by a machine. Null when Events from the start of sending may have expired. */
  machineOpenedCount: OpenCount | null;

  /** How long Events are kept, in whole days. Zero means they are kept forever. */
  eventsRetentionDays: int32;

  /** Messages the provider reported delivered, read from the delivery result stamped on each message */
  deliveredCount: int32;

  /** Messages the provider reported bounced, read from the delivery result stamped on each message */
  bouncedCount: int32;

  /** Messages a recipient complained about, read from the delivery result stamped on each message */
  complainedCount: int32;

  /** Messages that went through a Test inbox: captured, not delivered; they count as delivered too */
  capturedCount: int32;

  /** Messages handed to the provider ÷ recipients targeted (0–1) */
  deliveryRate: float32;

  /** Unique opens ÷ tracked messages sent (0–1) */
  openRate: OpenRate;

  /** Unique clicks ÷ unique opens (0–1) */
  clickToOpenRate: OpenRate;

  /** The messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Null once message retention has frozen the figures (ADR 0143): the messages the rows are read from are gone. */
  mailboxProviders: MailboxProviderFigures[] | null;
}

/** An email broadcast as its editor and its report read it (ADR 0210) */
model SiteEmailBroadcastResource {
  ...SiteBroadcastStateOf<SiteEmailBroadcastFigures>;
  ...SiteBroadcastFieldsOf<SiteEmailBroadcastContent>;

  /** Version of the editor that rendered the email document; null without one */
  editorVersion: string | null;

  /** Warnings of the lint over the stored email content (ADR 0040); set on the read of a draft and on the response of a save, never block a save or Schedule */
  warnings?: LintFinding[];
}

/** Request body for creating an email broadcast: an omitted field takes its default */
model SiteCreateEmailBroadcastInput {
  ...SiteCreateBroadcastFields;

  /** What the broadcast says; omitted is an empty subject and body from the integration's default sender */
  content?: EmailBroadcastContentInput;
}

/** Request body for updating a draft email broadcast: every field its editor writes, as the editor holds them (ADR 0203) */
@takesTheRead(SiteEmailBroadcastResource)
model SiteUpdateEmailBroadcastInput {
  ...SiteBroadcastFieldsOf<SiteEmailBroadcastContentInput>;
}

/** Request body for the Test send of an email broadcast */
model SiteTestSendEmailBroadcastInput {
  /** Address to send the rendered preview to */
  email: EmailAddress;
}

/** What the Test send of an email broadcast did */
model SiteTestSendEmailBroadcastResult {
  /**
   * The From address of the preview. A Workspace with a verified Sending domain gets its own
   * domain; one without gets the System sender, which is not the address Contacts will see.
   */
  from: EmailAddress;

  /**
   * true when the Integration the broadcast sends through keeps what it is sent (a Test inbox):
   * the preview was captured there, not sent to the address named.
   */
  captured: boolean;
}

/**
 * An email broadcast's create, read, save and Test send (ADR 0210). A broadcast of another Channel
 * is not found through them (404), as one that does not exist.
 */
@route("/workspaces/{workspaceId}/broadcasts/email")
@tag("Site Broadcasts")
interface SiteEmailBroadcasts {
  /** Create a draft email broadcast, which sends on email from then on */
  @post
  @requiresPermissions(#[])
  create(
    @path workspaceId: EntityId,
    @body body: SiteCreateEmailBroadcastInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEmailBroadcastResource;
      }
    | Problem;

  /** Read an email broadcast, its progress included while it is sending and its lint warnings while it is a draft */
  @get
  @route("/{id}")
  @requiresPermissions(#[])
  get(@path workspaceId: EntityId, @path id: EntityId):
    | SiteEmailBroadcastResource
    | Problem;

  /** Save a draft email broadcast whole (ADR 0203). An archived broadcast is a 409, and so is one past draft. */
  @put
  @route("/{id}")
  @requiresPermissions(#[])
  update(
    @path workspaceId: EntityId,
    @path id: EntityId,
    @body body: SiteUpdateEmailBroadcastInput,
  ): SiteEmailBroadcastResource | Problem;

  /**
   * Send a one-off rendered preview of an email broadcast to the address given, through the
   * broadcast's Integration, with sample merge data. It skips Send-eligibility and leaves no message
   * and no figure. While the Workspace has no verified Sending domain the preview goes from the
   * System sender and only to the asking User's own address (ADR 0041): another address is refused
   * with 422, the System sender's caps answer 429.
   */
  @post
  @route("/{id}/test-send")
  @requiresPermissions(#[])
  testSend(
    @path workspaceId: EntityId,
    @path id: EntityId,
    @body body: SiteTestSendEmailBroadcastInput,
  ): SiteTestSendEmailBroadcastResult | Problem;
}
