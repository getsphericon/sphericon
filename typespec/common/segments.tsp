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
