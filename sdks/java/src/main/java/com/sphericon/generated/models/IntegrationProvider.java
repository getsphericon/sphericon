package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Concrete sending provider
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum IntegrationProvider implements ValuedEnum {
    Smtp("smtp"),
    Ses("ses"),
    Inbox("inbox"),
    Telegram("telegram"),
    Twilio("twilio"),
    SmsHttp("smsHttp");
    public final String value;
    IntegrationProvider(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static IntegrationProvider forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "smtp": return Smtp;
            case "ses": return Ses;
            case "inbox": return Inbox;
            case "telegram": return Telegram;
            case "twilio": return Twilio;
            case "smsHttp": return SmsHttp;
            default: return null;
        }
    }
}
