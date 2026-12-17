package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum OrderSubscriptionState implements ValuedEnum {
    Inactive("inactive"),
    Registering("registering"),
    Active("active"),
    Releasing("releasing");
    public final String value;
    OrderSubscriptionState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static OrderSubscriptionState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "inactive": return Inactive;
            case "registering": return Registering;
            case "active": return Active;
            case "releasing": return Releasing;
            default: return null;
        }
    }
}
