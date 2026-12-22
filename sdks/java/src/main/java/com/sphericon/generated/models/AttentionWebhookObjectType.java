package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The affected resource or Workspace.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AttentionWebhookObjectType implements ValuedEnum {
    SendingDomain("sendingDomain"),
    SendingDomainEnvelope("sendingDomainEnvelope"),
    Integration("integration"),
    Connection("connection"),
    Broadcast("broadcast"),
    Automation("automation"),
    WebhookEndpoint("webhookEndpoint"),
    EventSource("eventSource"),
    Workspace("workspace");
    public final String value;
    AttentionWebhookObjectType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AttentionWebhookObjectType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sendingDomain": return SendingDomain;
            case "sendingDomainEnvelope": return SendingDomainEnvelope;
            case "integration": return Integration;
            case "connection": return Connection;
            case "broadcast": return Broadcast;
            case "automation": return Automation;
            case "webhookEndpoint": return WebhookEndpoint;
            case "eventSource": return EventSource;
            case "workspace": return Workspace;
            default: return null;
        }
    }
}
