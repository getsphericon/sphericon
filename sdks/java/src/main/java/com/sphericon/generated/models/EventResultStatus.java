package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * `accepted` when the Event was published; `failed` when it was refused
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EventResultStatus implements ValuedEnum {
    Accepted("accepted"),
    Failed("failed");
    public final String value;
    EventResultStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EventResultStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "accepted": return Accepted;
            case "failed": return Failed;
            default: return null;
        }
    }
}
