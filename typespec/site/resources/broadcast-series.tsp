using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

// A Broadcast series (ADR 0135): its lifecycle and its occurrences, which every Channel shares, are on
// `/broadcast-series`; its definition is read and saved at its Channel's own address (ADR 0210).

/** The Segment version an active or once published series sends to, and the newest there is */
model SiteBroadcastSeriesLiveSegment {
  /** The segment's id */
  segmentId: EntityId;

  /** The version the live version pinned at Publish, which every issue goes to */
  segmentVersion: VersionNumber;

  /** The segment's latest version: above `segmentVersion`, the segment was changed since, and publishing again takes it */
  latestVersion: VersionNumber;
}

/** What a series of any Channel shows beside its definition */
model SiteBroadcastSeriesState {
  /** Unique identifier */
  @key("broadcastSeriesId")
  id: EntityId;

  /** Internal name */
  name: Name;

  /** The Channel its issues are sent on, fixed when it was created: its editor is this Channel's */
  channel: BroadcastChannel;

  /** The published version's number, or null before the first publication */
  liveVersion: int32 | null;

  /** The unpublished version's number, or null when there are no draft changes */
  draftVersion: int32 | null;

  /** When the live version sends, or the draft of a series never published */
  schedule: BroadcastSeriesSchedule;

  /** The feed the live version reads, or the draft of a series never published; null while it names none */
  feedUrl: BroadcastSeriesFeedUrl | null;

  /** The publication action available for this saved version */
  publicationDecision: SitePublicationDecision;

  /** The segment the live version sends to; null before the first publication */
  liveSegment: SiteBroadcastSeriesLiveSegment | null;

  ...BroadcastSeriesLifecycle;
}

/** A Broadcast series of any Channel, as the list, its page and every action answer it */
@resource("broadcast-series")
@segment("broadcast-series")
@parentResource(SiteWorkspaceResource)
model SiteBroadcastSeriesResource {
  ...SiteBroadcastSeriesState;
}

/** Request body for creating a series: inactive, with a draft that sends weekly and names no feed yet. A Channel the Workspace has no integration of is refused with 400. */
model SiteCreateBroadcastSeriesInput {
  /** Internal name */
  name: Name;

  /** The Channel its issues are sent on, fixed from then on */
  channel: BroadcastChannel;
}

