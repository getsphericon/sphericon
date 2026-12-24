using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Rule: a stateless reaction to an Event. When any of its Trigger events is recorded for a
 * Contact and its condition holds, its Actions run at once, in order. Its definition is versioned
 * (ADR 0065): an edit writes the draft, and publishing, a separate send-class operation, makes it
 * live. Created Rules are inactive. */
@resource("rules")
@segment("rules")
@example(ruleExample)
model RuleResource {
  /** Unique identifier */
  @key("ruleId")
  id: EntityId;

  /** Rule name */
  name: string;

  /** Whether it acts: active reacts to Events, inactive acts on nothing */
  activityState: RuleActivityState;

  /** What the Rule does now; null until it is first published */
  live: RuleVersion | null;

  /** Unpublished changes, the one version above live; null when there are none */
  draft: RuleVersion | null;

  /** When the Rule last became active by Publish. It acts only on Events recorded after it. */
  activatedAt: Timestamp | null;

  /** When the Rule was deleted (discarded): it is kept with its Firings, read by id only, never fires and changes no more. Null while it is kept. */
  discardedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer's `ETag` */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** A Rule in the list; its get answers the definitions */
@example(ruleSummaryExample)
model RuleSummary {
  ...OmitProperties<RuleResource, "live" | "draft">;

  /** Whether it has a published version */
  hasLive: boolean;

  /** Whether it has unpublished changes */
  hasDraft: boolean;
}

/** A page of the Workspace's Rules, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[ruleSummaryExample], totalItems: 1, totalPages: 1 })
model RulePage is NumberedPage<RuleSummary>;

@tag("Rules")
interface Rules
  extends ExternalCrudConditional<
      RuleResource,
      "a Rule",
      "Rules",
      CreateRuleInput,
      UpdateRuleInput,
      ApiTokenScope.automationsRead,
      ApiTokenScope.automationsWrite,
      ApiTokenScope.automationsWrite,
      {},
      RulePage
    > {
  /** Publish a Rule, conditional on `If-Match` (`428` without it, `412` when the Rule has moved): its draft becomes live, or with no draft its live version is resumed, and an inactive Rule becomes active and reacts to Events recorded from now on, never to past ones. 409 with neither draft nor live version. Needs the automations:publish scope. */
  @summary("Publish a Rule")
  @action("publish")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.automationsPublish])
  @effect(Effect.send)
  publish(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<RuleResource>,
    ...IfMatch,
  ): ETagged<RuleResource> | ApiProblem;

  /** Drop the draft, conditional on `If-Match`: the live version is again the latest. 409 when there is no draft or nothing is live. Needs the automations:write scope. */
  @summary("Revert a Rule to its live version")
  @action("revert")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.automationsWrite])
  @effect(Effect.change)
  revert(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<RuleResource>,
    ...IfMatch,
  ): ETagged<RuleResource> | ApiProblem;

  /** Read what publishing the Rule would approve (ADR 0132): every author of a change to its draft since it was last published, the host of every HTTP Action URL the draft adds, and the revision that was read on. Publish does not need it read, but it is refused as Publish would refuse the draft, with the same problem and field (ADR 0203). Not send-class: over MCP no mcp:send. Needs the automations:read scope. */
  @summary("Review a Rule before it is published")
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.automationsRead])
  review(...ResourceParameters<RuleResource>):
    | RateLimited<RuleDraftReview>
    | ApiProblem;

  /** Deactivate a Rule: it stops firing. Needs the automations:write scope. */
  @summary("Deactivate a Rule")
  @action("deactivate")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.automationsWrite])
  @effect(Effect.change)
  deactivate(...IdempotencyKeyHeader, ...ResourceParameters<RuleResource>):
    | ETagged<RuleResource>
    | ApiProblem;
}

/** A page of a Rule's Firings, with the exact totals of the Rule's Firings (ADR 0342) */
@example(#{ items: #[ruleFiringExample], totalItems: 1, totalPages: 1 })
model RuleFiringPage is NumberedPage<RuleFiringResource>;

@tag("Rules")
namespace FiringPreviews {
  /** Dry-run a Rule on a stored Event: whether it would fire and which Actions would run. Writes and runs nothing. Needs the automations:read scope. */
  @summary("Preview a Rule on an Event")
  @post
  @requiresScopes(#[ApiTokenScope.automationsRead])
  @effect(Effect.read)
  @action("firing-previews")
  @autoRoute
  op create(...ResourceParameters<RuleResource>, @body body: DryRunRuleInput):
    | RateLimited<RuleDryRunResource>
    | ApiProblem;
}

@tag("Rules")
namespace RuleFirings {
  /** List a Rule's Firings, newest first. Needs the automations:read scope. */
  @summary("List a Rule's Firings")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.automationsRead])
  @action("firings")
  @autoRoute
  op list(...ResourceParameters<RuleResource>, ...NumberedQuery):
    | RateLimited<RuleFiringPage>
    | ApiProblem;
}

/** A Rule as the API shows it */
const ruleExample: RuleResource = #{
  id: "rul_01HZXB1C2D3E4F5G6H7J8K9M0N",
  name: "Tag buyers",
  activityState: RuleActivityState.active,
  live: ruleVersionExample,
  draft: null,
  activatedAt: "2026-03-14T09:30:00Z",
  discardedAt: null,
  revision: 2,
  createdAt: "2026-03-14T09:00:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

const ruleSummaryExample: RuleSummary = #{
  id: "rul_01HZXB1C2D3E4F5G6H7J8K9M0N",
  name: "Tag buyers",
  activityState: RuleActivityState.active,
  activatedAt: "2026-03-14T09:30:00Z",
  discardedAt: null,
  revision: 2,
  createdAt: "2026-03-14T09:00:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
  hasLive: true,
  hasDraft: false,
};

/** A Firing of that Rule */
const ruleFiringExample: RuleFiringResource = #{
  id: "fir_01HZXB5E6F7G8H9J0K1M2N3P4Q",
  ruleId: "rul_01HZXB1C2D3E4F5G6H7J8K9M0N",
  contactId: "ct_01HZX8K2M4N6P8Q0R2S4T6V8W0",
  action: "order.completed",
  eventSourceId: "order-1001",
  results: #[
    #{ type: RuleActionType.apply_tag, status: RuleActionStatus.succeeded }
  ],
  completedAt: "2026-03-14T09:31:00Z",
  createdAt: "2026-03-14T09:31:00Z",
};

@@doc(
  Rules.list,
  "List Rules, a page at a time, each without its versions, which the get answers"
);
