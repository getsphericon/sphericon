using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Topic label and its current availability, without its related senders. */
model SiteTopicChoice {
  id: EntityId;
  name: string;
  archived: boolean;
}

/** ID of an existing choice to omit, as a positive decimal string. */
@pattern("^[1-9][0-9]{0,17}$")
scalar SiteExcludedTopicId extends string;

// A computed list for selectors projects labels without the related senders in the Topic table.
@tag("Site Topics")
namespace SiteTopicChoices {
  /** Search kept Topics, including archived Topics when recording or filtering historical opt-outs. */
  @get
  @requiresPermissions(#[])
  @action("topic-options")
  @autoRoute
  op list(
    ...ResourceParameters<SiteWorkspaceResource>,
    ...SiteTopicPageQuery,
    @query search?: string,
    @query includeArchived?: boolean,
    @query(#{ explode: true }) excludeTopic?: SiteExcludedTopicId[],
  ): SiteTopicPage<SiteTopicChoice> | SiteErrorResponse;
}
