package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A Channel a destination can opt out on or confirm on
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConsentChannel implements ValuedEnum {
    Email("email"),
    Telegram("telegram"),
    Sms("sms");
    public final String value;
    ConsentChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConsentChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            case "telegram": return Telegram;
            case "sms": return Sms;
            default: return null;
        }
    }
}
