using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

// A Telegram Broadcast's own contract (ADR 0210): its resource, create, update and figures.
// Telegram has no Test send: the author would need a Binding of their own (ADR 0080). What every
// Channel shares (Send, Schedule, Cancel, the review, archiving) stays on `/broadcasts/{broadcastId}`.

/**
 * The delivery figures of a Telegram broadcast: those every Channel reports, and what it earned.
 * Telegram gives only the acceptance of a message, and cannot tell an open or a delivery.
 */
model SiteTelegramBroadcastFigures {
  ...SiteBroadcastFigures;
}

/** A Telegram broadcast as its editor and its report read it (ADR 0210) */
@resource("telegram-broadcasts")
@segment("telegram-broadcasts")
@parentResource(SiteWorkspaceResource)
model SiteTelegramBroadcastResource {
  ...SiteBroadcastStateOf<SiteTelegramBroadcastFigures>;
  ...SiteBroadcastFieldsOf<SiteTelegramBroadcastVariant>;
}

/** Request body for creating a Telegram broadcast: an omitted field takes its default. A Workspace with no Telegram integration is refused with 400. */
model SiteCreateTelegramBroadcastInput {
  ...SiteCreateBroadcastFields;

  /** What the broadcast says, one Variant, or up to 8 for a Split test (ADR 0152); omitted is an empty text with no image, no buttons, the link preview on and no unsubscribe button */
  @minItems(1)
  @maxItems(8)
  variants?: TelegramBroadcastVariantInput[];
}

/** Request body for updating a draft Telegram broadcast: every field its editor writes, as the editor holds them (ADR 0203) */
@takesTheRead(SiteTelegramBroadcastResource)
model SiteUpdateTelegramBroadcastInput {
  ...SiteBroadcastFieldsOf<SiteTelegramBroadcastVariantInput>;
}

/**
 * A Telegram broadcast's create, read and save (ADR 0210). A broadcast of another Channel is not
 * found through them (404), as one that does not exist.
 */
@tag("Site Broadcasts")
interface SiteTelegramBroadcasts {
  /** Create a draft Telegram broadcast, which sends on Telegram from then on */
  @createsResource(SiteTelegramBroadcastResource)
  @post
  @autoRoute
  @requiresPermissions(#[])
  create(
    ...ResourceCollectionParameters<SiteTelegramBroadcastResource>,
    @body body: SiteCreateTelegramBroadcastInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteTelegramBroadcastResource;
      }
    | SiteErrorResponse;

  /** Read a Telegram broadcast, its progress included while it is sending */
  @readsResource(SiteTelegramBroadcastResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteTelegramBroadcastResource>):
    | SiteTelegramBroadcastResource
    | SiteErrorResponse;

  /** Save a draft Telegram broadcast whole (ADR 0203). An archived broadcast is a 409, and so is one past draft. */
  @updatesResource(SiteTelegramBroadcastResource)
  @put
  @autoRoute
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteTelegramBroadcastResource>,
    @body body: SiteUpdateTelegramBroadcastInput,
  ): SiteTelegramBroadcastResource | SiteErrorResponse;
}
