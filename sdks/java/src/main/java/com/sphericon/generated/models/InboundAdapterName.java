package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The Inbound adapter names, as an Integration&apos;s provider lists the ones it takes
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum InboundAdapterName implements ValuedEnum {
    Ses("ses"),
    Postmark("postmark"),
    Mailgun("mailgun"),
    Twilio("twilio"),
    Generic("generic"),
    Telegram("telegram");
    public final String value;
    InboundAdapterName(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static InboundAdapterName forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "ses": return Ses;
            case "postmark": return Postmark;
            case "mailgun": return Mailgun;
            case "twilio": return Twilio;
            case "generic": return Generic;
            case "telegram": return Telegram;
            default: return null;
        }
    }
}
