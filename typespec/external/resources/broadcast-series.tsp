using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

// A Broadcast series (ADR 0135) has one address, its Channel's (ADR 0210, ADR 0344): its definition and
// every action are under `/<channel>-broadcast-series/{broadcastSeriesId}`, and `/broadcast-series` lists
// those of every Channel.

/** What a version of a series holds on every Channel, as the API reads it */
model BroadcastSeriesVersionFields {
  ...BroadcastSeriesSettings<BroadcastSeriesSchedule>;

  /** The version of its segment the series pinned when this version was published (ADR 0316), which every issue goes to. Null in a draft, which pins when it is published. */
  segmentVersion: VersionNumber | null;
}

/** What a write of a series' draft takes on every Channel. The definition is written whole: an omitted field is as null. */
model BroadcastSeriesDefinitionFields {
  /** When it sends, in the Workspace time zone */
  schedule: BroadcastSeriesScheduleInput;

  /** The feed its issues are made of: RSS, Atom or JSON Feed, at https. Whoever controls it controls the text and the links of the next issue. Publish refuses a draft without one. */
  feedUrl?: BroadcastSeriesFeedUrl | null;

  /** The most items one issue carries: the newest of the items the series has not seen */
  maxItems: BroadcastSeriesMaxItems;

  /** The segment its issues go to; Publish refuses a draft without one. A change to an archived segment is refused with 400; the stored one written again is kept. */
  segmentId?: EntityId | null;

  /** The topic its issues belong to (ADR 0276); null for none. A change to an unknown or archived topic is refused with 400. */
  topicId?: EntityId | null;

  /** The Integration its issues go through, of the series' Channel; null is the Channel's default */
  integrationId?: EntityId | null;
}

/** A Broadcast series of any Channel, as the list and every action answer it: its Channel and where it is in its life, without its definition, which `GET /<channel>-broadcast-series/{broadcastSeriesId}` answers */
@resource("broadcast-series")
@segment("broadcast-series")
@example(EXAMPLE_BROADCAST_SERIES_SUMMARY)
model BroadcastSeriesSummary {
  /** Unique identifier */
  @key("broadcastSeriesId")
  id: EntityId;

  /** Internal name */
  name: string;

  /** The Channel its issues are sent on, fixed when it was created */
  channel: BroadcastChannel;

  /** Whether it has a published version */
  hasLive: boolean;

  /** Whether it has unpublished changes */
  hasDraft: boolean;

  ...BroadcastSeriesLifecycle;
}

/** A series as its Channel's address reads it */
model BroadcastSeriesOf<Version> {
  /** Unique identifier */
  @key("broadcastSeriesId")
  id: EntityId;

  /** Internal name */
  name: string;

  /** What its issues are made from now; null until it is first published */
  live: Version | null;

  /** Unpublished changes, the one version above live; null when there are none */
  draft: Version | null;

  ...BroadcastSeriesLifecycle;
}

/** What publishing a series would approve (ADR 0132) */
@example(#{
  revision: 3,
  authors: #[],
  hosts: #[#{ host: "shop.example.com", new: false, uses: #[HostUse.link] }],
  segmentVersion: 1,
  recipients: 4200,
})
model BroadcastSeriesReview {
  /** The revision the review was computed on: Publish names it in `If-Match` */
  revision: Revision;

  /** Every author of a change to the draft since it was last published, earliest first; none when it has no draft */
  authors: Author[];

  /** Every host the links and images of the message reach. The links of the feed's items are not in it: nobody knows them before the issue. */
  hosts: ReviewHost[];

  /** The version of the segment the recipients are counted from: the one publishing a draft pins, or the one the live version keeps when a stopped series is published again */
  segmentVersion: VersionNumber;

  /** The recipients an issue would take now */
  recipients: int32;
}

/** One occurrence of a series: the issue it made, or why it was skipped */
@example(EXAMPLE_BROADCAST_SERIES_OCCURRENCE)
model BroadcastSeriesOccurrence {
  ...BroadcastSeriesOccurrenceOf<BroadcastSummary>;
}

