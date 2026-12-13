package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where a Broadcast is in its sending
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum BroadcastSendState implements ValuedEnum {
    Draft("draft"),
    Scheduled("scheduled"),
    Sending("sending"),
    Sent("sent"),
    Failed("failed"),
    Cancelled("cancelled");
    public final String value;
    BroadcastSendState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static BroadcastSendState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "draft": return Draft;
            case "scheduled": return Scheduled;
            case "sending": return Sending;
            case "sent": return Sent;
            case "failed": return Failed;
            case "cancelled": return Cancelled;
            default: return null;
        }
    }
}