/** Filter of the list of series */
model SiteBroadcastSeriesListFilter {
  /** Only the series on these Channels; every Channel when absent */
  @query(#{ explode: true }) channel?: BroadcastChannel[];
}

/** What publishing a series would approve (ADR 0132) */
model SiteBroadcastSeriesReview {
  /** The revision the review was computed on: Publish names the revision it approves */
  revision: Revision;

  /** Every author of a change to the draft since it was last published, earliest first */
  authors: Author[];

  /** Every host the links and images of the message reach. The links of the feed's items are not in it: nobody knows them before the issue. */
  hosts: ReviewHost[];

  /** The version of the segment the recipients are counted from: the one publishing a draft pins, or the one the live version keeps when a stopped series is published again */
  segmentVersion: VersionNumber;

  /** The recipients an issue would take now */
  recipients: int32;

  /** The publication action available for the revision reviewed */
  publicationDecision: SitePublicationDecision;
}

/** One occurrence of a series: the issue it made, with its figures, or why it was skipped */
model SiteBroadcastSeriesOccurrence {
  ...BroadcastSeriesOccurrenceOf<SiteBroadcastSummary>;
}

@tag("Site Broadcast series")
interface SiteBroadcastSeries {
  /** List the kept or archived series of every Channel */
  @listsResource(SiteBroadcastSeriesResource)
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  list(
    ...ResourceCollectionParameters<SiteBroadcastSeriesResource>,
    ...PageQuery,
    ...ArchivedFilter,
    ...SiteListSearch,
    ...SiteBroadcastSeriesListFilter,
  ): Page<SiteBroadcastSeriesResource> | SiteErrorResponse;

  /** Create a series on a Channel */
  @createsResource(SiteBroadcastSeriesResource)
  @post
  @autoRoute
  @requiresPermissions(#[])
  create(
    ...ResourceCollectionParameters<SiteBroadcastSeriesResource>,
    @body body: SiteCreateBroadcastSeriesInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteBroadcastSeriesResource;
      }
    | SiteErrorResponse;

  /** Read a series of any Channel; its Channel's own read answers its definition */
  @readsResource(SiteBroadcastSeriesResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteBroadcastSeriesResource>):
    | SiteBroadcastSeriesResource
    | SiteErrorResponse;

  /** Make the approved draft live, or resume the live version when there is no draft: an issue is made at each occurrence from now on. The first publish that names a feed marks what the feed holds as seen, and refuses a feed that cannot be read with 400. */
  @action("publish")
  @autoRoute
  @requiresPermissions(#[])
  publish(
    ...ResourceParameters<SiteBroadcastSeriesResource>,
    @body body: RevisionInput,
  ): SiteBroadcastSeriesResource | SiteErrorResponse;

  /** What publishing the series would approve (ADR 0132). It is refused as Publish would refuse the draft, with the same problem and field, but for a feed that cannot be read, which only Publish reads. */
  @action("review")
  @get
  @autoRoute
  @requiresPermissions(#[])
  review(...ResourceParameters<SiteBroadcastSeriesResource>):
    | SiteBroadcastSeriesReview
    | SiteErrorResponse;

  /** Drop the draft and its approvals: the live version is again the latest. 409 when there is no draft or nothing is live. */
  @action("revert")
  @autoRoute
  @requiresPermissions(#[])
  revert(...ResourceParameters<SiteBroadcastSeriesResource>):
    | SiteBroadcastSeriesResource
    | SiteErrorResponse;

  /** Stop making issues. An issue already sending goes on, and is cancelled as any broadcast. */
  @action("deactivate")
  @autoRoute
  @requiresPermissions(#[])
  deactivate(...ResourceParameters<SiteBroadcastSeriesResource>):
    | SiteBroadcastSeriesResource
    | SiteErrorResponse;

  /** Archive a series: it is deactivated, leaves the list and keeps its issues. A 409 while an issue of it is sending. */
  @action("archive")
  @autoRoute
  @requiresPermissions(#[])
  archive(...ResourceParameters<SiteBroadcastSeriesResource>):
    | SiteBroadcastSeriesResource
    | SiteErrorResponse;

  /** Bring an archived series back to the list, inactive */
  @action("unarchive")
  @autoRoute
  @requiresPermissions(#[])
  unarchive(...ResourceParameters<SiteBroadcastSeriesResource>):
    | SiteBroadcastSeriesResource
    | SiteErrorResponse;

  /** The occurrences of a series, newest first */
  @action("occurrences")
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  listOccurrences(
    ...ResourceParameters<SiteBroadcastSeriesResource>,
    ...PageQuery,
  ): Page<SiteBroadcastSeriesOccurrence> | SiteErrorResponse;
}

/** What an email series' editor writes: everything but its name, read as it is stored */
model SiteEmailBroadcastSeriesDefinitionOf<Schedule, Content> {
  ...BroadcastSeriesSettings<Schedule>;

  /** The address its issues are sent from; empty for the integration's default. A new value must be on a verified Sending domain of the workspace, or the write is a 400; an unchanged one is not checked again until Publish. */
  @maxLength(320)
  fromEmail: string;

  /** What each issue says: a broadcast's content, its feed tags (`feed.list`, `feed.count`, `feed.items`) filled by each issue */
  content: Content;
}

model SiteEmailBroadcastSeriesContent {
  ...OmitProperties<SiteEmailBroadcastVariant, "id">;
}

@takesTheRead(SiteEmailBroadcastSeriesContent)
model SiteEmailBroadcastSeriesContentInput {
  ...OmitProperties<SiteEmailBroadcastVariantInput, "id" | "doc">;

  /** The message's document of Email blocks (ADR 0218), written whole; null while nothing is written. The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored. */
  doc: EmailBlock[] | null;
}

model SiteEmailBroadcastSeriesDefinition is SiteEmailBroadcastSeriesDefinitionOf<
  BroadcastSeriesSchedule,
  SiteEmailBroadcastSeriesContent
>;

model SiteEmailBroadcastSeriesDefinitionInput is SiteEmailBroadcastSeriesDefinitionOf<
  BroadcastSeriesScheduleInput,
  SiteEmailBroadcastSeriesContentInput
>;

/** An email series as its editor reads it: its draft's definition, or the live one when it has no draft */
@resource("email-broadcast-series")
@segment("email-broadcast-series")
@parentResource(SiteWorkspaceResource)
model SiteEmailBroadcastSeriesResource {
  ...SiteBroadcastSeriesState;
  definition: SiteEmailBroadcastSeriesDefinition;
}

/** Request body for saving an email series: its name, and its definition written to the draft */
@takesTheRead(SiteEmailBroadcastSeriesResource)
model SiteUpdateEmailBroadcastSeriesInput {
  /** Internal name */
  name: Name;

  definition: SiteEmailBroadcastSeriesDefinitionInput;
}

/** An email series' read and save (ADR 0210). A series of another Channel is not found through them (404). */
@tag("Site Broadcast series")
interface SiteEmailBroadcastSeries {
  /** Read an email series with the definition its editor holds */
  @readsResource(SiteEmailBroadcastSeriesResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteEmailBroadcastSeriesResource>):
    | SiteEmailBroadcastSeriesResource
    | SiteErrorResponse;

  /** Save an email series whole (ADR 0203). What is live is unchanged until Publish. An archived series is a 409. */
  @updatesResource(SiteEmailBroadcastSeriesResource)
  @put
  @autoRoute
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteEmailBroadcastSeriesResource>,
    @body body: SiteUpdateEmailBroadcastSeriesInput,
  ): SiteEmailBroadcastSeriesResource | SiteErrorResponse;
}

/** What an SMS series' editor writes: everything but its name, read as it is stored */
model SiteSmsBroadcastSeriesDefinitionOf<Schedule, Content> {
  ...BroadcastSeriesSettings<Schedule>;

  /** What each issue says: a broadcast's content, its feed tags (`feed.list`, `feed.count`, `feed.items`) filled by each issue */
  content: Content;
}

model SiteSmsBroadcastSeriesContent {
  ...OmitProperties<SiteSmsBroadcastVariant, "id">;
}

@takesTheRead(SiteSmsBroadcastSeriesContent)
model SiteSmsBroadcastSeriesContentInput {
  ...OmitProperties<SiteSmsBroadcastVariantInput, "id">;
}

model SiteSmsBroadcastSeriesDefinition is SiteSmsBroadcastSeriesDefinitionOf<
  BroadcastSeriesSchedule,
  SiteSmsBroadcastSeriesContent
>;

model SiteSmsBroadcastSeriesDefinitionInput is SiteSmsBroadcastSeriesDefinitionOf<
  BroadcastSeriesScheduleInput,
  SiteSmsBroadcastSeriesContentInput
>;

/** An SMS series as its editor reads it: its draft's definition, or the live one when it has no draft */
@resource("sms-broadcast-series")
@segment("sms-broadcast-series")
@parentResource(SiteWorkspaceResource)
model SiteSmsBroadcastSeriesResource {
  ...SiteBroadcastSeriesState;
  definition: SiteSmsBroadcastSeriesDefinition;
}

/** Request body for saving an SMS series: its name, and its definition written to the draft */
@takesTheRead(SiteSmsBroadcastSeriesResource)
model SiteUpdateSmsBroadcastSeriesInput {
  /** Internal name */
  name: Name;

  definition: SiteSmsBroadcastSeriesDefinitionInput;
}

/** An SMS series' read and save (ADR 0210). A series of another Channel is not found through them (404). */
@tag("Site Broadcast series")
interface SiteSmsBroadcastSeries {
  /** Read an SMS series with the definition its editor holds */
  @readsResource(SiteSmsBroadcastSeriesResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteSmsBroadcastSeriesResource>):
    | SiteSmsBroadcastSeriesResource
    | SiteErrorResponse;

  /** Save an SMS series whole (ADR 0203). What is live is unchanged until Publish. An archived series is a 409. */
  @updatesResource(SiteSmsBroadcastSeriesResource)
  @put
  @autoRoute
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteSmsBroadcastSeriesResource>,
    @body body: SiteUpdateSmsBroadcastSeriesInput,
  ): SiteSmsBroadcastSeriesResource | SiteErrorResponse;
}

/** What a Telegram series' editor writes: everything but its name, read as it is stored */
model SiteTelegramBroadcastSeriesDefinitionOf<Schedule, Content> {
  ...BroadcastSeriesSettings<Schedule>;

  /** What each issue says: a broadcast's content, its feed tags (`feed.list`, `feed.count`, `feed.items`) filled by each issue */
  content: Content;
}

model SiteTelegramBroadcastSeriesContent {
  ...OmitProperties<SiteTelegramBroadcastVariant, "id">;
}

@takesTheRead(SiteTelegramBroadcastSeriesContent)
model SiteTelegramBroadcastSeriesContentInput {
  ...OmitProperties<SiteTelegramBroadcastVariantInput, "id">;
}

model SiteTelegramBroadcastSeriesDefinition is SiteTelegramBroadcastSeriesDefinitionOf<
  BroadcastSeriesSchedule,
  SiteTelegramBroadcastSeriesContent
>;

model SiteTelegramBroadcastSeriesDefinitionInput is SiteTelegramBroadcastSeriesDefinitionOf<
  BroadcastSeriesScheduleInput,
  SiteTelegramBroadcastSeriesContentInput
>;

/** A Telegram series as its editor reads it: its draft's definition, or the live one when it has no draft */
@resource("telegram-broadcast-series")
@segment("telegram-broadcast-series")
@parentResource(SiteWorkspaceResource)
model SiteTelegramBroadcastSeriesResource {
  ...SiteBroadcastSeriesState;
  definition: SiteTelegramBroadcastSeriesDefinition;
}

/** Request body for saving a Telegram series: its name, and its definition written to the draft */
@takesTheRead(SiteTelegramBroadcastSeriesResource)
model SiteUpdateTelegramBroadcastSeriesInput {
  /** Internal name */
  name: Name;

  definition: SiteTelegramBroadcastSeriesDefinitionInput;
}

/** A Telegram series' read and save (ADR 0210). A series of another Channel is not found through them (404). */
@tag("Site Broadcast series")
interface SiteTelegramBroadcastSeries {
  /** Read a Telegram series with the definition its editor holds */
  @readsResource(SiteTelegramBroadcastSeriesResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteTelegramBroadcastSeriesResource>):
    | SiteTelegramBroadcastSeriesResource
    | SiteErrorResponse;

  /** Save a Telegram series whole (ADR 0203). What is live is unchanged until Publish. An archived series is a 409. */
  @updatesResource(SiteTelegramBroadcastSeriesResource)
  @put
  @autoRoute
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteTelegramBroadcastSeriesResource>,
    @body body: SiteUpdateTelegramBroadcastSeriesInput,
  ): SiteTelegramBroadcastSeriesResource | SiteErrorResponse;
}

/** What a WhatsApp series' editor writes: everything but its name, read as it is stored */
model SiteWhatsAppBroadcastSeriesDefinitionOf<Schedule, Content> {
  ...BroadcastSeriesSettings<Schedule>;

  /** What each issue says: a broadcast's content, its feed tags (`feed.list`, `feed.count`, `feed.items`) filled by each issue */
  content: Content;
}

model SiteWhatsAppBroadcastSeriesContent {
  ...OmitProperties<SiteWhatsAppBroadcastVariant, "id">;
}

@takesTheRead(SiteWhatsAppBroadcastSeriesContent)
model SiteWhatsAppBroadcastSeriesContentInput {
  ...OmitProperties<SiteWhatsAppBroadcastVariantInput, "id">;
}

model SiteWhatsAppBroadcastSeriesDefinition is SiteWhatsAppBroadcastSeriesDefinitionOf<
  BroadcastSeriesSchedule,
  SiteWhatsAppBroadcastSeriesContent
>;

model SiteWhatsAppBroadcastSeriesDefinitionInput is SiteWhatsAppBroadcastSeriesDefinitionOf<
  BroadcastSeriesScheduleInput,
  SiteWhatsAppBroadcastSeriesContentInput
>;

/** A WhatsApp series as its editor reads it: its draft's definition, or the live one when it has no draft */
@resource("whatsapp-broadcast-series")
@segment("whatsapp-broadcast-series")
@parentResource(SiteWorkspaceResource)
model SiteWhatsAppBroadcastSeriesResource {
  ...SiteBroadcastSeriesState;
  definition: SiteWhatsAppBroadcastSeriesDefinition;
}

/** Request body for saving a WhatsApp series: its name, and its definition written to the draft */
@takesTheRead(SiteWhatsAppBroadcastSeriesResource)
model SiteUpdateWhatsAppBroadcastSeriesInput {
  /** Internal name */
  name: Name;

  definition: SiteWhatsAppBroadcastSeriesDefinitionInput;
}

/** A WhatsApp series' read and save (ADR 0210). A series of another Channel is not found through them (404). */
@tag("Site Broadcast series")
interface SiteWhatsAppBroadcastSeries {
  /** Read a WhatsApp series with the definition its editor holds */
  @readsResource(SiteWhatsAppBroadcastSeriesResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteWhatsAppBroadcastSeriesResource>):
    | SiteWhatsAppBroadcastSeriesResource
    | SiteErrorResponse;

  /** Save a WhatsApp series whole (ADR 0203). What is live is unchanged until Publish. An archived series is a 409. */
  @updatesResource(SiteWhatsAppBroadcastSeriesResource)
  @put
  @autoRoute
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteWhatsAppBroadcastSeriesResource>,
    @body body: SiteUpdateWhatsAppBroadcastSeriesInput,
  ): SiteWhatsAppBroadcastSeriesResource | SiteErrorResponse;
}
