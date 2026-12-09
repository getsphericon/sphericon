package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why an Outbound message was Skipped: final for its Destination, never retried. The first fiveare Send-eligibility&apos;s; a client switches over the list.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SkippedReason implements ValuedEnum {
    Suppressed("suppressed"),
    Unsubscribed_everything("unsubscribed_everything"),
    Unsubscribed_source("unsubscribed_source"),
    Control_group("control_group"),
    Unconfirmed("unconfirmed"),
    No_destination("no_destination"),
    Contact_erased("contact_erased"),
    No_local_time("no_local_time"),
    Frequency_cap("frequency_cap");
    public final String value;
    SkippedReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SkippedReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "suppressed": return Suppressed;
            case "unsubscribed_everything": return Unsubscribed_everything;
            case "unsubscribed_source": return Unsubscribed_source;
            case "control_group": return Control_group;
            case "unconfirmed": return Unconfirmed;
            case "no_destination": return No_destination;
            case "contact_erased": return Contact_erased;
            case "no_local_time": return No_local_time;
            case "frequency_cap": return Frequency_cap;
            default: return null;
        }
    }
}
