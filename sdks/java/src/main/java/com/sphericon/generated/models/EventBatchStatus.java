package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Outcome of one item of an events batch
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EventBatchStatus implements ValuedEnum {
    Accepted("accepted"),
    Failed("failed");
    public final String value;
    EventBatchStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EventBatchStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "accepted": return Accepted;
            case "failed": return Failed;
            default: return null;
        }
    }
}
