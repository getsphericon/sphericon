package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a Tracking domain does for the Workspace (ADR 0071): `current` is used for new mail and thesnippet while it is `serving`; `replacement` takes over once it is `serving`; `retired` serves onlythe links already sent and the snippet already installed on it, until its CNAME leaves the edge
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TrackingDomainRotationState implements ValuedEnum {
    Current("current"),
    Replacement("replacement"),
    Retired("retired");
    public final String value;
    TrackingDomainRotationState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TrackingDomainRotationState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "current": return Current;
            case "replacement": return Replacement;
            case "retired": return Retired;
            default: return null;
        }
    }
}
