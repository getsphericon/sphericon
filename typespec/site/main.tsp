import "@typespec/http";
import "@typespec/rest";
import "@typespec/openapi";

import "../common/scalars.tsp";
import "../common/attention.tsp";
import "../common/postal-address.tsp";
import "../common/audit.tsp";
import "../common/system-events.tsp";
import "../common/money.tsp";
import "../common/pagination.tsp";
import "../common/sort.tsp";
import "../common/errors.tsp";
// scopes.tsp before crud.tsp: the external CRUD templates constrain their scope parameters to
// ApiTokenScope, and a scope enum first checked through them loses its doc and extensions.
import "../common/scopes.tsp";
import "./scopes.tsp";
import "../common/crud.tsp";
import "../common/contact-export.tsp";
import "../common/lint.tsp";
import "../common/broadcasts.tsp";
import "../common/authors.tsp";
import "../common/review-hosts.tsp";
import "../common/holds.tsp";
import "../common/outcomes.tsp";
import "../common/consent.tsp";
import "../common/engagement-tracking.tsp";
import "../common/contacts.tsp";
import "../common/limits.tsp";
import "../common/integrations.tsp";
import "../common/sending-domains.tsp";
import "../common/tracking-domains.tsp";
import "../common/tags.tsp";
import "../common/telegram-content.tsp";
import "../common/telegram-start-links.tsp";
import "../common/templates.tsp";
import "../common/webhooks.tsp";
// Before the resources: an enum first checked through a template of another file loses its doc.
import "../common/automations.tsp";
import "../common/brand-kit.tsp";
import "../common/captured-messages.tsp";
import "../common/custom-fields.tsp";
import "../common/engagement.tsp";
import "../common/enrollments.tsp";
import "../common/conditions.tsp";
import "../common/rules.tsp";
import "../common/segments.tsp";
import "../common/suppressions.tsp";
import "../common/workspaces.tsp";
import "../common/sending-rules.tsp";
import "../common/control-group.tsp";
import "../common/permissions.tsp";
import "../common/signup-items.tsp";
import "./resources/consent.tsp";
import "./resources/sms-consent.tsp";
import "./resources/engagement-tracking.tsp";
import "./resources/contacts.tsp";
import "./resources/contact-imports.tsp";
import "./resources/custom-fields.tsp";
import "./resources/segments.tsp";
import "./resources/contact-csv-export.tsp";
import "./list-search.tsp";
import "./resources/tags.tsp";
import "./resources/telegram.tsp";
import "./resources/auth.tsp";
import "./resources/workspaces.tsp";
import "./resources/postal-address-formats.tsp";
import "./resources/memberships.tsp";
import "./resources/invitations.tsp";
import "./resources/me.tsp";
import "./resources/signup-survey.tsp";
import "./resources/second-factor.tsp";
import "./resources/identities.tsp";
import "./resources/passkeys.tsp";
import "./resources/passkey-login.tsp";
import "./resources/events.tsp";
import "./resources/tokens.tsp";
import "./resources/connections.tsp";
import "./resources/personal-tokens.tsp";
import "./resources/integrations.tsp";
import "./resources/broadcasts.tsp";
import "./resources/broadcasts-sms.tsp";
import "./resources/broadcasts-telegram.tsp";
import "./resources/broadcasts-email.tsp";
import "./resources/templates.tsp";
import "./resources/brand-kit.tsp";
import "./resources/identity-secret.tsp";
import "./resources/join-domains.tsp";
import "./resources/automations.tsp";
import "./resources/enrollments.tsp";
import "./resources/rules.tsp";
import "./resources/webhooks.tsp";
import "./resources/sending-domains.tsp";
import "./resources/tracking-domains.tsp";
import "./resources/analytics.tsp";
import "./resources/setup-checklist.tsp";
import "./resources/attention.tsp";
import "./resources/suppressions.tsp";
import "./resources/transactional-emails.tsp";
import "./resources/captured-messages.tsp";
import "./resources/oauth.tsp";
import "./resources/audit.tsp";
import "./resources/instance.tsp";
import "./resources/schema.tsp";
import "./resources/legal-documents.tsp";
import "./resources/optional-consents.tsp";

using TypeSpec.OpenAPI;
using TypeSpec.Http;

@service(#{ title: "Sphericon Site API" })
@doc("The API of the Sphericon web app, authenticated by the session cookie.")
@info(#{ version: "1.0.0" })
@server("http://localhost:3000", "Local development site API")
@useAuth(ApiKeyAuth<ApiKeyLocation.cookie, "JWT">)
@everyOperationDeclares("workspacePermissions", "problem")
@closedRequestBodies
namespace Sphericon;
