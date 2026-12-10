package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A Channel whose messages track opens and clicks, so a Destination on it can consent to being tracked (ADR 0120)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EngagementTrackingChannel implements ValuedEnum {
    Email("email"),
    Sms("sms"),
    Telegram("telegram");
    public final String value;
    EngagementTrackingChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EngagementTrackingChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            case "sms": return Sms;
            case "telegram": return Telegram;
            default: return null;
        }
    }
}