/** A page of a series' occurrences, newest first, with the exact totals (ADR 0342) */
@example(#{
  items: #[EXAMPLE_BROADCAST_SERIES_OCCURRENCE],
  totalItems: 1,
  totalPages: 1,
})
model BroadcastSeriesOccurrencePage is NumberedPage<BroadcastSeriesOccurrence>;

/** A page of the Workspace's series of every Channel, with the exact totals (ADR 0342) */
@example(#{
  items: #[EXAMPLE_BROADCAST_SERIES_SUMMARY],
  totalItems: 1,
  totalPages: 1,
})
model BroadcastSeriesPage is NumberedPage<BroadcastSeriesSummary>;

/** Filter of the list of series */
model BroadcastSeriesListFilter {
  ...ArchivedFilter;

  /** Only the series on this Channel; every Channel when absent */
  @query channel?: BroadcastChannel;
}

@tag("Broadcast series")
interface BroadcastSeries {
  /** List the series of every Channel, each as its summary. A series is created, read and published at `/<channel>-broadcast-series` (ADR 0330). */
  @summary("List Broadcast series")
  @list
  @listsResource(BroadcastSeriesSummary)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  list(
    ...ResourceCollectionParameters<BroadcastSeriesSummary>,
    ...NumberedQuery,
    ...BroadcastSeriesListFilter,
  ): RateLimited<BroadcastSeriesPage> | ApiProblem;
}

/** The operations of a series every Channel shares, at that Channel's own address (ADR 0344). A series of another Channel is a 404 here, as one that does not exist. `One` names the series in the titles of its operations. */
interface ChannelBroadcastSeriesLifecycle<
  R extends {},
  One extends valueof string
> {
  /** Publish a series, conditional on `If-Match` (`428` without it, `412` when the series has moved): its draft becomes live, or with no draft its live version is resumed, and it makes an issue at each occurrence from now on. The first publish that names a feed marks what the feed holds as seen, so the first issue carries only what appears after it, and a feed that cannot be read is refused with 400. 409 with neither draft nor live version. Send-class: needs the broadcasts:send scope, and mcp:send over MCP. */
  @summary("Publish ${One}")
  @action("publish")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsSend])
  @effect(Effect.send)
  publish(...IdempotencyKeyHeader, ...ResourceParameters<R>, ...IfMatch):
    | ETagged<BroadcastSeriesSummary>
    | ApiProblem;

  /** Drop the draft, conditional on `If-Match`. 409 with no draft or no live version. */
  @summary("Revert ${One} to its live version")
  @action("revert")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  revert(...IdempotencyKeyHeader, ...ResourceParameters<R>, ...IfMatch):
    | ETagged<BroadcastSeriesSummary>
    | ApiProblem;

  /** Make no issue until the series is published again. One already sending goes on. */
  @summary("Deactivate ${One}")
  @action("deactivate")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  deactivate(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSeriesSummary>
    | ApiProblem;

  /** Deactivate a series and take it off the list; its issues stay. 409 while one is sending. */
  @summary("Archive ${One}")
  @action("archive")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  archive(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSeriesSummary>
    | ApiProblem;

  /** Bring an archived series back to the list, inactive */
  @summary("Restore ${One}")
  @action("unarchive")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  unarchive(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSeriesSummary>
    | ApiProblem;

  /** Read what publishing would approve (ADR 0132), or the refusal Publish would answer, but for a feed that cannot be read */
  @summary("Review ${One} before it is published")
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(...ResourceParameters<R>):
    | RateLimited<BroadcastSeriesReview>
    | ApiProblem;

  /** List the occurrences, newest first: the issue each made, with its figures, or why it was skipped */
  @summary("List the occurrences of ${One}")
  @action("occurrences")
  @list
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  listOccurrences(...ResourceParameters<R>, ...NumberedQuery):
    | RateLimited<BroadcastSeriesOccurrencePage>
    | ApiProblem;
}

/** What a series' issue says on this Channel: a broadcast's content, its feed tags (`feed.list`, `feed.count`, `feed.items`) filled by each issue */
model EmailBroadcastSeriesContent {
  ...OmitProperties<EmailBroadcastVariant, "id">;
}

/** A version of an email series */
model EmailBroadcastSeriesVersion {
  ...BroadcastSeriesVersionFields;

  /** The address its issues are sent from; null is the integration's default */
  fromEmail: EmailAddress | null;

  /** What each issue says */
  content: EmailBroadcastSeriesContent;
}

/** An email series: a broadcast of a feed's new items at each occurrence of its schedule */
@example(EXAMPLE_EMAIL_BROADCAST_SERIES)
@resource("email-broadcast-series")
@segment("email-broadcast-series")
model EmailBroadcastSeriesResource {
  /** The Channel its issues are sent on, fixed when it was created */
  channel: "email";

  ...BroadcastSeriesOf<EmailBroadcastSeriesVersion>;
}

/** The draft of an email series, written whole */
model EmailBroadcastSeriesDefinitionInput {
  ...BroadcastSeriesDefinitionFields;

  /** The address its issues are sent from: a new value must be on a verified Sending domain of the workspace, or the write is a 400. Null or omitted is the integration's default. */
  fromEmail?: EmailAddress | null;

  /** What each issue says. The feed's items are `{{ feed.list }}`, the whole list as the Channel shows it, or `feed.items` one by one. */
  content: EmailBroadcastVariantInput;
}

/** Request body for creating an email series */
@example(#{
  name: "Blog digest",
  definition: #{
    schedule: #{
      recurrence: BroadcastSeriesRecurrence.weekly,
      localTime: "09:00",
      weekdays: #[Weekday.monday],
      dayOfMonth: null,
    },
    feedUrl: "https://blog.example.com/feed.xml",
    maxItems: 5,
    segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
    content: #{
      channel: "email",
      subject: "This week: {{ feed.items.first.title }}",
      doc: EXAMPLE_EMAIL_DOC,
    },
  },
})
model CreateEmailBroadcastSeriesInput {
  /** Internal name */
  name: Name;

  /** The first draft */
  definition: EmailBroadcastSeriesDefinitionInput;
}

