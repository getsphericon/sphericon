import "./live-use.tsp";

// The Segment write bodies: /site and /api take them the same way. A Segment's Condition is in
// conditions.tsp.

namespace Sphericon;

/** Request body for creating a segment */
@example(#{
  name: "VIP customers",
  condition: #{
    kind: "group",
    combinator: ConditionCombinator.and,
    entries: #[#{ kind: "tag", name: "vip", operator: HasOperator.has }],
  },
})
model CreateSegmentInput {
  /** Segment name */
  name: Name;

  /** Segment condition: the tree of tests; an empty group matches all contacts */
  condition: SegmentConditionInput;
}

/** Request body for updating a segment */
@example(#{ name: "Loyal customers" })
model UpdateSegmentInput {
  /** Segment name */
  name?: Name;

  /** Segment condition: the tree of tests; an empty group matches all contacts */
  condition?: SegmentConditionInput;
}

/** One state of a segment's condition (ADR 0316): immutable, numbered from 1 within the segment. Saving a changed condition makes the next one; a rename, an archive and a save that changes nothing make none. */
@example(#{
  number: 2,
  condition: #{
    kind: "group",
    combinator: ConditionCombinator.and,
    entries: #[#{ kind: "tag", name: "vip", operator: HasOperator.has }],
  },
  author: #{
    kind: AuthorKind.user,
    user: #{ id: "usr_01HZX8K2M4N6P8Q0R2S4T6V8W0", name: "Ann Lee" },
    firstWriteAt: "2026-03-14T09:30:00Z",
    lastWriteAt: "2026-03-14T09:30:00Z",
  },
  createdAt: "2026-03-14T09:30:00Z",
})
model SegmentVersionResource {
  /** The version's number within its segment: 1 for the first state, then 2, 3 */
  number: VersionNumber;

  /** The condition of this state: the tree of tests */
  condition: SegmentCondition;

  /** Who made the version; null for the first version of a segment that existed before versions were kept, and for a version a job made. Both its times are the version's `createdAt` */
  author: Author | null;

  /** When the version was made */
  createdAt: Timestamp;
}

/** A segment as a use of it names it (ADR 0316): a broadcast's audience or an automation's Segment entry trigger. Read live from the segment, so a rename or a new version shows at once; the use keeps no copy of it */
model SegmentRef {
  /** Unique identifier of the segment */
  id: EntityId;

  /** The segment's current name */
  name: Name;

  /** When the segment was archived; null while it is not. An archived segment cannot be chosen anew, and a use that pinned one of its versions goes on reading it */
  archivedAt: Timestamp | null;

  /** The number of the segment's latest version: a use that pinned an older one is behind it */
  version: VersionNumber;
}

/** One armed use of a segment (ADR 0316): the version it pinned stays its audience until the use is disarmed or adopts a newer one */
@example(#{
  id: "brd_01HZX8P1Q2R3S4T5V6W7X8Y9Z0",
  kind: UsedByKind.broadcast,
  name: "Renewal reminder",
  channel: BroadcastChannel.email,
  segmentVersion: 1,
})
model SegmentUse {
  /** The id of the broadcast, automation or on-site form, by its kind */
  id: EntityId;

  /** What kind of use this is: a scheduled or sending `broadcast`, an active `automation` whose live version starts when a contact enters the segment, or a published `onsiteForm` whose audience is in or outside the segment. No other kind is a use */
  kind: UsedByKind;

  /** The name of the broadcast, automation or on-site form */
  name: Name;

  /** The channel of a broadcast; null for an automation and an on-site form */
  channel: BroadcastChannel | null;

  /** The number of the segment version the use pinned */
  segmentVersion: VersionNumber;
}

/** Where a segment is used (ADR 0316): the scheduled and sending broadcasts, the automations whose live version pins it and the published on-site forms, each with the version it pinned. A sent broadcast, an inactive automation and an unpublished form are not listed. Ordered by kind, then id. */
@example(#{ items: #[] })
model SegmentUseList {
  items: SegmentUse[];
}
