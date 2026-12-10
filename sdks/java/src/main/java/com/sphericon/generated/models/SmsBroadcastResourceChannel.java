package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The Channel the broadcast sends on, fixed when it was created
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SmsBroadcastResourceChannel implements ValuedEnum {
    Sms("sms");
    public final String value;
    SmsBroadcastResourceChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SmsBroadcastResourceChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sms": return Sms;
            default: return null;
        }
    }
}
