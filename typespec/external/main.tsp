import "@typespec/http";
import "@typespec/rest";
import "@typespec/openapi";
import "@typespec/versioning";

import "../common/scalars.tsp";
import "../common/events.tsp";
import "../common/attention.tsp";
import "../common/postal-address.tsp";
import "../common/audit.tsp";
import "../common/system-events.tsp";
import "../common/instance-activity.tsp";
import "../common/money.tsp";
import "../common/pagination.tsp";
import "../common/cursor-pages.tsp";
import "../common/errors.tsp";
import "../common/versions.tsp";
// scopes.tsp before crud.tsp: the external CRUD templates constrain their scope parameters to
// ApiTokenScope, and a scope enum first checked through them loses its doc and extensions.
import "../common/scopes.tsp";
import "../common/crud.tsp";
import "../lib/effect.tsp";
import "./crud.tsp";
import "../common/contact-export.tsp";
import "../common/lint.tsp";
import "../common/broadcasts.tsp";
import "../common/authors.tsp";
import "../common/review-hosts.tsp";
import "../common/holds.tsp";
import "../common/outcomes.tsp";
import "../common/consent.tsp";
import "../common/engagement-tracking.tsp";
import "../common/channel-state.tsp";
import "../common/contacts.tsp";
import "../common/limits.tsp";
import "../common/integrations.tsp";
import "../common/sending-domains.tsp";
import "../common/tracking-domains.tsp";
import "../common/tags.tsp";
import "../common/telegram-content.tsp";
import "../common/telegram-start-links.tsp";
import "../common/email-content.tsp";
import "../common/templates.tsp";
import "../common/webhooks.tsp";
// Before the resources: an enum first checked through a template of another file loses its doc.
import "../common/automations.tsp";
import "../common/brand-kit.tsp";
import "../common/message-style.tsp";
import "../common/captured-messages.tsp";
import "../common/custom-fields.tsp";
import "../common/engagement.tsp";
import "../common/enrollments.tsp";
import "../common/conditions.tsp";
import "../common/rules.tsp";
import "../common/segments.tsp";
import "../common/suppressions.tsp";
import "../common/contact-consent.tsp";
import "../common/workspaces.tsp";
import "../common/sending-rules.tsp";
import "../common/control-group.tsp";
import "./resources/contacts.tsp";
import "./resources/segments.tsp";
import "./resources/tags.tsp";
import "./resources/telegram-start-links.tsp";
import "./resources/automations.tsp";
import "./resources/enrollments.tsp";
import "./resources/rules.tsp";
import "./resources/broadcasts.tsp";
import "./resources/messages.tsp";
import "./resources/emails.tsp";
import "./resources/events.tsp";
import "./resources/reference.tsp";
import "./resources/integrations.tsp";
import "./resources/captured-messages.tsp";
import "./resources/sending-domains.tsp";
import "./resources/tracking-domains.tsp";
import "./resources/consent.tsp";
import "./resources/templates.tsp";
import "./resources/brand-kit.tsp";
import "./resources/webhooks.tsp";
import "./resources/auth.tsp";
import "./resources/workspace.tsp";
import "./resources/attention.tsp";
import "./resources/audit.tsp";
import "./resources/export.tsp";
import "./resources/export-contacts.tsp";
import "./resources/export-messages.tsp";
import "./resources/export_audit.tsp";
import "./resources/export-erasures.tsp";
import "./resources/webhook-events.tsp";
import "./mcp.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Versioning;

@service(#{ title: "Sphericon External API" })
@doc("""
  The Sphericon external API: manage a workspace's contacts, events, segments, automations and broadcasts with a workspace API token.
  
  What a client may rely on, for every operation (ADR 0222):
  
  - **Ids are opaque strings.** An id is a string a client stores and sends back as it got it; it must not parse it, compare it by size or build one. How the server makes ids may change within a version.
  - **An enum in a response is open.** A later release of this version may add a value to any enum a response carries (a status, a kind, a webhook event's `type`): a client accepts a value it does not know, and treats it as "other", instead of failing.
  - **An enum in a request is closed.** A request may send only the values the contract lists; any other is refused as invalid input.
  - **Property names are camelCase** everywhere, in a JSON body, an Export stream row and a webhook payload alike.
  """)
@info(#{ version: "1.0.0" })
@server("https://api.sphericon.app/v1", "Production API")
@server("http://localhost:3000/api/v1", "Local development API")
@useAuth(BearerAuth)
@versioned(Versions)
@everyOperationDeclares(
  "scopes",
  "problem",
  "effect",
  "described",
  "exemplified",
  "rateLimitHeaders"
)
@closedRequestBodies
namespace Sphericon;
