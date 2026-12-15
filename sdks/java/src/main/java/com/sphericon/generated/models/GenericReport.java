package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A kind of Delivery notice a `generic` sender reports besides bounces, delays and drops, which it always may send
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum GenericReport implements ValuedEnum {
    Complaint("complaint"),
    Delivery("delivery");
    public final String value;
    GenericReport(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static GenericReport forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "complaint": return Complaint;
            case "delivery": return Delivery;
            default: return null;
        }
    }
}
