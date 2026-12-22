package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MessageOutcomeReason implements ValuedEnum {
    Suppressed("suppressed"),
    Unsubscribed_everything("unsubscribed_everything"),
    Unsubscribed_source("unsubscribed_source"),
    Control_group("control_group"),
    Unconfirmed("unconfirmed"),
    No_destination("no_destination"),
    Contact_erased("contact_erased"),
    No_local_time("no_local_time"),
    Frequency_cap("frequency_cap"),
    Invalid_content("invalid_content"),
    Provider_refused("provider_refused"),
    Settings_unusable("settings_unusable"),
    Retries_exhausted("retries_exhausted"),
    Recipient_failed("recipient_failed"),
    Provider_answer_unknown("provider_answer_unknown"),
    Lease_expired("lease_expired");
    public final String value;
    MessageOutcomeReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MessageOutcomeReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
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
            case "invalid_content": return Invalid_content;
            case "provider_refused": return Provider_refused;
            case "settings_unusable": return Settings_unusable;
            case "retries_exhausted": return Retries_exhausted;
            case "recipient_failed": return Recipient_failed;
            case "provider_answer_unknown": return Provider_answer_unknown;
            case "lease_expired": return Lease_expired;
            default: return null;
        }
    }
}
