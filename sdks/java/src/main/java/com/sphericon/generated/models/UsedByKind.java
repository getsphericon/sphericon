package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What kind of row it is
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum UsedByKind implements ValuedEnum {
    Broadcast("broadcast"),
    Automation("automation"),
    Segment("segment"),
    Rule("rule"),
    Enrollment("enrollment");
    public final String value;
    UsedByKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static UsedByKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "broadcast": return Broadcast;
            case "automation": return Automation;
            case "segment": return Segment;
            case "rule": return Rule;
            case "enrollment": return Enrollment;
            default: return null;
        }
    }
}
