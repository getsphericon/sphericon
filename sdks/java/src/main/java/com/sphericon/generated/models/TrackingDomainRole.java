package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What the host does for the Workspace
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TrackingDomainRole implements ValuedEnum {
    Current("current"),
    Replacement("replacement"),
    Retired("retired");
    public final String value;
    TrackingDomainRole(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TrackingDomainRole forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "current": return Current;
            case "replacement": return Replacement;
            case "retired": return Retired;
            default: return null;
        }
    }
}
