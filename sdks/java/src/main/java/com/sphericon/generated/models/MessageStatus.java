package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where the message is in its delivery
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MessageStatus implements ValuedEnum {
    Pending("pending"),
    Sent("sent"),
    Delivered("delivered"),
    Bounced("bounced"),
    Skipped("skipped"),
    Failed("failed");
    public final String value;
    MessageStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MessageStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "pending": return Pending;
            case "sent": return Sent;
            case "delivered": return Delivered;
            case "bounced": return Bounced;
            case "skipped": return Skipped;
            case "failed": return Failed;
            default: return null;
        }
    }
}
