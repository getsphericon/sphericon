import "@typespec/http";
import "@typespec/rest";
import "@typespec/openapi";
import "@typespec/versioning";

import "./transport/scalars.tsp";
import "./transport/events.tsp";
import "./transport/attention.tsp";
import "./transport/postal-address.tsp";
import "./transport/audit.tsp";
import "./transport/system-events.tsp";
import "./transport/system-event-catalogue.tsp";
import "./transport/instance-activity.tsp";
import "./transport/money.tsp";
import "./transport/numbered-pages.tsp";
import "./transport/errors.tsp";
import "./api-version.tsp";
import "./transport/versions.tsp";
// scopes.tsp before crud.tsp: the external CRUD templates constrain their scope parameters to
// ApiTokenScope, and a scope enum first checked through them loses its doc and extensions.
import "./transport/scopes.tsp";
import "./transport/archived-filter.tsp";
import "./effect.tsp";
import "./crud.tsp";
import "./transport/contact-export.tsp";
import "./transport/visitor-namespace.tsp";
import "./transport/event-sources.tsp";
import "./transport/lint.tsp";
import "./transport/result-figures.tsp";
import "./transport/broadcasts.tsp";
import "./transport/authors.tsp";
import "./transport/review-hosts.tsp";
import "./transport/holds.tsp";
import "./transport/outcomes.tsp";
import "./transport/consent.tsp";
import "./transport/engagement-tracking.tsp";
import "./transport/channel-state.tsp";
import "./transport/contact-sources.tsp";
import "./transport/contacts.tsp";
import "./transport/limits.tsp";
import "./transport/integrations.tsp";
import "./transport/connections.tsp";
import "./transport/warehouse-feeds.tsp";
import "./transport/ad-spend-readings.tsp";
import "./transport/sending-domains.tsp";
import "./transport/tracking-domains.tsp";
import "./transport/tags.tsp";
import "./transport/telegram-content.tsp";
import "./transport/whatsapp-content.tsp";
import "./transport/telegram-start-links.tsp";
import "./transport/whatsapp-start-links.tsp";
import "./transport/email-content.tsp";
import "./transport/templates.tsp";
import "./transport/webhooks.tsp";
// Before the resources: an enum first checked through a template of another file loses its doc.
import "./transport/automations.tsp";
import "./transport/broadcast-series.tsp";
import "./transport/brand-kit.tsp";
import "./transport/message-style.tsp";
import "./transport/captured-messages.tsp";
import "./transport/business-event-deliveries.tsp";
import "./transport/custom-fields.tsp";
import "./transport/engagement.tsp";
import "./transport/enrollments.tsp";
import "./transport/conditions.tsp";
import "./transport/rules.tsp";
import "./transport/segments.tsp";
import "./transport/topics.tsp";
import "./transport/suppressions.tsp";
import "./transport/contact-consent.tsp";
import "./transport/workspaces.tsp";
import "./transport/sending-rules.tsp";
import "./transport/control-group.tsp";
import "./resources/contacts.tsp";
import "./resources/segments.tsp";
import "./resources/ad-spend.tsp";
import "./resources/topics.tsp";
import "./resources/workspace-results.tsp";
import "./resources/tags.tsp";
import "./resources/telegram-start-links.tsp";
import "./resources/whatsapp-start-links.tsp";
import "./resources/automations.tsp";
import "./resources/enrollments.tsp";
import "./resources/rules.tsp";
import "./resources/broadcasts.tsp";
import "./resources/broadcast-series.tsp";
import "./resources/images.tsp";
import "./resources/messages.tsp";
import "./resources/emails.tsp";
import "./resources/events.tsp";
import "./resources/reference.tsp";
import "./resources/integrations.tsp";
import "./resources/connections.tsp";
import "./resources/warehouse-feeds.tsp";
import "./resources/ad-spend-readings.tsp";
import "./resources/business-event-deliveries.tsp";
import "./resources/captured-messages.tsp";
import "./resources/sending-domains.tsp";
import "./resources/tracking-domains.tsp";
import "./resources/consent.tsp";
import "./resources/templates.tsp";
import "./resources/brand-kit.tsp";
import "./resources/webhooks.tsp";
import "./resources/auth.tsp";
import "./resources/workspace.tsp";
import "./resources/analytics.tsp";
import "./resources/analytics-campaigns.tsp";
import "./resources/attention.tsp";
import "./resources/audit.tsp";
import "./resources/webhook-events.tsp";
import "./resources/organization-workspaces.tsp";
import "./resources/organization-people.tsp";
import "./mcp.tsp";
import "./tag-metadata.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Versioning;

@service(#{ title: "Sphericon External API" })
@doc("""
  The Sphericon external API: manage a workspace's contacts, events, segments, automations and broadcasts with a workspace API token.
  
  What a client may rely on, for every operation (ADR 0222):
  
  - **An operation under `/organizations/{organizationId}` takes an Organization token** (ADR 0412), which an Organization Owner makes in the app; it reads no Workspace's data. Every other operation takes an API token or a personal token. Each refuses the other's credential with `403` and the code `organization_token_required` or `api_token_required`.
  - **The credential of a Workspace is an API token or a personal token.** The token an agent was given by connecting over OAuth is issued for `/mcp` and works only there: here it is refused with `403`.
  - **Ids are opaque strings.** An id is a string a client stores and sends back as it got it; it must not parse it, compare it by size or build one. How the server makes ids may change within a version.
  - **An enum in a response is open.** A later release of this version may add a value to any enum a response carries (a status, a kind, a webhook event's `type`): a client accepts a value it does not know, and treats it as "other", instead of failing.
  - **An enum in a request is closed.** A request may send only the values the contract lists; any other is refused as invalid input.
  - **The version travels in a header, not in the path.** `Sphericon-Version: YYYY-MM-DD` is an optional request header naming the version the client speaks (`ApiVersion`). A credential pins the current version when it is created: a request without the header is answered at its credential's pinned version, so a client that never sends it does not break when the instance upgrades. A version the API does not have is refused with `400` and the code `unknown_api_version`, whose `servedVersions` lists the versions the instance serves, oldest first. Every response carries `Sphericon-Version` with the version it was answered at.
  - **A list pages by number** (ADR 0342). It takes `page` (from 1) and `pageSize` (25 when absent, at most 100) and answers `items`, `totalItems` and `totalPages`; a page past the last one has no items and the same totals. A set that is bounded answers all its items in one response, with no page. There is no cursor on this API.
  - **Property names are camelCase** everywhere, in a JSON body and a webhook payload alike.
  """)
@info(#{ version: "1.0.0" })
@tagMetadata(referenceTags)
// The compiler applies the decorators from the last up, and an SDK generator takes the first server
// of the document as its default: production is written last.
@server("http://localhost:3000/api", "Local development API")
@server("https://api.sphericon.app", "Production API")
@useAuth(BearerAuth)
@extension("x-version-header", VersionHeader)
@versioned(Versions)
@everyOperationDeclares(
  "pagination",
  "scopes",
  "organizationScopes",
  "problem",
  "effect",
  "described",
  "exemplified",
  "rateLimitHeaders"
)
@closedRequestBodies
@derivedErrors
namespace Sphericon;