/** Request body for updating an email series: an omitted field keeps its value */
@example(#{ name: "Blog digest" })
model UpdateEmailBroadcastSeriesInput {
  /** Internal name */
  name?: Name;

  /** The draft, written whole; what is live is unchanged until Publish */
  definition?: EmailBroadcastSeriesDefinitionInput;
}

/** An email series' create, read and update, with the operations every Channel shares under the same address (ADR 0210, ADR 0344) */
@tag("Broadcast series")
interface EmailBroadcastSeries
  extends ChannelBroadcastSeriesLifecycle<
      EmailBroadcastSeriesResource,
      "an email Broadcast series"
    > {
  /** Create an email series, inactive, with its first draft */
  @summary("Create an email Broadcast series")
  @createsResource(EmailBroadcastSeriesResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<EmailBroadcastSeriesResource>,
    @body body: CreateEmailBroadcastSeriesInput,
  ): CreatedETagged<EmailBroadcastSeriesResource> | ApiProblem;

  /** Read an email series with its live and draft versions. The answer's `ETag` is its Revision */
  @summary("Read an email Broadcast series")
  @readsResource(EmailBroadcastSeriesResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<EmailBroadcastSeriesResource>):
    | ETagged<EmailBroadcastSeriesResource>
    | ApiProblem;

  /** Update the name or write the draft, by JSON Merge Patch (RFC 7396) and conditional on `If-Match`. 409 when archived. */
  @summary("Update an email Broadcast series")
  @updatesResource(EmailBroadcastSeriesResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<EmailBroadcastSeriesResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateEmailBroadcastSeriesInput>,
  ): ETagged<EmailBroadcastSeriesResource> | ApiProblem;
}

/** What a series' issue says on this Channel: a broadcast's content, its feed tags (`feed.list`, `feed.count`, `feed.items`) filled by each issue */
model SmsBroadcastSeriesContent {
  ...OmitProperties<SmsBroadcastVariant, "id">;
}

/** A version of an SMS series */
model SmsBroadcastSeriesVersion {
  ...BroadcastSeriesVersionFields;

  /** What each issue says */
  content: SmsBroadcastSeriesContent;
}

/** An SMS series: a broadcast of a feed's new items at each occurrence of its schedule */
@example(EXAMPLE_SMS_BROADCAST_SERIES)
@resource("sms-broadcast-series")
@segment("sms-broadcast-series")
model SmsBroadcastSeriesResource {
  /** The Channel its issues are sent on, fixed when it was created */
  channel: "sms";

  ...BroadcastSeriesOf<SmsBroadcastSeriesVersion>;
}

/** The draft of an SMS series, written whole */
model SmsBroadcastSeriesDefinitionInput {
  ...BroadcastSeriesDefinitionFields;

  /** What each issue says. The feed's items are `{{ feed.list }}`, the whole list as the Channel shows it, or `feed.items` one by one. */
  content: SmsBroadcastVariantInput;
}

/** Request body for creating an SMS series */
@example(#{
  name: "Blog digest",
  definition: #{
    schedule: #{
      recurrence: BroadcastSeriesRecurrence.weekly,
      localTime: "09:00",
      weekdays: #[Weekday.monday],
      dayOfMonth: null,
    },
    feedUrl: "https://blog.example.com/feed.xml",
    maxItems: 5,
    segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
    content: #{ channel: "sms", text: "New this week: {{ feed.list }}" },
  },
})
model CreateSmsBroadcastSeriesInput {
  /** Internal name */
  name: Name;

  /** The first draft */
  definition: SmsBroadcastSeriesDefinitionInput;
}

