package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Lifecycle status. Broadcasts created here are always drafts.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum BroadcastStatus implements ValuedEnum {
    Draft("draft"),
    Scheduled("scheduled"),
    Sending("sending"),
    Sent("sent"),
    Failed("failed"),
    Cancelled("cancelled");
    public final String value;
    BroadcastStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static BroadcastStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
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
