package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The Channel the broadcast sends on: `content` is SMS&apos;s
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum CreateSmsBroadcastInputChannel implements ValuedEnum {
    Sms("sms");
    public final String value;
    CreateSmsBroadcastInputChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static CreateSmsBroadcastInputChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sms": return Sms;
            default: return null;
        }
    }
}
