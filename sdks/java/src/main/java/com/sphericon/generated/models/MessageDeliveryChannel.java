package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Channels whose providers report final delivery.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MessageDeliveryChannel implements ValuedEnum {
    Email("email"),
    Sms("sms");
    public final String value;
    MessageDeliveryChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MessageDeliveryChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            case "sms": return Sms;
            default: return null;
        }
    }
}
