package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The namespace of a visitor id: the tracker&apos;s, or that of the customer data platform whose anonymousId it is (ADR 0236). The same text in two namespaces is two visitors
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ContactExportVisitorNamespace implements ValuedEnum {
    Tracker("tracker"),
    Segment("segment"),
    Rudderstack("rudderstack");
    public final String value;
    ContactExportVisitorNamespace(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ContactExportVisitorNamespace forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "tracker": return Tracker;
            case "segment": return Segment;
            case "rudderstack": return Rudderstack;
            default: return null;
        }
    }
}
