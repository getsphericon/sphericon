package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum BusinessOperationOutcome implements ValuedEnum {
    Pending("pending"),
    Accepted("accepted"),
    Ignored("ignored"),
    Refused("refused"),
    Conflict("conflict"),
    Failed("failed"),
    Discarded("discarded");
    public final String value;
    BusinessOperationOutcome(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static BusinessOperationOutcome forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "pending": return Pending;
            case "accepted": return Accepted;
            case "ignored": return Ignored;
            case "refused": return Refused;
            case "conflict": return Conflict;
            case "failed": return Failed;
            case "discarded": return Discarded;
            default: return null;
        }
    }
}
