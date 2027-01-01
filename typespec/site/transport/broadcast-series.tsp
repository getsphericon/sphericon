import "./local-calendar.tsp";

// What a Broadcast series is made of on every Channel (ADR 0135): its schedule, its feed and what its
// occurrences come to. Its content is in the shape of its Channel, beside the Channel's Broadcasts.

namespace Sphericon;

/** How often a series sends: `weekly` on chosen weekdays, all seven of them being daily, or `monthly` on one day of every month */
enum BroadcastSeriesRecurrence {
  weekly,
  monthly,
}

/** A day of a month; a month that lacks it has its last day in its place */
@minValue(1)
@maxValue(31)
scalar BroadcastSeriesDayOfMonth extends int32;

/** When a series sends, in the Workspace time zone */
model BroadcastSeriesScheduleFields {
  /** On chosen weekdays, or on a day of every month */
  recurrence: BroadcastSeriesRecurrence;

  /** The time of day of each occurrence. On the day the clocks skip it, it is as much later as they skip; on the day they repeat it, it is the first of the two. */
  localTime: LocalTime;

  /** The weekdays of a `weekly` schedule, at least one; empty on a `monthly` one */
  @maxItems(7)
  weekdays: Weekday[];

  /** The day of a `monthly` schedule; null on a `weekly` one */
  dayOfMonth: BroadcastSeriesDayOfMonth | null;
}

model BroadcastSeriesSchedule {
  ...BroadcastSeriesScheduleFields;
}

model BroadcastSeriesScheduleInput {
  ...BroadcastSeriesScheduleFields;
}

/** The most items of the feed one issue carries, the newest of the new ones */
@minValue(1)
@maxValue(50)
scalar BroadcastSeriesMaxItems extends int32;

/** The address of an RSS, Atom or JSON Feed, at https */
@maxLength(2048)
scalar BroadcastSeriesFeedUrl extends string;

/** What a version of a series holds on every Channel, beside its content */
model BroadcastSeriesSettings<Schedule> {
  /** When it sends, in the Workspace time zone */
  schedule: Schedule;

  /** The feed its issues are made of: RSS, Atom or JSON Feed, at https. Whoever controls it controls the text and the links of the next issue. Null while none is chosen, which Publish refuses. */
  feedUrl: BroadcastSeriesFeedUrl | null;

  /** The most items one issue carries: the newest of the items the series has not seen. Every new item is seen once the issue is made, also one over the limit. */
  maxItems: BroadcastSeriesMaxItems;

  /** The segment its issues go to; all contacts is a segment whose condition is empty. Null while none is chosen, which Publish refuses. Publish pins the segment's latest version, and every issue goes to that one. */
  segmentId: EntityId | null;

  /** The topic its issues belong to (ADR 0276); null for none. An opt-out of it stops its issues, and an opt-out of all broadcasts stops them either way. */
  topicId: EntityId | null;

  /** The Integration its issues go through, of the series' Channel; null is the Channel's default */
  integrationId: EntityId | null;
}

/** Whether a series makes issues now */
enum BroadcastSeriesActivityState {
  active,
  inactive,
}

/** Why an occurrence of a series sent nothing. None of them marks an item of the feed as seen: what it would have carried waits for the next issue. */
enum BroadcastSeriesSkipReason {
  /** The feed held nothing the series had not seen */
  no_new_items,

  /** The feed did not answer, or answered with something that is no feed */
  feed_unreadable,

  /** The issue before it was still sending */
  previous_sending,

  /** Sending was held, in the Workspace or on the Integration the series sends through */
  held,

  /** The app came to it more than an hour late */
  late,

  /** The message with its items was over its Channel's length limit */
  too_long,

  /** What it sends with was no longer fit to send: its segment, topic, Integration or Sending domain, or a WhatsApp template Meta no longer offers */
  not_sendable,
}

/** What an occurrence of a series came to */
model BroadcastSeriesOccurrenceOf<Issue> {
  /** Unique identifier */
  id: EntityId;

  /** When the series was to send */
  occursAt: Timestamp;

  /** The issue it made, an ordinary broadcast; null when it was skipped */
  issue: Issue | null;

  /** Why it was skipped; null when it made an issue */
  skipReason: BroadcastSeriesSkipReason | null;
}

/** Where a series is in its life, on every Channel */
model BroadcastSeriesLifecycle {
  /** Whether it makes an issue at each occurrence: Publish starts it, Deactivate and Archive stop it */
  activityState: BroadcastSeriesActivityState;

  /** When its next occurrence comes; null while it is inactive */
  nextOccurrenceAt: Timestamp | null;

  /** Since when its feed cannot be read; null while it can, and while the series is inactive */
  feedUnreadableSince: Timestamp | null;

  /** When it was archived; null while it is kept. An archived series is read-only until it is unarchived. */
  archivedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): Publish and Revert name it */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}
