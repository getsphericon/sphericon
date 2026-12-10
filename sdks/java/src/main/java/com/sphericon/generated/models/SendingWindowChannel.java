package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A Channel a Sending window holds (ADR 0134): only SMS, since email and Telegram go out at anyhour
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SendingWindowChannel implements ValuedEnum {
    Sms("sms");
    public final String value;
    SendingWindowChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SendingWindowChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sms": return Sms;
            default: return null;
        }
    }
}
