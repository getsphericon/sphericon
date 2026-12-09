package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What became of an Engagement tracking observation: it set the consent (`applied`), or it occurred before the consent standing and changed nothing (`superseded`, recorded in the contact&apos;s history as `contact.consent_superseded`)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EngagementTrackingOutcome implements ValuedEnum {
    Applied("applied"),
    Superseded("superseded");
    public final String value;
    EngagementTrackingOutcome(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EngagementTrackingOutcome forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "applied": return Applied;
            case "superseded": return Superseded;
            default: return null;
        }
    }
}
