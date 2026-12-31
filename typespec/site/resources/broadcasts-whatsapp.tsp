using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

// A WhatsApp Broadcast's own contract (ADR 0210): its resource, create, update and figures. Its Test
// send is the Integration's (`/integrations/{integrationId}/whatsapp-test-send`).

/**
 * The delivery figures of a WhatsApp broadcast: those every Channel reports, and the deliveries and
 * reads Meta reports (ADR 0079) with the delivery rate built on them. A read is no open.
 */
model SiteWhatsAppBroadcastFigures {
  ...SiteBroadcastFigures;

  /** Messages sent whose Sending window judged them by a single time zone (ADR 0134) */
  singleZoneCount: int32;

  /** Messages Meta reported delivered, or that were read with no delivery report */
  deliveredCount: int32;

  /** Messages the person read. A person can switch read receipts off, so a message without one is not unread */
  readCount: int32;

  /** Messages Meta reported undelivered */
  undeliveredCount: int32;

  /** Messages delivered ÷ messages sent (0–1) */
  deliveryRate: float32;
}

/** WhatsApp's content, a Variant of a broadcast, as its editor holds it (ADR 0203) */
model SiteWhatsAppBroadcastVariantFields {
  /** The Channel the content is for: the broadcast's own */
  channel: "whatsapp";

  /** The template and the values it takes, omitted while none is chosen */
  content?: WhatsAppContent;
}

model SiteWhatsAppBroadcastVariant {
  /** The Variant's id, which an update may send back */
  id: EntityId;

  /** The Channel the content is for */
  channel: "whatsapp";

  /** The template and the values it takes, omitted while none is chosen */
  content?: StoredWhatsAppContent;
}

model SiteWhatsAppBroadcastVariantInput {
  /** The id of the Variant the editor read; omitted is the Variant at its place in the list when no Variant names an id, else a new one */
  id?: EntityId;

  ...SiteWhatsAppBroadcastVariantFields;
}

/** A WhatsApp broadcast as its editor and its report read it (ADR 0210) */
@resource("whatsapp-broadcasts")
@segment("whatsapp-broadcasts")
@parentResource(SiteWorkspaceResource)
model SiteWhatsAppBroadcastResource {
  ...SiteBroadcastStateOf<SiteWhatsAppBroadcastFigures>;
  ...SiteBroadcastFieldsOf<SiteWhatsAppBroadcastVariant>;
}

/** Request body for creating a WhatsApp broadcast. A Workspace with no WhatsApp integration is refused with 400. */
model SiteCreateWhatsAppBroadcastInput {
  ...SiteCreateBroadcastFields;

  /** What the broadcast says, one Variant, or up to 8 for a Split test (ADR 0152) */
  @minItems(1)
  @maxItems(8)
  variants?: WhatsAppBroadcastVariantInput[];
}

/** Request body for updating a draft WhatsApp broadcast: every field its editor writes, as the editor holds them (ADR 0203) */
@takesTheRead(SiteWhatsAppBroadcastResource)
model SiteUpdateWhatsAppBroadcastInput {
  ...SiteBroadcastFieldsOf<SiteWhatsAppBroadcastVariantInput>;
}

/** Request body for picking another template for a WhatsApp broadcast held for its template */
model SiteReplaceWhatsAppTemplateInput {
  ...RevisionInput;

  /** The template and the values it takes */
  content: WhatsAppContent;
}

/** A WhatsApp broadcast's create, read and save (ADR 0210). A broadcast of another Channel is not found through them (404). */
@tag("Site Broadcasts")
interface SiteWhatsAppBroadcasts {
  /** Create a draft WhatsApp broadcast, which sends on WhatsApp from then on */
  @createsResource(SiteWhatsAppBroadcastResource)
  @post
  @autoRoute
  @requiresPermissions(#[])
  create(
    ...ResourceCollectionParameters<SiteWhatsAppBroadcastResource>,
    @body body: SiteCreateWhatsAppBroadcastInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteWhatsAppBroadcastResource;
      }
    | SiteErrorResponse;

  /** Read a WhatsApp broadcast, its progress included while it is sending */
  @readsResource(SiteWhatsAppBroadcastResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteWhatsAppBroadcastResource>):
    | SiteWhatsAppBroadcastResource
    | SiteErrorResponse;

  /** Save a draft WhatsApp broadcast whole (ADR 0203). An archived broadcast is a 409, and so is one past draft. */
  @updatesResource(SiteWhatsAppBroadcastResource)
  @put
  @autoRoute
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteWhatsAppBroadcastResource>,
    @body body: SiteUpdateWhatsAppBroadcastInput,
  ): SiteWhatsAppBroadcastResource | SiteErrorResponse;

  /**
   * Pick another template for a sending broadcast held `template_unavailable` (ADR 0079): the content
   * is checked as Schedule checks it, the hold lifts and the remaining recipients are sent the new
   * template. A stale revision or a broadcast not held for its template is a 409. Available in the
   * frontend.
   */
  @action("replace-template")
  @autoRoute
  @requiresPermissions(#[])
  replaceTemplate(
    ...ResourceParameters<SiteWhatsAppBroadcastResource>,
    @body body: SiteReplaceWhatsAppTemplateInput,
  ): SiteWhatsAppBroadcastResource | SiteErrorResponse;
}
