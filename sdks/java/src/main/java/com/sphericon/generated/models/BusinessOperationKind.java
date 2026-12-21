package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum BusinessOperationKind implements ValuedEnum {
    Identify("identify"),
    Track("track"),
    Order("order"),
    Other("other");
    public final String value;
    BusinessOperationKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static BusinessOperationKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "identify": return Identify;
            case "track": return Track;
            case "order": return Order;
            case "other": return Other;
            default: return null;
        }
    }
}