/** Request body for updating an SMS series: an omitted field keeps its value */
@example(#{ name: "Blog digest" })
model UpdateSmsBroadcastSeriesInput {
  /** Internal name */
  name?: Name;

  /** The draft, written whole; what is live is unchanged until Publish */
  definition?: SmsBroadcastSeriesDefinitionInput;
}

/** An SMS series' create, read and update, with the operations every Channel shares under the same address (ADR 0210, ADR 0344) */
@tag("Broadcast series")
interface SmsBroadcastSeries
  extends ChannelBroadcastSeriesLifecycle<
      SmsBroadcastSeriesResource,
      "an SMS Broadcast series"
    > {
  /** Create an SMS series, inactive, with its first draft */
  @summary("Create an SMS Broadcast series")
  @createsResource(SmsBroadcastSeriesResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<SmsBroadcastSeriesResource>,
    @body body: CreateSmsBroadcastSeriesInput,
  ): CreatedETagged<SmsBroadcastSeriesResource> | ApiProblem;

  /** Read an SMS series with its live and draft versions. The answer's `ETag` is its Revision */
  @summary("Read an SMS Broadcast series")
  @readsResource(SmsBroadcastSeriesResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<SmsBroadcastSeriesResource>):
    | ETagged<SmsBroadcastSeriesResource>
    | ApiProblem;

  /** Update the name or write the draft, by JSON Merge Patch (RFC 7396) and conditional on `If-Match`. 409 when archived. */
  @summary("Update an SMS Broadcast series")
  @updatesResource(SmsBroadcastSeriesResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<SmsBroadcastSeriesResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateSmsBroadcastSeriesInput>,
  ): ETagged<SmsBroadcastSeriesResource> | ApiProblem;
}

/** What a series' issue says on this Channel: a broadcast's content, its feed tags (`feed.list`, `feed.count`, `feed.items`) filled by each issue */
model TelegramBroadcastSeriesContent {
  ...OmitProperties<TelegramBroadcastVariant, "id">;
}

/** A version of a Telegram series */
model TelegramBroadcastSeriesVersion {
  ...BroadcastSeriesVersionFields;

  /** What each issue says */
  content: TelegramBroadcastSeriesContent;
}

/** A Telegram series: a broadcast of a feed's new items at each occurrence of its schedule */
@example(EXAMPLE_TELEGRAM_BROADCAST_SERIES)
@resource("telegram-broadcast-series")
@segment("telegram-broadcast-series")
model TelegramBroadcastSeriesResource {
  /** The Channel its issues are sent on, fixed when it was created */
  channel: "telegram";

  ...BroadcastSeriesOf<TelegramBroadcastSeriesVersion>;
}

/** The draft of a Telegram series, written whole */
model TelegramBroadcastSeriesDefinitionInput {
  ...BroadcastSeriesDefinitionFields;

  /** What each issue says. The feed's items are `{{ feed.list }}`, the whole list as the Channel shows it, or `feed.items` one by one. */
  content: TelegramBroadcastVariantInput;
}

/** Request body for creating a Telegram series */
@example(#{
  name: "Blog digest",
  definition: #{
    schedule: #{
      recurrence: BroadcastSeriesRecurrence.weekly,
      localTime: "09:00",
      weekdays: #[Weekday.monday],
      dayOfMonth: null,
    },
    feedUrl: "https://blog.example.com/feed.xml",
    maxItems: 5,
    segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
    content: #{ channel: "telegram", text: "{{ feed.list }}" },
  },
})
model CreateTelegramBroadcastSeriesInput {
  /** Internal name */
  name: Name;

  /** The first draft */
  definition: TelegramBroadcastSeriesDefinitionInput;
}

