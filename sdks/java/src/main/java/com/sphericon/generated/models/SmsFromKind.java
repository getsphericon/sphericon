package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What an SMS integration&apos;s messages go out from
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SmsFromKind implements ValuedEnum {
    Number("number"),
    Alphanumeric("alphanumeric"),
    MessagingService("messagingService");
    public final String value;
    SmsFromKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SmsFromKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "number": return Number;
            case "alphanumeric": return Alphanumeric;
            case "messagingService": return MessagingService;
            default: return null;
        }
    }
}
