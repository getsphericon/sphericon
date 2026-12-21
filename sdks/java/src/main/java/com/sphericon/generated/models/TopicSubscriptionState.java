package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TopicSubscriptionState implements ValuedEnum {
    Inactive("inactive"),
    Active("active"),
    Pending("pending"),
    Failed("failed");
    public final String value;
    TopicSubscriptionState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TopicSubscriptionState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "inactive": return Inactive;
            case "active": return Active;
            case "pending": return Pending;
            case "failed": return Failed;
            default: return null;
        }
    }
}
