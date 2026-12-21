package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Outcome of one verified store order delivery.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum StoreOrderEventOutcome implements ValuedEnum {
    Ignored("ignored"),
    Pending("pending"),
    Applied("applied"),
    Conflict("conflict"),
    Invalid("invalid"),
    Failed("failed"),
    Discarded("discarded");
    public final String value;
    StoreOrderEventOutcome(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static StoreOrderEventOutcome forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "ignored": return Ignored;
            case "pending": return Pending;
            case "applied": return Applied;
            case "conflict": return Conflict;
            case "invalid": return Invalid;
            case "failed": return Failed;
            case "discarded": return Discarded;
            default: return null;
        }
    }
}
