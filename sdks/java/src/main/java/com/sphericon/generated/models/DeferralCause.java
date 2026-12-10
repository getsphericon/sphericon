package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a Deferral waits for: the send is not consumed and goes through every check again when it is retried
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum DeferralCause implements ValuedEnum {
    Provider_limit("provider_limit"),
    Send_cap("send_cap"),
    Provider("provider"),
    Sending_window("sending_window"),
    Frequency_cap("frequency_cap");
    public final String value;
    DeferralCause(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static DeferralCause forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "provider_limit": return Provider_limit;
            case "send_cap": return Send_cap;
            case "provider": return Provider;
            case "sending_window": return Sending_window;
            case "frequency_cap": return Frequency_cap;
            default: return null;
        }
    }
}