/** Request body for updating a Telegram series: an omitted field keeps its value */
@example(#{ name: "Blog digest" })
model UpdateTelegramBroadcastSeriesInput {
  /** Internal name */
  name?: Name;

  /** The draft, written whole; what is live is unchanged until Publish */
  definition?: TelegramBroadcastSeriesDefinitionInput;
}

/** A Telegram series' create, read and update, with the operations every Channel shares under the same address (ADR 0210, ADR 0344) */
@tag("Broadcast series")
interface TelegramBroadcastSeries
  extends ChannelBroadcastSeriesLifecycle<
      TelegramBroadcastSeriesResource,
      "a Telegram Broadcast series"
    > {
  /** Create a Telegram series, inactive, with its first draft */
  @summary("Create a Telegram Broadcast series")
  @createsResource(TelegramBroadcastSeriesResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<TelegramBroadcastSeriesResource>,
    @body body: CreateTelegramBroadcastSeriesInput,
  ): CreatedETagged<TelegramBroadcastSeriesResource> | ApiProblem;

  /** Read a Telegram series with its live and draft versions. The answer's `ETag` is its Revision */
  @summary("Read a Telegram Broadcast series")
  @readsResource(TelegramBroadcastSeriesResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<TelegramBroadcastSeriesResource>):
    | ETagged<TelegramBroadcastSeriesResource>
    | ApiProblem;

  /** Update the name or write the draft, by JSON Merge Patch (RFC 7396) and conditional on `If-Match`. 409 when archived. */
  @summary("Update a Telegram Broadcast series")
  @updatesResource(TelegramBroadcastSeriesResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<TelegramBroadcastSeriesResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateTelegramBroadcastSeriesInput>,
  ): ETagged<TelegramBroadcastSeriesResource> | ApiProblem;
}

/** What a series' issue says on this Channel: a broadcast's content, its feed tags (`feed.list`, `feed.count`, `feed.items`) filled by each issue */
model WhatsAppBroadcastSeriesContent {
  ...OmitProperties<WhatsAppBroadcastVariant, "id">;
}

/** A version of a WhatsApp series */
model WhatsAppBroadcastSeriesVersion {
  ...BroadcastSeriesVersionFields;

  /** What each issue says */
  content: WhatsAppBroadcastSeriesContent;
}

/** A WhatsApp series: a broadcast of a feed's new items at each occurrence of its schedule */
@example(EXAMPLE_WHATSAPP_BROADCAST_SERIES)
@resource("whatsapp-broadcast-series")
@segment("whatsapp-broadcast-series")
model WhatsAppBroadcastSeriesResource {
  /** The Channel its issues are sent on, fixed when it was created */
  channel: "whatsapp";

  ...BroadcastSeriesOf<WhatsAppBroadcastSeriesVersion>;
}

/** The draft of a WhatsApp series, written whole */
model WhatsAppBroadcastSeriesDefinitionInput {
  ...BroadcastSeriesDefinitionFields;

  /** What each issue says. The feed's items are `{{ feed.list }}`, the whole list as the Channel shows it, or `feed.items` one by one. */
  content: WhatsAppBroadcastVariantInput;
}

/** Request body for creating a WhatsApp series */
@example(#{
  name: "Blog digest",
  definition: #{
    schedule: #{
      recurrence: BroadcastSeriesRecurrence.weekly,
      localTime: "09:00",
      weekdays: #[Weekday.monday],
      dayOfMonth: null,
    },
    feedUrl: "https://blog.example.com/feed.xml",
    maxItems: 5,
    segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
    content: #{ channel: "whatsapp" },
  },
})
model CreateWhatsAppBroadcastSeriesInput {
  /** Internal name */
  name: Name;

  /** The first draft */
  definition: WhatsAppBroadcastSeriesDefinitionInput;
}

