using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

// An email Broadcast's own contract (ADR 0210): its resource, create, update and figures, and its
// Test send.
// What every Channel shares (Send, Schedule, Cancel, the review, archiving) stays on
// `/broadcasts/{broadcastId}`.

/**
 * The delivery figures of an email broadcast: those every Channel reports, and the opens,
 * deliveries, bounces, complaints and captured mail email reports, with the rates built on them and
 * the split by Mailbox provider. Email has no Sending window and no undelivered message.
 */
model SiteEmailBroadcastFigures {
  ...SiteBroadcastFigures;

  /** Tracked messages that were opened */
  openedCount: OpenCount;

  /** Distinct tracked messages opened by a machine */
  machineOpenedCount: OpenCount;

  /** Messages the provider reported delivered, read from the delivery result stamped on each message */
  deliveredCount: int32;

  /** Messages the provider reported bounced, read from the delivery result stamped on each message */
  bouncedCount: int32;

  /** Messages the provider reported bounced hard, read from the delivery result stamped on each message: a Soft bounce and a Sender rejection are not among them. The figure a held broadcast's hard bounces are judged by (ADR 0269) */
  hardBouncedCount: int32;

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

  /** The messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Read from the messages at any age (ADR 0215). */
  mailboxProviders: MailboxProviderFigures[];
}

/** An email broadcast as its editor and its report read it (ADR 0210) */
@resource("email-broadcasts")
@segment("email-broadcasts")
@parentResource(SiteWorkspaceResource)
model SiteEmailBroadcastResource {
  ...SiteBroadcastStateOf<SiteEmailBroadcastFigures>;
  ...SiteBroadcastFieldsOf<SiteEmailBroadcastVariant>;

  /** Sender email address; empty for the integration's default. A new value must be an address on a verified Sending domain of the workspace, or the write is a 400; an unchanged one is not checked again, so a draft whose domain lost verification stays editable. */
  @maxLength(320)
  fromEmail: string;

  /** Warnings of the lint over the stored email content (ADR 0040); set on the read of a draft and on the response of a save, never block a save or Schedule */
  warnings?: LintFinding[];
}

/** Request body for creating an email broadcast: an omitted field takes its default */
model SiteCreateEmailBroadcastInput {
  ...SiteCreateBroadcastFields;

  /** Sender email address: it must be on a verified Sending domain of the workspace, or the create is a 400. Null or omitted means the integration's default. */
  fromEmail?: EmailAddress | null;

  /** What the broadcast says, one Variant, or up to 8 for a Split test (ADR 0152); omitted is an empty subject and body from the integration's default sender */
  @minItems(1)
  @maxItems(8)
  variants?: EmailBroadcastVariantInput[];
}

/** Request body for updating a draft email broadcast: every field its editor writes, as the editor holds them (ADR 0203) */
@takesTheRead(SiteEmailBroadcastResource)
model SiteUpdateEmailBroadcastInput {
  ...SiteBroadcastFieldsOf<SiteEmailBroadcastVariantInput>;

  /** Sender email address; empty for the integration's default. A new value must be an address on a verified Sending domain of the workspace, or the write is a 400; an unchanged one is not checked again, so a draft whose domain lost verification stays editable. */
  @maxLength(320)
  fromEmail: string;
}

/** Request body for the Test send of an email broadcast */
model SiteTestSendEmailBroadcastInput {
  /** Address to send the rendered preview to */
  email: EmailAddress;
}

/**
 * An email broadcast's create, read, save and Test send (ADR 0210). A broadcast of another Channel
 * is not found through them (404), as one that does not exist.
 */
@tag("Site Broadcasts")
interface SiteEmailBroadcasts {
  /** Create a draft email broadcast, which sends on email from then on */
  @createsResource(SiteEmailBroadcastResource)
  @post
  @autoRoute
  @requiresPermissions(#[])
  create(
    ...ResourceCollectionParameters<SiteEmailBroadcastResource>,
    @body body: SiteCreateEmailBroadcastInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEmailBroadcastResource;
      }
    | SiteErrorResponse;

  /** Read an email broadcast, its progress included while it is sending and its lint warnings while it is a draft */
  @readsResource(SiteEmailBroadcastResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteEmailBroadcastResource>):
    | SiteEmailBroadcastResource
    | SiteErrorResponse;

  /** Save a draft email broadcast whole (ADR 0203). An archived broadcast is a 409, and so is one past draft. */
  @updatesResource(SiteEmailBroadcastResource)
  @put
  @autoRoute
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteEmailBroadcastResource>,
    @body body: SiteUpdateEmailBroadcastInput,
  ): SiteEmailBroadcastResource | SiteErrorResponse;

  /**
   * Send a one-off rendered preview of an email broadcast to the address given, through the
   * broadcast's Integration, with sample merge data. It is the mail a send of the broadcast makes:
   * the unsubscribe footer, the one-click header, the wrapped links and the open pixel, every token
   * inert (ADR 0256). It skips Send-eligibility and leaves no message and no figure, and the answer
   * names the `sender` that made it. While the Workspace has no verified Sending domain the preview goes from the
   * System sender and only to the asking User's own address (ADR 0041): another address is refused
   * with 400, the System sender's caps answer 429.
   */
  @action("test-send")
  @autoRoute
  @requiresPermissions(#[])
  testSend(
    ...ResourceParameters<SiteEmailBroadcastResource>,
    @body body: SiteTestSendEmailBroadcastInput,
  ): TestSendEmailBroadcastResult | SiteErrorResponse;
}
