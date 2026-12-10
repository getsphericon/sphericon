package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a fact of a Destination&apos;s Consent history is (ADR 0141): a Confirmation given, an opt-out of a Sending source, a return to one, a Suppression made or lifted, and an Engagement tracking consent granted or denied
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConsentHistoryKind implements ValuedEnum {
    Confirmed("confirmed"),
    Opted_out("opted_out"),
    Returned("returned"),
    Suppressed("suppressed"),
    Suppression_lifted("suppression_lifted"),
    Tracking_granted("tracking_granted"),
    Tracking_denied("tracking_denied");
    public final String value;
    ConsentHistoryKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConsentHistoryKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "confirmed": return Confirmed;
            case "opted_out": return Opted_out;
            case "returned": return Returned;
            case "suppressed": return Suppressed;
            case "suppression_lifted": return Suppression_lifted;
            case "tracking_granted": return Tracking_granted;
            case "tracking_denied": return Tracking_denied;
            default: return null;
        }
    }
}