/** Request body for updating a WhatsApp series: an omitted field keeps its value */
@example(#{ name: "Blog digest" })
model UpdateWhatsAppBroadcastSeriesInput {
  /** Internal name */
  name?: Name;

  /** The draft, written whole; what is live is unchanged until Publish */
  definition?: WhatsAppBroadcastSeriesDefinitionInput;
}

/** A WhatsApp series' create, read and update, with the operations every Channel shares under the same address (ADR 0210, ADR 0344) */
@tag("Broadcast series")
interface WhatsappBroadcastSeries
  extends ChannelBroadcastSeriesLifecycle<
      WhatsAppBroadcastSeriesResource,
      "a WhatsApp Broadcast series"
    > {
  /** Create a WhatsApp series, inactive, with its first draft */
  @summary("Create a WhatsApp Broadcast series")
  @createsResource(WhatsAppBroadcastSeriesResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<WhatsAppBroadcastSeriesResource>,
    @body body: CreateWhatsAppBroadcastSeriesInput,
  ): CreatedETagged<WhatsAppBroadcastSeriesResource> | ApiProblem;

  /** Read a WhatsApp series with its live and draft versions. The answer's `ETag` is its Revision */
  @summary("Read a WhatsApp Broadcast series")
  @readsResource(WhatsAppBroadcastSeriesResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<WhatsAppBroadcastSeriesResource>):
    | ETagged<WhatsAppBroadcastSeriesResource>
    | ApiProblem;

  /** Update the name or write the draft, by JSON Merge Patch (RFC 7396) and conditional on `If-Match`. 409 when archived. */
  @summary("Update a WhatsApp Broadcast series")
  @updatesResource(WhatsAppBroadcastSeriesResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<WhatsAppBroadcastSeriesResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateWhatsAppBroadcastSeriesInput>,
  ): ETagged<WhatsAppBroadcastSeriesResource> | ApiProblem;
}

const EXAMPLE_BROADCAST_SERIES_SUMMARY: BroadcastSeriesSummary = #{
  id: "bsr_01HZXB1C2D3E4F5G6H7J8K9M0N",
  name: "Blog digest",
  channel: BroadcastChannel.email,
  hasLive: true,
  hasDraft: false,
  activityState: BroadcastSeriesActivityState.active,
  nextOccurrenceAt: "2026-03-16T13:00:00Z",
  feedUnreadableSince: null,
  archivedAt: null,
  revision: 3,
  createdAt: "2026-03-10T09:00:00Z",
  updatedAt: "2026-03-10T09:30:00Z",
};

const EXAMPLE_BROADCAST_SERIES_OCCURRENCE: BroadcastSeriesOccurrence = #{
  id: "bso_01HZXB5E6F7G8H9J0K1M2N3P4Q",
  occursAt: "2026-03-09T13:00:00Z",
  issue: null,
  skipReason: BroadcastSeriesSkipReason.no_new_items,
};

