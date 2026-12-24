package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Every API token scope: the one vocabulary of the external API
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ApiTokenScope implements ValuedEnum {
    AnalyticsRead("analytics:read"),
    AttentionRead("attention:read"),
    ContactsRead("contacts:read"),
    ContactsWrite("contacts:write"),
    ContactsExport("contacts:export"),
    SuppressionsWrite("suppressions:write"),
    EventsRead("events:read"),
    EventsWrite("events:write"),
    SegmentsRead("segments:read"),
    SegmentsWrite("segments:write"),
    TopicsRead("topics:read"),
    TopicsWrite("topics:write"),
    BroadcastsRead("broadcasts:read"),
    BroadcastsWrite("broadcasts:write"),
    AutomationsRead("automations:read"),
    AutomationsWrite("automations:write"),
    EnrollmentsRead("enrollments:read"),
    MessagesRead("messages:read"),
    TemplatesRead("templates:read"),
    TemplatesWrite("templates:write"),
    WebhooksRead("webhooks:read"),
    WebhooksRotate("webhooks:rotate"),
    WebhooksTest("webhooks:test"),
    Custom_fieldsRead("custom_fields:read"),
    Custom_fieldsWrite("custom_fields:write"),
    Sending_domainsRead("sending_domains:read"),
    Tracking_domainsRead("tracking_domains:read"),
    IntegrationsRead("integrations:read"),
    EmailsSend("emails:send"),
    BroadcastsSend("broadcasts:send"),
    AutomationsPublish("automations:publish"),
    ConfirmationsSend("confirmations:send"),
    McpSend("mcp:send"),
    McpPersistent_approval("mcp:persistent_approval"),
    ContactsImport("contacts:import"),
    Sending_domainsWrite("sending_domains:write"),
    Tracking_domainsWrite("tracking_domains:write"),
    IntegrationsWrite("integrations:write"),
    WebhooksWrite("webhooks:write"),
    ContactsErase("contacts:erase"),
    Captured_messagesRead("captured_messages:read"),
    Captured_messagesWrite("captured_messages:write"),
    TokensRead("tokens:read"),
    TokensWrite("tokens:write"),
    AuditRead("audit:read");
    public final String value;
    ApiTokenScope(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ApiTokenScope forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "analytics:read": return AnalyticsRead;
            case "attention:read": return AttentionRead;
            case "contacts:read": return ContactsRead;
            case "contacts:write": return ContactsWrite;
            case "contacts:export": return ContactsExport;
            case "suppressions:write": return SuppressionsWrite;
            case "events:read": return EventsRead;
            case "events:write": return EventsWrite;
            case "segments:read": return SegmentsRead;
            case "segments:write": return SegmentsWrite;
            case "topics:read": return TopicsRead;
            case "topics:write": return TopicsWrite;
            case "broadcasts:read": return BroadcastsRead;
            case "broadcasts:write": return BroadcastsWrite;
            case "automations:read": return AutomationsRead;
            case "automations:write": return AutomationsWrite;
            case "enrollments:read": return EnrollmentsRead;
            case "messages:read": return MessagesRead;
            case "templates:read": return TemplatesRead;
            case "templates:write": return TemplatesWrite;
            case "webhooks:read": return WebhooksRead;
            case "webhooks:rotate": return WebhooksRotate;
            case "webhooks:test": return WebhooksTest;
            case "custom_fields:read": return Custom_fieldsRead;
            case "custom_fields:write": return Custom_fieldsWrite;
            case "sending_domains:read": return Sending_domainsRead;
            case "tracking_domains:read": return Tracking_domainsRead;
            case "integrations:read": return IntegrationsRead;
            case "emails:send": return EmailsSend;
            case "broadcasts:send": return BroadcastsSend;
            case "automations:publish": return AutomationsPublish;
            case "confirmations:send": return ConfirmationsSend;
            case "mcp:send": return McpSend;
            case "mcp:persistent_approval": return McpPersistent_approval;
            case "contacts:import": return ContactsImport;
            case "sending_domains:write": return Sending_domainsWrite;
            case "tracking_domains:write": return Tracking_domainsWrite;
            case "integrations:write": return IntegrationsWrite;
            case "webhooks:write": return WebhooksWrite;
            case "contacts:erase": return ContactsErase;
            case "captured_messages:read": return Captured_messagesRead;
            case "captured_messages:write": return Captured_messagesWrite;
            case "tokens:read": return TokensRead;
            case "tokens:write": return TokensWrite;
            case "audit:read": return AuditRead;
            default: return null;
        }
    }
}
