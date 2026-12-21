using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** A Topic label and its current availability, without its related senders. */
model SiteTopicChoice {
  id: EntityId;
  name: string;
  archived: boolean;
}

// A computed list for selectors projects labels without the related senders in the Topic table.
@route("/workspaces/{workspaceId}/topic-options")
@tag("Site Topics")
namespace SiteTopicChoices {
  /** Search kept Topics, including archived Topics when recording or filtering historical opt-outs. */
  @get
  @requiresPermissions(#[])
  op list(
    @path workspaceId: EntityId,
    ...SiteTopicPageQuery,
    @query search?: string,
    @query includeArchived?: boolean,
    @query(#{ explode: true }) excludeTopic?: EntityId[],
  ): SiteTopicPage<SiteTopicChoice> | SiteErrorResponse;
}