const EXAMPLE_EMAIL_BROADCAST_SERIES: EmailBroadcastSeriesResource = #{
  id: "bsr_01HZXB1C2D3E4F5G6H7J8K9M0N",
  channel: "email",
  name: "Blog digest",
  live: #{
    schedule: #{
      recurrence: BroadcastSeriesRecurrence.weekly,
      localTime: "09:00",
      weekdays: #[Weekday.monday],
      dayOfMonth: null,
    },
    feedUrl: "https://blog.example.com/feed.xml",
    maxItems: 5,
    segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
    segmentVersion: 2,
    topicId: null,
    integrationId: null,
    fromEmail: null,
    content: #{
      channel: "email",
      subject: "This week: {{ feed.items.first.title }}",
      previewText: "",
      style: EXAMPLE_MESSAGE_STYLE,
      fromName: null,
      body: "",
      doc: null,
    },
  },
  draft: null,
  activityState: BroadcastSeriesActivityState.active,
  nextOccurrenceAt: "2026-03-16T13:00:00Z",
  feedUnreadableSince: null,
  archivedAt: null,
  revision: 3,
  createdAt: "2026-03-10T09:00:00Z",
  updatedAt: "2026-03-10T09:30:00Z",
};

const EXAMPLE_SMS_BROADCAST_SERIES: SmsBroadcastSeriesResource = #{
  id: "bsr_01HZXB1C2D3E4F5G6H7J8K9M0N",
  channel: "sms",
  name: "Blog digest",
  live: #{
    schedule: #{
      recurrence: BroadcastSeriesRecurrence.weekly,
      localTime: "09:00",
      weekdays: #[Weekday.monday],
      dayOfMonth: null,
    },
    feedUrl: "https://blog.example.com/feed.xml",
    maxItems: 5,
    segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
    segmentVersion: 2,
    topicId: null,
    integrationId: null,
    content: #{
      channel: "sms",
      text: "New this week: {{ feed.list }}",
      linkTracking: true,
    },
  },
  draft: null,
  activityState: BroadcastSeriesActivityState.active,
  nextOccurrenceAt: "2026-03-16T13:00:00Z",
  feedUnreadableSince: null,
  archivedAt: null,
  revision: 3,
  createdAt: "2026-03-10T09:00:00Z",
  updatedAt: "2026-03-10T09:30:00Z",
};

const EXAMPLE_TELEGRAM_BROADCAST_SERIES: TelegramBroadcastSeriesResource = #{
  id: "bsr_01HZXB1C2D3E4F5G6H7J8K9M0N",
  channel: "telegram",
  name: "Blog digest",
  live: #{
    schedule: #{
      recurrence: BroadcastSeriesRecurrence.weekly,
      localTime: "09:00",
      weekdays: #[Weekday.monday],
      dayOfMonth: null,
    },
    feedUrl: "https://blog.example.com/feed.xml",
    maxItems: 5,
    segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
    segmentVersion: 2,
    topicId: null,
    integrationId: null,
    content: #{
      channel: "telegram",
      text: "{{ feed.list }}",
      imageUrl: null,
      buttons: #[],
      linkPreview: true,
      unsubscribeButton: null,
    },
  },
  draft: null,
  activityState: BroadcastSeriesActivityState.active,
  nextOccurrenceAt: "2026-03-16T13:00:00Z",
  feedUnreadableSince: null,
  archivedAt: null,
  revision: 3,
  createdAt: "2026-03-10T09:00:00Z",
  updatedAt: "2026-03-10T09:30:00Z",
};

const EXAMPLE_WHATSAPP_BROADCAST_SERIES: WhatsAppBroadcastSeriesResource = #{
  id: "bsr_01HZXB1C2D3E4F5G6H7J8K9M0N",
  channel: "whatsapp",
  name: "Blog digest",
  live: #{
    schedule: #{
      recurrence: BroadcastSeriesRecurrence.weekly,
      localTime: "09:00",
      weekdays: #[Weekday.monday],
      dayOfMonth: null,
    },
    feedUrl: "https://blog.example.com/feed.xml",
    maxItems: 5,
    segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
    segmentVersion: 2,
    topicId: null,
    integrationId: null,
    content: #{ channel: "whatsapp", content: null },
  },
  draft: null,
  activityState: BroadcastSeriesActivityState.active,
  nextOccurrenceAt: "2026-03-16T13:00:00Z",
  feedUnreadableSince: null,
  archivedAt: null,
  revision: 3,
  createdAt: "2026-03-10T09:00:00Z",
  updatedAt: "2026-03-10T09:30:00Z",
};
