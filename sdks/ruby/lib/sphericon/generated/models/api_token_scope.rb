# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Every API token scope: the one vocabulary of the external API
      ApiTokenScope = {
        AnalyticsRead: "analytics:read",
        AttentionRead: "attention:read",
        ContactsRead: "contacts:read",
        ContactsWrite: "contacts:write",
        ContactsExport: "contacts:export",
        SuppressionsWrite: "suppressions:write",
        EventsRead: "events:read",
        EventsWrite: "events:write",
        SegmentsRead: "segments:read",
        SegmentsWrite: "segments:write",
        TopicsRead: "topics:read",
        TopicsWrite: "topics:write",
        BroadcastsRead: "broadcasts:read",
        BroadcastsWrite: "broadcasts:write",
        AutomationsRead: "automations:read",
        AutomationsWrite: "automations:write",
        EnrollmentsRead: "enrollments:read",
        MessagesRead: "messages:read",
        TemplatesRead: "templates:read",
        TemplatesWrite: "templates:write",
        WebhooksRead: "webhooks:read",
        WebhooksRotate: "webhooks:rotate",
        WebhooksTest: "webhooks:test",
        Custom_fieldsRead: "custom_fields:read",
        Custom_fieldsWrite: "custom_fields:write",
        Sending_domainsRead: "sending_domains:read",
        Tracking_domainsRead: "tracking_domains:read",
        IntegrationsRead: "integrations:read",
        EmailsSend: "emails:send",
        BroadcastsSend: "broadcasts:send",
        AutomationsPublish: "automations:publish",
        ConfirmationsSend: "confirmations:send",
        McpSend: "mcp:send",
        McpPersistent_approval: "mcp:persistent_approval",
        ContactsImport: "contacts:import",
        Sending_domainsWrite: "sending_domains:write",
        Tracking_domainsWrite: "tracking_domains:write",
        IntegrationsWrite: "integrations:write",
        WebhooksWrite: "webhooks:write",
        ContactsErase: "contacts:erase",
        Captured_messagesRead: "captured_messages:read",
        Captured_messagesWrite: "captured_messages:write",
        TokensRead: "tokens:read",
        TokensWrite: "tokens:write",
        AuditRead: "audit:read"
      }.freeze
    end
  end
end
