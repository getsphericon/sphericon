package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What kind of row a refused removal names as a user of the row (ADR 0049). One value per kindof live user a removal can find, so a client branches on it without parsing text.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum UsedByKind implements ValuedEnum {
    Broadcast("broadcast"),
    Automation("automation"),
    Segment("segment"),
    SegmentErasure("segmentErasure"),
    Rule("rule"),
    Enrollment("enrollment"),
    OnsiteForm("onsiteForm");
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
            case "segmentErasure": return SegmentErasure;
            case "rule": return Rule;
            case "enrollment": return Enrollment;
            case "onsiteForm": return OnsiteForm;
            default: return null;
        }
    }
}
