package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a comparison says: `collecting` until each side holds 100 counted samples and 10successes, then `significant` when its interval at 95% (shared over every comparison of the Split)excludes zero, else `not_significant`. The reading stays valid however often it is read.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ComparisonStatus implements ValuedEnum {
    Collecting("collecting"),
    Significant("significant"),
    Not_significant("not_significant");
    public final String value;
    ComparisonStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ComparisonStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "collecting": return Collecting;
            case "significant": return Significant;
            case "not_significant": return Not_significant;
            default: return null;
        }
    }
}
