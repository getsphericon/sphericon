import "../lib/main.tsp";

namespace Sphericon;

// MCP projection overrides (ADR 0016), declared with `@mcp` (typespec/lib), which writes the
// operation's `x-mcp` extension. Every /api operation becomes an MCP tool at /mcp unless it
// carries `@mcp(#{ hidden: true })`; `name` overrides the default tool name (the operation id
// in snake_case, e.g. `contacts_list`).

// API token management is never an agent capability.
@@mcp(Tokens.create, #{ hidden: true });
@@mcp(Tokens.list, #{ hidden: true });
@@mcp(Tokens.get, #{ hidden: true });
@@mcp(Tokens.delete, #{ hidden: true });
@@mcp(InitialTokens.create, #{ hidden: true });

// Regenerating an Integration's hook key breaks a working URL and needs a person (ADR 0254).
@@mcp(IntegrationKeyRotations.create, #{ hidden: true });

// Rotating a Webhook endpoint's signing secret hands out the new secret; an agent never handles one (ADR 0345).
@@mcp(WebhookSecretRotations.create, #{ hidden: true });

// An agent only narrows consent: it has no tool that lifts an opt-out (ADR 0270).
@@mcp(UnsubscribeLifts.create, #{ hidden: true });

// The link to a person's Preference page goes through the customer's server only (ADR 0278).
@@mcp(PreferenceLinks.create, #{ hidden: true });

// Removing a retired Tracking domain breaks the links in mail already sent on it and needs a
// person (ADR 0071).
@@mcp(TrackingDomains.remove, #{ hidden: true });

// A tool's arguments are JSON, which carries no file: an agent lists the Images and reuses one by its
// address (ADR 0078).
@@mcp(Images.create, #{ hidden: true });

// Deleting every Captured message in one call needs a person (ADR 0058).
@@mcp(CapturedMessages.deleteAll, #{ hidden: true });

// The Audit log is never an agent capability (ADR 0016, ADR 0022).
@@mcp(AuditEntries.list, #{ hidden: true });

// Names in sphericon vocabulary where the default would read poorly.
@@mcp(ConfirmationRequests.create, #{ name: "contacts_confirmation_request" });
@@mcp(Events.create, #{ name: "events_record" });
@@mcp(EventActions.list, #{ name: "events_actions_list" });
@@mcp(EventProperties.list, #{ name: "events_properties_list" });
@@mcp(SkippedEntries.list, #{ name: "automations_skipped_entries_list" });
@@mcp(ContactsBatch.upsert, #{ name: "contacts_upsert_batch" });
@@mcp(AdSpendBatch.upsert, #{ name: "ad_spend_upsert_batch" });

@@mcp(EmailSchema.get, #{ name: "email_schema" });
@@mcp(BrandKit.get, #{ name: "brand_get" });

// Read-only reference data (ADR 0016).
@@mcp(CustomFields.list, #{ name: "custom_fields_list" });
@@mcp(SendingDomains.list, #{ name: "sending_domains_list" });
@@mcp(Integrations.list, #{ name: "integrations_list" });
@@mcp(SendingDomainRates.list, #{ name: "sending_domains_rates" });
