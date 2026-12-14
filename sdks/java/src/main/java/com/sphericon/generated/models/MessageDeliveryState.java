package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where a Message is in its delivery. Open: a client accepts a value it does not know.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MessageDeliveryState implements ValuedEnum {
    Pending("pending"),
    Sent("sent"),
    Delivered("delivered"),
    Bounced("bounced"),
    Skipped("skipped"),
    Failed("failed"),
    Unconfirmed("unconfirmed");
    public final String value;
    MessageDeliveryState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MessageDeliveryState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "pending": return Pending;
            case "sent": return Sent;
            case "delivered": return Delivered;
            case "bounced": return Bounced;
            case "skipped": return Skipped;
            case "failed": return Failed;
            case "unconfirmed": return Unconfirmed;
            default: return null;
        }
    }
}
