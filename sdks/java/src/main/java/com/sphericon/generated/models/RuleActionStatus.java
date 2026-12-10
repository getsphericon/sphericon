package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How it ended; a skipped Action is an expected outcome, not an error
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum RuleActionStatus implements ValuedEnum {
    Succeeded("succeeded"),
    Failed("failed"),
    Skipped("skipped"),
    Pending("pending");
    public final String value;
    RuleActionStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static RuleActionStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "succeeded": return Succeeded;
            case "failed": return Failed;
            case "skipped": return Skipped;
            case "pending": return Pending;
            default: return null;
        }
    }
}
