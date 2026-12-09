package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A Channel a destination can be suppressed on
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SuppressionChannel implements ValuedEnum {
    Email("email"),
    Telegram("telegram"),
    Sms("sms");
    public final String value;
    SuppressionChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SuppressionChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            case "telegram": return Telegram;
            case "sms": return Sms;
            default: return null;
        }
    }
}
